-- name: GetAll :many
SELECT * FROM todos;

-- name: GetByID :one
SELECT * FROM todos WHERE id = $1;

-- name: Create :one
INSERT INTO todos (title, description, due_date)
VALUES ($1, $2, $3)
RETURNING *;

-- name: Update :one
UPDATE todos
SET title = $2, description = $3, due_date = $4, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: Delete :exec
DELETE FROM todos WHERE id = $1;