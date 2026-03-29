CREATE TABLE sessions (
    session_id BINARY(16) PRIMARY KEY,
    user_id BIGINT NOT NULL,
    refresh_token_hash BINARY(32) NOT NULL,
    user_agent TEXT,
    ip_address VARCHAR(45),
    expires_at DATETIME(6) NOT NULL,
    last_used_at DATETIME(6) NULL,
    is_revoked BOOLEAN NOT NULL DEFAULT FALSE,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    CONSTRAINT fk_sessions_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
-- Indexes
CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);
CREATE INDEX idx_sessions_user_active ON sessions(user_id, is_revoked, expires_at);