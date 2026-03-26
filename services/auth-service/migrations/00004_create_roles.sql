-- +goose Up
CREATE TABLE roles (
    id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL
);

INSERT INTO roles (name) VALUES
('admin'),
('employee'),
('user');

-- +goose Down
DROP TABLE roles;
