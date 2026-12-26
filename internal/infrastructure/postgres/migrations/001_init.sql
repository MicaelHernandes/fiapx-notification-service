CREATE TABLE IF NOT EXISTS notifications (
    id         UUID PRIMARY KEY,
    event_id   TEXT        NOT NULL UNIQUE,
    video_id   TEXT        NOT NULL,
    recipient  TEXT        NOT NULL,
    kind       TEXT        NOT NULL CHECK (kind IN ('VIDEO_DONE', 'VIDEO_FAILED')),
    subject    TEXT        NOT NULL,
    body       TEXT        NOT NULL,
    sent_at    TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_notifications_video ON notifications (video_id);
