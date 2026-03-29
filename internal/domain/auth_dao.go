package domain

import (
	"database/sql"
)

type SessionDAO struct {
	ID               sql.NullString
	UserID           sql.NullInt64
	RefreshTokenHash sql.NullString
	CreatedAt        sql.NullTime
	ExpiresAt        sql.NullTime
	IsRevoked        sql.NullBool
}

func (dao *SessionDAO) MapToDomain(domain *Session) {
	domain.ID = []byte(dao.ID.String)
	domain.UserID = uint64(dao.UserID.Int64)
	domain.RefreshTokenHash = []byte(dao.RefreshTokenHash.String)
	domain.CreatedAt = &dao.CreatedAt.Time
	domain.ExpiresAt = &dao.ExpiresAt.Time
	domain.IsRevoked = dao.IsRevoked.Bool
}
