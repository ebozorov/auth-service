-- signin_requests: one row per "enter email" step; a magic link is emailed for it.
-- The link works only on the device that started the request: it holds the
-- device secret (cookie in a browser, stored by the app). A link opened
-- anywhere else does nothing. Rows are created only for existing, enabled users.
-- Data moves table to table: when the link is used, the needed data is copied
-- to sessions (same id) and the row is deleted. Rows that never become a
-- session are deleted by the periodic cleanup.
-- id:           Sonyflake id, kept in sessions and ended_sessions, e.g. 587364927401230338
-- user_id:      e.g. 587364927401230337
-- token_hash:   hash of the magic link token, e.g. sha256('q8Zk...')
-- secret_hash:  hash of the device secret only the requesting device knows
-- device:       device info sent by the client, or parsed from User-Agent,
--               e.g. '{"name":"iPhone 15","os":"iOS 18","client":"MyApp 2.4","source":"client"}'
--               e.g. '{"name":"","os":"","client":"curl 8.5.0","source":"user_agent"}'
-- requested_ip: IP the email was entered from, e.g. '203.0.113.7'
-- requested_at: when the email was entered, e.g. '2026-10-15 09:00:00+05'
-- expires_at:   e.g. requested_at + 10 minutes

-- +goose Up
CREATE TABLE signin_requests (
    id           BIGINT      PRIMARY KEY,
    user_id      BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash   TEXT        NOT NULL UNIQUE,
    secret_hash  TEXT        NOT NULL,
    device       JSONB       NOT NULL,
    requested_ip INET,
    requested_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at   TIMESTAMPTZ NOT NULL
);

-- Rate limit: how many signin requests a user made in the last hour.
CREATE INDEX signin_requests_user_id_requested_at_idx ON signin_requests (user_id, requested_at);

-- +goose Down
DROP TABLE IF EXISTS signin_requests;
