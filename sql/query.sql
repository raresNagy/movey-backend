-- name: CreateUser :one
INSERT INTO users (
  name, email, password
) VALUES (
$1, $2, $3
)
RETURNING *;

-- name: CreateEvent :one
INSERT INTO events (
  name, description, start_date
) VALUES (
$1, $2, $3
)
RETURNING *;

-- name: GetUser :one
SELECT * FROM users
WHERE id = $1 LIMIT 1;

-- name: GetEvent :one
SELECT * FROM events
WHERE id = $1 LIMIT 1;

-- name: GetUsers :many
SELECT * FROM users
ORDER BY id;

-- name: GetEvents :many
SELECT * FROM events
ORDER BY start_date;

-- name: GetPassword :one
SELECT password FROM users
WHERE email = $1 LIMIT 1;

-- name: JoinEvent :one
INSERT INTO event_atendees (
  antendee_id, event_id
) VALUES (
$1, $2
)
RETURNING *;
