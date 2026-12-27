-- Название проекта уникально без учёта регистра и пробелов по краям: «Сеть» и « сеть » — один и тот же проект.
-- Раньше (0003) уникальность была точной, и CLAUDE.md обещал большее, чем делала база.
-- Старое ограничение projects_name_key остаётся как есть: новый индекс строже и включает его.
-- Строки не меняются и не удаляются.

-- Если в базе уже есть названия, которые совпадают с точностью до регистра и краевых пробелов, индекс не построить.
-- Тогда миграция останавливается с понятным сообщением, а база остаётся как была (миграция идёт в одной транзакции).
DO $$
DECLARE
    dup TEXT;
BEGIN
    SELECT string_agg(g.names, '; ') INTO dup FROM (
        SELECT string_agg('«' || name || '» (id ' || id || ')', ', ' ORDER BY id) AS names
        FROM projects
        GROUP BY lower(btrim(name))
        HAVING count(*) > 1
    ) g;
    IF dup IS NOT NULL THEN
        RAISE EXCEPTION 'в таблице projects есть проекты с одинаковым названием (без учёта регистра и пробелов по краям): %. Переименуйте лишние вручную (UPDATE projects SET name = ... WHERE id = ...) и запустите снова. Ничего не удалено.', dup;
    END IF;
END
$$;

CREATE UNIQUE INDEX projects_name_ci_key ON projects (lower(btrim(name)));
