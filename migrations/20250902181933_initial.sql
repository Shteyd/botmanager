-- +goose Up
-- +goose StatementBegin
CREATE TABLE "reminders" (
    "reminder_id"   UUID         NOT NULL,
    "user_id"       BIGINT       NOT NULL,
    "name"          VARCHAR(64)  NOT NULL,
    "description"   VARCHAR(255) NOT NULL,
    "time_interval" VARCHAR(64)  NOT NULL,
    "message"       VARCHAR(255) NOT NULL,
    "created_at"    TIMESTAMP    NOT NULL,
    "updated_at"    TIMESTAMP    NOT NULL,

    PRIMARY KEY ("reminder_id")
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS "reminders";
-- +goose StatementEnd
