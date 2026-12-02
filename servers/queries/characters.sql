-- name: CreateCharacter :exec
INSERT INTO characters (id, account_id, name, race, map_id, pos_x, pos_y)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetCharacterByAccount :one
SELECT id, account_id, name, race, map_id, pos_x, pos_y
FROM characters
WHERE account_id = $1;

-- name: UpdateCharacterLocation :exec
UPDATE characters
SET map_id = $2, pos_x = $3, pos_y = $4, updated_at = now()
WHERE id = $1;
