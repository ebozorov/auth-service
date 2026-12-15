-- sessions: a signed-in device (session = device, as in Telegram).
-- Created from a signin request when its link is used: the request's id and
-- device are copied here and the request is deleted. When the session ends,
-- its data is copied to ended_sessions and the row is deleted.
-- id:           same as the signin request's id, e.g. 587364927401230338
-- user_id:      e.g. 587364927401230337
-- token_hash:   hash of the current refresh token, e.g. sha256('r7Xp...')
-- device:       from signin_requests.device
-- started_ip:   IP the link was opened from, e.g. '203.0.113.7'
-- started_at:   when the user signed in, e.g. '2026-10-15 09:01:30+05'
-- current_ip:   IP of the latest request, e.g. '198.51.100.4'
-- current_at:   time of the latest request, updated together with current_ip;
--               shown as "last active" in the device list
-- expires_at:   e.g. started_at + 30 days

-- +goose Up
CREATE TABLE sessions (
    id           BIGINT      PRIMARY KEY,
    user_id      BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash   TEXT        NOT NULL UNIQUE,
    device       JSONB       NOT NULL,
    started_ip   INET,
    started_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    current_ip   INET,
    current_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at   TIMESTAMPTZ NOT NULL
);

CREATE INDEX sessions_user_id_idx ON sessions (user_id);

-- +goose Down
DROP TABLE IF EXISTS sessions;
