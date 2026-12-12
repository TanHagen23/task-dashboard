-- Создаёт отдельную БД и роль для демо. Выполняется один раз под суперпользователем:
--   "C:\Program Files\PostgreSQL\18\bin\psql.exe" -h localhost -U postgres -f db\create_database.sql
-- Перед запуском замените CHANGE_ME на свой пароль и впишите его в backend\.env (DATABASE_URL).
-- Скрипт только создаёт; существующие базы и роли он не трогает (если они уже есть, будет ошибка).

CREATE ROLE task_dashboard LOGIN PASSWORD 'CHANGE_ME';
CREATE DATABASE task_dashboard_demo OWNER task_dashboard ENCODING 'UTF8' TEMPLATE template0;
