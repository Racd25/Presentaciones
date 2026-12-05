-- +goose Up
ALTER TABLE presentaciones ADD COLUMN client_id uuid UNIQUE;
-- +goose Down
ALTER TABLE presentaciones DROP COLUMN client_id;