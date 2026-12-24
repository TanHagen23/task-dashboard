-- Архив поручений. Ничего не удаляется: поручение остаётся в orders (и номер за ним),
-- архив — только отметка, кто и когда перенёс. Возврат из архива снимает отметку,
-- а оба события остаются в журнале.

ALTER TABLE orders ADD COLUMN archived_at TIMESTAMPTZ;
ALTER TABLE orders ADD COLUMN archived_by INT REFERENCES users (id); -- помощник
ALTER TABLE orders ADD CONSTRAINT orders_archived_pair CHECK ((archived_at IS NULL) = (archived_by IS NULL));
-- в архив попадает только исполненное поручение
ALTER TABLE orders ADD CONSTRAINT orders_archived_done CHECK (archived_at IS NULL OR status = 'done');

-- Журнал: список действий расширяется двумя новыми. В PostgreSQL CHECK не меняют на месте,
-- поэтому он заменяется одной командой на тот же, но длиннее (см. migrate.CheckSafe).
-- Записи журнала не затрагиваются.
ALTER TABLE activity_log DROP CONSTRAINT activity_log_action_check, ADD CONSTRAINT activity_log_action_check CHECK (action IN (
    'order_created', 'order_accepted', 'order_progress_changed', 'order_submitted',
    'order_approved', 'order_returned', 'order_deadline_changed',
    'order_archived', 'order_unarchived',
    'project_created', 'project_updated'
));
