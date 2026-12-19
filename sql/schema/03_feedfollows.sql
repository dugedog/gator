-- +goose Up
CREATE TABLE feeds_follows (id UUID PRIMARY KEY, created_at TIMESTAMP NOT NULL, UPDATED_AT TIMESTAMP NOT NULL, user_id UUID NOT NULL, feed_id UUID NOT NULL, UNIQUE(user_id, feed_id), FOREIGN KEY(user_id) REFERENCES users(id) on DELETE CASCADE);


-- +goose Down
DROP TABLE feeds_follows;
