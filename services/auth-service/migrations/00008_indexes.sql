-- +goose Up
CREATE INDEX idx_identities_user_id ON identities(user_id);
CREATE INDEX idx_identities_email ON identities(email);

CREATE INDEX idx_refresh_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_token_hash ON refresh_tokens(token_hash);

CREATE INDEX idx_verification_user_id ON verification_tokens(user_id);

CREATE UNIQUE INDEX idx_verification_token_hash ON verification_tokens(token_hash);
CREATE INDEX idx_verification_lookup
ON verification_tokens(token_hash, purpose)
WHERE used_at IS NULL;

-- +goose Down
DROP INDEX idx_identities_user_id;
DROP INDEX idx_identities_email;
DROP INDEX idx_refresh_user_id;
DROP INDEX idx_refresh_token_hash;
DROP INDEX idx_verification_user_id;
