-- +goose Up
CREATE TABLE feeds (
  id UUID PRIMARY KEY NOT NULL,
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL,
  name VARCHAR NOT NULL,
  url VARCHAR NOT NULL UNIQUE
);

-- +goose Down
DROP TABLE feeds;
