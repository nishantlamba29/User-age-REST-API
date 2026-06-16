-- These are the SQL queries that SQLC uses to generate Go code.
-- Each query has a special comment that tells SQLC:
--   1. The function name to generate (e.g., CreateUser)
--   2. The return type (:one, :many, :exec, :execlastid)

-- name: CreateUser :execlastid
-- :execlastid means "execute this query and return the last inserted ID"
INSERT INTO users (name, dob) VALUES (?, ?);

-- name: GetUserByID :one
-- :one means "return exactly one row"
SELECT id, name, dob FROM users WHERE id = ?;

-- name: ListUsers :many
-- :many means "return multiple rows"
SELECT id, name, dob FROM users;

-- name: UpdateUser :exec
-- :exec means "just execute the query, don't return anything"
UPDATE users SET name = ?, dob = ? WHERE id = ?;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = ?;
