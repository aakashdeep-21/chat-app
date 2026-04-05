-- Users table
CREATE TABLE IF NOT EXISTS users (
    uid          VARCHAR(128) PRIMARY KEY,  -- Firebase UID
    email        VARCHAR(255) UNIQUE NOT NULL,
    display_name VARCHAR(100) NOT NULL,
    created_at   TIMESTAMP DEFAULT NOW()
);

-- Messages table
CREATE TABLE IF NOT EXISTS messages (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sender_id    VARCHAR(128) NOT NULL REFERENCES users(uid),
    receiver_id  VARCHAR(128) NOT NULL REFERENCES users(uid),
    text         TEXT NOT NULL,
    is_read      BOOLEAN DEFAULT FALSE,
    timestamp    TIMESTAMP DEFAULT NOW()
);

-- Index for fast chat history queries
CREATE INDEX IF NOT EXISTS idx_messages_sender_receiver
ON messages(sender_id, receiver_id, timestamp DESC);
