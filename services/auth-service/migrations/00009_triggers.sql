-- +goose Up

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();


-- +goose Down

DROP TRIGGER IF EXISTS trg_users_updated_at ON users;

-- +goose StatementBegin
DROP FUNCTION IF EXISTS set_updated_at;
-- +goose StatementEnd
