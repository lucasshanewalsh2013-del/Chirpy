-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, hashed_password, email)
VALUES (
    gen_random_uuid(),
    NOW(),
    NOW(),
    $1,
    $2
)
RETURNING *;

-- name: DeleteUsers :exec
DELETE FROM users;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = $1;

-- name: UpdateUsers :one
UPDATE users
SET email = $2, updated_at = NOW(), hashed_password = $3
WHERE id = $1
RETURNING *;

-- name: ChirpyRedSet :exec
UPDATE users
SET is_chirpy_red = TRUE
WHERE id = $1;