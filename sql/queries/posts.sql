-- name: GetOrCreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (url) DO UPDATE SET updated_at = EXCLUDED.updated_at
RETURNING *;

-- name: GetPosts :many
SELECT *
FROM posts
ORDER BY published_at DESC NULLS LAST
LIMIT $1;

-- name: GetPostByHash :one
SELECT *
FROM posts
WHERE content_hash = $1;

-- name: CreatePost :one
INSERT INTO posts (id, created_at, updated_at, title, url, content, content_hash, published_at, feed_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;
