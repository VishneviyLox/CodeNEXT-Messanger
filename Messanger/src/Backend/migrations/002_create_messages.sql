-- Миграция 002: создание таблицы сообщений
-- Зависит от 001_create_users.sql.
-- Миграция идемпотентна: повторный запуск не меняет существующие объекты.

BEGIN;

CREATE SEQUENCE IF NOT EXISTS messages_id_seq;

CREATE TABLE IF NOT EXISTS messages
(
    id integer NOT NULL DEFAULT nextval('messages_id_seq'::regclass),
    from_user_id integer NOT NULL,
    to_user_id integer NOT NULL,
    text text NOT NULL,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    is_read boolean NOT NULL DEFAULT false,

    CONSTRAINT messages_pkey PRIMARY KEY (id),
    CONSTRAINT messages_from_user_id_fkey FOREIGN KEY (from_user_id)
        REFERENCES users (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION,
    CONSTRAINT messages_to_user_id_fkey FOREIGN KEY (to_user_id)
        REFERENCES users (id) MATCH SIMPLE
        ON UPDATE NO ACTION
        ON DELETE NO ACTION
);

-- Привязываем последовательность к таблице: она будет удалена вместе с messages.
ALTER SEQUENCE messages_id_seq OWNED BY messages.id;

CREATE INDEX IF NOT EXISTS idx_messages_dialog
    ON messages (from_user_id, to_user_id, created_at);

CREATE INDEX IF NOT EXISTS idx_messages_unread
    ON messages (to_user_id, is_read);

COMMIT;
