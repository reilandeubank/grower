-- +goose Up
-- Vacation mode (issue #8). Plants are household-wide, so there is one trip at a time:
-- the single row of vacation, deleted when the household is back and has said how the
-- plants were looked after. Dates are civil (YYYY-MM-DD), like care dates.
-- During it the daily reminder pauses, except for users with vacation_reminders on.

CREATE TABLE vacation (
    id         INTEGER PRIMARY KEY CHECK (id = 1),
    starts_on  TEXT NOT NULL,
    ends_on    TEXT NOT NULL CHECK (ends_on >= starts_on),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

ALTER TABLE settings ADD COLUMN vacation_reminders INTEGER NOT NULL DEFAULT 0 CHECK (vacation_reminders IN (0, 1));

-- +goose Down
ALTER TABLE settings DROP COLUMN vacation_reminders;
DROP TABLE vacation;
