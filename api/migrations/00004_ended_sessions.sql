-- ended_sessions: archive of ended sessions. When a session ends, its row is copied here
-- column by column (same names, 1:1 with sessions) and deleted from sessions.
-- How it ended is kept in one JSON column. Only signin requests that became
-- a session end up here.
-- id ... expires_at: same as in sessions
-- ended: how the session ended,
--        e.g. '{"at":"2026-10-20T18:30:00+05:00","reason":"terminated","by":587364927401230337,"by_session":587364927401230999}'
--        at:         when it ended
--        reason:     'logout', 'terminated', 'expired' or 'disabled'
--        by:         user who ended it; null when ended by the system
--        by_session: session (device) it was ended from; null when ended by the system

-- +goose Up
CREATE TABLE ended_sessions (
    id         BIGINT      PRIMARY KEY,
    user_id    BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    device     JSONB       NOT NULL,
    started_ip INET,
    started_at TIMESTAMPTZ NOT NULL,
    current_ip INET,
    current_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    ended      JSONB       NOT NULL CHECK (ended->>'reason' IN ('logout', 'terminated', 'expired', 'disabled'))
);

CREATE INDEX ended_sessions_user_id_idx ON ended_sessions (user_id);

-- +goose Down
DROP TABLE IF EXISTS ended_sessions;
