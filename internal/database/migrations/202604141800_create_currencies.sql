-- +goose Up
CREATE TABLE IF NOT EXISTS currencies (
    id          UUID            PRIMARY KEY DEFAULT gen_random_uuid(),
    code        VARCHAR(10)     NOT NULL,
    name        VARCHAR(255)    NOT NULL,
    decimals    INTEGER         NOT NULL,
    created_at  TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ     NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_currencies_code ON currencies(code);

-- +goose Down
DROP INDEX IF EXISTS idx_currencies_code;
DROP TABLE IF EXISTS currencies;
