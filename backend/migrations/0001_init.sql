-- Схема демо «Дашборд руководителя»: отделы, пользователи, поручения, сдачи работ, журнал событий.
-- Миграции только добавляют (см. internal/migrate: разрушающие команды запрещены).
-- Проекты и компании появятся отдельной миграцией на этапе 4.

CREATE TABLE departments (
    id   INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE users (
    id            INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    login         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    full_name     TEXT NOT NULL,
    role          TEXT NOT NULL CHECK (role IN ('chief', 'assistant', 'executor')),
    department_id INT REFERENCES departments (id),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- исполнитель = начальник отдела; у начальника Службы и помощника отдела нет
    CHECK ((role = 'executor') = (department_id IS NOT NULL))
);

-- в отделе один исполнитель (начальник отдела)
CREATE UNIQUE INDEX users_one_head_per_department ON users (department_id) WHERE role = 'executor';

-- Роли в полях (given_by — chief, created_by — assistant, assignee_id — executor) проверяет приложение.
CREATE TABLE orders (
    id           INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    number       TEXT NOT NULL UNIQUE,
    title        TEXT NOT NULL CHECK (length(btrim(title)) > 0),
    description  TEXT,
    given_by     INT NOT NULL REFERENCES users (id), -- «Кто дал»: начальник Службы
    created_by   INT NOT NULL REFERENCES users (id), -- кто завёл запись: помощник
    assignee_id  INT NOT NULL REFERENCES users (id), -- исполнитель, один на поручение
    given_on     DATE NOT NULL,
    due_on       DATE NOT NULL,
    status       TEXT NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'in_progress', 'in_review', 'done')),
    progress     SMALLINT NOT NULL DEFAULT 0 CHECK (progress BETWEEN 0 AND 100),
    accepted_at  TIMESTAMPTZ,
    submitted_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (due_on >= given_on),
    -- до подтверждения начальником максимум 99%, done — ровно 100%, new — 0%
    CHECK ((status = 'done') = (progress = 100)),
    CHECK (status <> 'new' OR progress = 0),
    CHECK (status = 'new' OR accepted_at IS NOT NULL),
    CHECK (status NOT IN ('in_review', 'done') OR submitted_at IS NOT NULL),
    CHECK (status <> 'done' OR completed_at IS NOT NULL)
    -- «Просрочено» нигде не хранится: считается по due_on и статусу (domain.IsOverdue).
);

CREATE INDEX orders_assignee_idx ON orders (assignee_id);
CREATE INDEX orders_status_idx ON orders (status);
CREATE INDEX orders_due_idx ON orders (due_on);

-- Каждая сдача на проверку: текст-доказательство обязателен, файл по желанию.
-- Поручение могут вернуть и сдать снова, поэтому сдач может быть несколько.
CREATE TABLE order_submissions (
    id           INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id     INT NOT NULL REFERENCES orders (id),
    note         TEXT NOT NULL CHECK (length(btrim(note)) > 0),
    file_name    TEXT,
    file_key     TEXT,
    file_size    BIGINT,
    content_type TEXT,
    submitted_by INT NOT NULL REFERENCES users (id),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK ((file_name IS NULL) = (file_key IS NULL))
);

CREATE INDEX order_submissions_order_idx ON order_submissions (order_id);

-- Журнал событий: только добавление. Перенос срока хранит {from,to,reason}, возврат — {reason}.
CREATE TABLE activity_log (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    entity_type TEXT NOT NULL CHECK (entity_type IN ('order', 'project')),
    entity_id   INT NOT NULL,
    actor_id    INT NOT NULL REFERENCES users (id),
    action      TEXT NOT NULL CHECK (action IN (
        'order_created', 'order_accepted', 'order_progress_changed', 'order_submitted',
        'order_approved', 'order_returned', 'order_deadline_changed',
        'project_created', 'project_updated'
    )),
    details     JSONB NOT NULL DEFAULT '{}',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX activity_log_entity_idx ON activity_log (entity_type, entity_id, created_at);

CREATE FUNCTION activity_log_append_only() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'activity_log is append-only';
END;
$$;

CREATE TRIGGER activity_log_no_change
    BEFORE UPDATE OR DELETE ON activity_log
    FOR EACH ROW EXECUTE FUNCTION activity_log_append_only();

CREATE TRIGGER activity_log_no_truncate
    BEFORE TRUNCATE ON activity_log
    FOR EACH STATEMENT EXECUTE FUNCTION activity_log_append_only();
