-- Проекты. Только новые таблицы: существующие (orders, activity_log и др.) не меняются.
-- Поручение входит не больше чем в один проект; связь лежит отдельной таблицей,
-- поэтому поручения без проекта (их большинство) остаются как были.

CREATE TABLE projects (
    id         INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       TEXT NOT NULL UNIQUE CHECK (length(btrim(name)) > 0),
    partner    TEXT NOT NULL CHECK (length(btrim(partner)) > 0), -- компания-партнёр
    contract   TEXT NOT NULL CHECK (length(btrim(contract)) > 0), -- номер договора
    stage      TEXT NOT NULL CHECK (length(btrim(stage)) > 0),
    status     TEXT NOT NULL CHECK (status IN ('on_track', 'delayed', 'at_risk')),
    progress   SMALLINT NOT NULL CHECK (progress BETWEEN 0 AND 100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE project_orders (
    order_id   INT PRIMARY KEY REFERENCES orders (id), -- одно поручение — один проект
    project_id INT NOT NULL REFERENCES projects (id)
);

CREATE INDEX project_orders_project_idx ON project_orders (project_id);
