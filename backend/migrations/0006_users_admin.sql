-- Админ-панель «Пользователи»: роль admin, признак «отключён» и защищённый журнал действий над учётными записями.
-- Только добавление колонок и индекса и замена CHECK одной командой (см. migrate.CheckSafe);
-- пользователи и записи журнала не меняются и не удаляются. Отключённый пользователь остаётся в базе:
-- его поручения и записи журнала сохраняются.

-- active = false и время отключения всегда идут парой
ALTER TABLE users ADD COLUMN active BOOLEAN NOT NULL DEFAULT true;
ALTER TABLE users ADD COLUMN disabled_at TIMESTAMPTZ;
ALTER TABLE users ADD CONSTRAINT users_disabled_pair CHECK (active = (disabled_at IS NULL));

-- роль «Администратор»: отдела у неё нет (CHECK «отдел только у исполнителя» из 0001 это уже требует)
ALTER TABLE users DROP CONSTRAINT users_role_check, ADD CONSTRAINT users_role_check CHECK (
    role IN ('chief', 'assistant', 'executor', 'admin')
);

-- Логин уникален без учёта регистра: «Admin» и «admin» — один и тот же логин.
-- Старое точное ограничение users_login_key остаётся: новый индекс строже и включает его.
-- Если в базе уже есть логины, совпадающие с точностью до регистра, индекс не построить:
-- миграция останавливается с понятным сообщением, а база остаётся как была (миграция идёт в одной транзакции).
DO $$
DECLARE
    dup TEXT;
BEGIN
    SELECT string_agg(g.names, '; ') INTO dup FROM (
        SELECT string_agg('«' || login || '» (id ' || id || ')', ', ' ORDER BY id) AS names
        FROM users
        GROUP BY lower(login)
        HAVING count(*) > 1
    ) g;
    IF dup IS NOT NULL THEN
        RAISE EXCEPTION 'в таблице users есть логины, совпадающие без учёта регистра: %. Исправьте вручную и запустите снова. Ничего не удалено.', dup;
    END IF;
END
$$;

CREATE UNIQUE INDEX users_login_ci_key ON users (lower(login));

-- Журнал: записи о пользователях (entity_type = 'user') и новые действия. Пароль в details не пишется никогда.
ALTER TABLE activity_log DROP CONSTRAINT activity_log_entity_type_check, ADD CONSTRAINT activity_log_entity_type_check CHECK (
    entity_type IN ('order', 'project', 'user')
);

ALTER TABLE activity_log DROP CONSTRAINT activity_log_action_check, ADD CONSTRAINT activity_log_action_check CHECK (action IN (
    'order_created', 'order_accepted', 'order_progress_changed', 'order_submitted',
    'order_approved', 'order_returned', 'order_deadline_changed',
    'order_archived', 'order_unarchived',
    'project_created', 'project_updated', 'order_project_changed',
    'user_created', 'user_updated', 'user_password_reset', 'user_disabled', 'user_enabled'
));
