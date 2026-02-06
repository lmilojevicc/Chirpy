-- name: CreateChirp :one
INSERT INTO
    chirps (id, created_at, updated_at, body, user_id)
VALUES
    (gen_random_uuid(), NOW(), NOW(), $1, $2)
RETURNING
    *;

-- name: GetChirp :one
SELECT
    *
FROM
    chirps
WHERE
    id = $1;

-- name: DeleteChirpById :one
DELETE 
FROM chirps
WHERE id = $1 AND user_id = $2
RETURNING *;

-- name: GetChirps :many
SELECT *
FROM chirps
WHERE (@has_author_id::bool = false OR user_id = @author_id)
ORDER BY 
    CASE WHEN @sort_desc::bool THEN created_at END DESC,
    CASE WHEN @sort_desc::bool = false THEN created_at END ASC;
