-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;


-- name: Getfeeds :many
SELECT feeds.name AS feed_name, feeds.url, users.name AS user_name
FROM feeds 
LEFT JOIN users ON feeds.user_id = users.id;

-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
	INSERT INTO feeds_follows (id, created_at, updated_at, user_id, feed_id) 
	VALUES ($1, $2, $3, $4, $5)
	RETURNING *
	)
SELECT 
	inserted_feed_follow.*, users.name as user_name, feeds.name as feed_name
FROM inserted_feed_follow
INNER JOIN users ON inserted_feed_follow.user_id = users.id
INNER JOIN feeds ON inserted_feed_follow.feed_id = feeds.id;

-- name: Getfeed :one
SELECT 
	id
FROM
	feeds
WHERE 
	url = $1;
-- name: GetFeedFollowsForUser :many
SELECT
	users.name AS userName, feeds.name AS feedName
FROM
	feeds_follows	
INNER JOIN users ON feeds_follows.user_id = users.id
INNER JOIN feeds ON feeds_follows.feed_id = feeds.id 
WHERE 
	feeds_follows.user_id = $1;



