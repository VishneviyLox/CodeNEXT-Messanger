-- Миграция 003: приведение типа users.register_at к timestamp with time zone
--
-- Нужна только для баз, созданных вручную или из старого дампа, где колонка
-- register_at имеет тип time with time zone / time without time zone.
-- На свежей базе, созданной миграцией 001, ничего не меняет.
--
-- ВНИМАНИЕ: старый тип не хранил дату. При конвертации дата берётся текущая.
-- Если даты регистрации важны, не применяйте эту миграцию, а пересоздайте БД.

BEGIN;

DO $$
DECLARE
    column_type text;
BEGIN
    SELECT data_type
      INTO column_type
      FROM information_schema.columns
     WHERE table_schema = 'public'
       AND table_name = 'users'
       AND column_name = 'register_at';

    IF column_type IS NULL THEN
        RAISE NOTICE 'users.register_at not found; run 001_create_users.sql first.';
    ELSIF column_type = 'timestamp with time zone' THEN
        -- Тип уже корректный, ничего не делаем.
        NULL;
    ELSIF column_type IN ('time with time zone', 'time without time zone') THEN
        ALTER TABLE users ALTER COLUMN register_at DROP DEFAULT;
        ALTER TABLE users ALTER COLUMN register_at TYPE timestamp with time zone
            USING (CURRENT_DATE::timestamp + register_at::time);
        ALTER TABLE users ALTER COLUMN register_at SET DEFAULT now();
        RAISE NOTICE 'users.register_at converted from % to timestamp with time zone (date part = current date).', column_type;
    ELSE
        RAISE NOTICE 'users.register_at has unexpected type %; manual migration required.', column_type;
    END IF;
END $$;

COMMIT;
