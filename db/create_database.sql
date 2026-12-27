-- Роль и база для демо. Запуск (пароль роли передаётся переменной psql, в файл и в репозиторий он не попадает):
--   psql -h localhost -U postgres -v db_password=ВАШ_ПАРОЛЬ -f db/create_database.sql
-- Тот же пароль потом пойдёт в DATABASE_URL файла backend/.env.
CREATE ROLE task_dashboard LOGIN PASSWORD :'db_password';
CREATE DATABASE task_dashboard_demo OWNER task_dashboard ENCODING 'UTF8' TEMPLATE template0;
