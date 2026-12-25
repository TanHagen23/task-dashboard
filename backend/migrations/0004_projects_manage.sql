-- Проекты до конца: ответственный отдел, даты начала и окончания, описание, новые статусы.
-- Только добавление колонок и замена CHECK одной командой (см. migrate.CheckSafe); строки не меняются и не удаляются.
-- У проектов, заведённых раньше, новые поля пусты: помощник заполняет их при первой правке.

ALTER TABLE projects ADD COLUMN department_id INT REFERENCES departments (id); -- ответственный отдел
ALTER TABLE projects ADD COLUMN start_on DATE;
ALTER TABLE projects ADD COLUMN end_on DATE;
ALTER TABLE projects ADD COLUMN description TEXT NOT NULL DEFAULT '';
ALTER TABLE projects ADD CONSTRAINT projects_dates_order CHECK (start_on IS NULL OR end_on IS NULL OR end_on >= start_on);

-- статусы: по плану, в работе, задержка, риск, завершён
ALTER TABLE projects DROP CONSTRAINT projects_status_check, ADD CONSTRAINT projects_status_check CHECK (
    status IN ('on_track', 'in_work', 'delayed', 'at_risk', 'completed')
);

CREATE INDEX projects_end_idx ON projects (end_on);

-- Журнал: к действиям с проектом добавляется смена проекта у поручения.
-- История проекта лежит в той же таблице activity_log (entity_type = 'project'), отдельной таблицы не нужно.
ALTER TABLE activity_log DROP CONSTRAINT activity_log_action_check, ADD CONSTRAINT activity_log_action_check CHECK (action IN (
    'order_created', 'order_accepted', 'order_progress_changed', 'order_submitted',
    'order_approved', 'order_returned', 'order_deadline_changed',
    'order_archived', 'order_unarchived',
    'project_created', 'project_updated', 'order_project_changed'
));
