-- name: SaveReminder :exec
INSERT INTO "reminders" (
    "reminder_id",
    "user_id",
    "name",
    "description",
    "time_interval",
    "message",
    "created_at",
    "updated_at"
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT ("reminder_id") DO UPDATE SET
    "user_id" = EXCLUDED."user_id",
    "name" = EXCLUDED."name",
    "description" = EXCLUDED."description",
    "time_interval" = EXCLUDED."time_interval",
    "message" = EXCLUDED."message",
    "created_at" = EXCLUDED."created_at",
    "updated_at" = EXCLUDED."updated_at";

-- name: DeleteReminder :exec
DELETE FROM "reminders" WHERE "reminder_id" = $1;

-- name: RemindersByUserId :many
SELECT * FROM "reminders" WHERE "user_id" = $1;

-- name: ReminderById :one
SELECT * FROM "reminders" WHERE "reminder_id" = $1;

-- name: RemindersPagination :many
SELECT * FROM "reminders" LIMIT $1 OFFSET $2;

-- name: RemindersCount :one
SELECT COUNT("reminder_id") FROM "reminders";
