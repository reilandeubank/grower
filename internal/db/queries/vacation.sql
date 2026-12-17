-- name: GetVacation :one
SELECT * FROM vacation WHERE id = 1;

-- Sets the household's trip, replacing any other.
-- name: SetVacation :one
INSERT INTO vacation (id, starts_on, ends_on, created_at, updated_at)
VALUES (1, sqlc.arg(starts_on), sqlc.arg(ends_on), sqlc.arg(now), sqlc.arg(now))
ON CONFLICT (id) DO UPDATE SET starts_on = excluded.starts_on, ends_on = excluded.ends_on, updated_at = excluded.updated_at
RETURNING *;

-- name: DeleteVacation :execrows
DELETE FROM vacation WHERE id = 1;
