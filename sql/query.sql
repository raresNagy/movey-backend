-- name: CreateUser :one
INSERT INTO users (
  name, email, password
) VALUES (
$1, $2, $3
)
RETURNING *;

-- name: CreateEvent :one
INSERT INTO events (
  name, description, start_date, creator_id
) VALUES (
$1, $2, $3, $4
)
RETURNING *;

-- name: GetUserById :one
SELECT * FROM users
WHERE id = $1 LIMIT 1;

-- name: GetUserByName :one
SELECT * FROM users
WHERE name = $1 LIMIT 1;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = $1 LIMIT 1;

-- name: GetEvent :one
SELECT * FROM events
WHERE id = $1 LIMIT 1;

-- name: CreateSession :one
INSERT INTO sessions (
  user_id,
  token,
  expires_at )
VALUES (
  $1, $2, $3
)
RETURNING *;

-- name: GetSessionsForUser :many
SELECT * FROM sessions
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: GetSessionByToken :one
SELECT * FROM sessions
WHERE token = $1 LIMIT 1;

-- name: DeleteSession :exec
DELETE FROM sessions
WHERE token = $1;

-- name: GetUserBySessionToken :one
SELECT u.* FROM users u
JOIN sessions s ON s.user_id = u.id
WHERE s.token = $1;


-- name: GetUsers :many
SELECT * FROM users
ORDER BY id;

-- name: GetEvents :many
SELECT * FROM events
ORDER BY created_at DESC;

-- name: JoinEvent :one
INSERT INTO event_atendees (
  antendee_id, event_id
) VALUES (
$1, $2
)
RETURNING *;

-- name: CountEventAttendees :one
SELECT COUNT(*) FROM event_atendees
WHERE event_id = $1;

-- name: IsUserAttendingEvent :one
SELECT EXISTS(
  SELECT 1 FROM event_atendees
  WHERE antendee_id = $1 AND event_id = $2
);

-- name: GetEventCreator :one
SELECT u.name FROM users u
JOIN events e ON e.creator_id = u.id
WHERE e.id = $1;
