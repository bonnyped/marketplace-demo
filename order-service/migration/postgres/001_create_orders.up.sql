-- TODO: Создайте таблицу orders со следующими колонками:
-- 1. id — BIGSERIAL, NOT NULL, UNIQUE (внутренний автоинкрементный ID).
-- 2. guid — UUID, NOT NULL, PRIMARY KEY (глобальный идентификатор).
-- 3. user_guid — UUID (GUID пользователя, nullable).
-- 4. total_price — BIGINT, NOT NULL (сумма в копейках).
-- 5. currency — VARCHAR(3), NOT NULL (ISO 4217: RUB, USD, EUR).
-- 6. status — VARCHAR(32), NOT NULL (pending, confirmed, ...).
-- 7. created_at — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
-- 8. updated_at — TIMESTAMPTZ, NOT NULL, DEFAULT NOW().
CREATE TABLE orders (
    id          BIGSERIAL   NOT NULL UNIQUE,
    guid        UUID        NOT NULL PRIMARY KEY,
    user_guid   UUID,
    total_price BIGINT      NOT NULL,
    currency    VARCHAR(3)  NOT NULL,
    status      VARCHAR(32) NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
