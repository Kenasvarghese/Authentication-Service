package repo

const (
	getUserByEmail = `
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

	createUser = `
INSERT INTO users (
    email,
    password_hash
) VALUES (?, ?)`
)
