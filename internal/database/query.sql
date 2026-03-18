-- internal/database/query.sql

-- name: CreateUser :one
INSERT INTO users (name, email, role)
VALUES ($1, $2, $3)
RETURNING *;

-- name: CreateAsset :one
INSERT INTO assets (hostname, ip_address, user_id)
VALUES ($1, $2, $3)
RETURNING *;

-- name: CreateVulnerability :one
INSERT INTO vulnerabilities (asset_id, title, severity, status)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetUser :one
SELECT * FROM users
WHERE id = $1 LIMIT 1;

-- name: GetAssetsByUser :many
SELECT * FROM assets
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: GetAssetVulnerabilities :many
SELECT * FROM vulnerabilities
WHERE asset_id = $1
ORDER BY 
  CASE severity
    WHEN 'critical' THEN 1
    WHEN 'high' THEN 2
    WHEN 'medium' THEN 3
    WHEN 'low' THEN 4
    ELSE 5
  END;
