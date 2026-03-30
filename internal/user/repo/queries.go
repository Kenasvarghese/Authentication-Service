package repo

const (
	queryGetUserByEmail = `
SELECT id,
    email,
    password_hash,
    full_name,
    phone,
    google_id,
    created_at,
    updated_at
FROM users
WHERE email = ?`

	queryGetUserByID = `
SELECT id,
    email,
    password_hash,
    full_name,
    phone,
    google_id,
    created_at,
    updated_at
FROM users
WHERE id = ?`

	queryCreateUser = `
INSERT INTO users (
    email,
    password_hash
) VALUES (?, ?)`

	queryCreateUserWithGoogle = `
INSERT INTO users (
    email,
    google_id
) VALUES (?, ?)`

	queryGetUserByToken = `
SELECT id,
    email,
    password_hash,
    full_name,
    phone,
    google_id,
    users.created_at,
    users.updated_at
FROM users
JOIN sessions ON users.id = sessions.user_id
WHERE sessions.refresh_token_hash = ?`

	queryUpdateProfile = `
UPDATE users
SET %s
WHERE id = ?`
)
