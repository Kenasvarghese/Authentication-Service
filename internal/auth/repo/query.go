package repo

const (
	queryCreateSession = `
INSERT INTO sessions (
        session_id,
        user_id,
        refresh_token_hash,
        expires_at
    )
VALUES (?, ?, ?, ?)`

	queryRevokeSession = `
UPDATE sessions
SET is_revoked = TRUE
WHERE user_id = ? AND refresh_token_hash = ?
`

	queryGetSession = `
SELECT 
    session_id,
    user_id,
    refresh_token_hash,
    expires_at,
    is_revoked,
    created_at
FROM sessions
WHERE refresh_token_hash = ?
`

	queryUpdateRefreshToken = `
UPDATE sessions
SET refresh_token_hash = ?,
    expires_at = ?
WHERE refresh_token_hash = ?
`
)
