-- +goose Up
CREATE TABLE books (
  id    INTEGER PRIMARY KEY,
  title TEXT NOT NULL
);

-- +goose Down
DROP TABLE books;
