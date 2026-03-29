package domain

import (
	"database/sql"
)

type UserDAO struct {
	ID           sql.NullInt64
	Email        sql.NullString
	PasswordHash sql.NullString
	FullName     sql.NullString
	Phone        sql.NullString
	GoogleID     sql.NullString
	CreatedAt    sql.NullTime
	UpdatedAt    sql.NullTime
}

func (dao *UserDAO) MapToDomain(domain *User) {
	domain.ID = dao.ID.Int64
	domain.Email = dao.Email.String
	domain.PasswordHash = dao.PasswordHash.String
	domain.FullName = dao.FullName.String
	domain.Phone = dao.Phone.String
	domain.GoogleID = dao.GoogleID.String
	domain.CreatedAt = dao.CreatedAt.Time
	domain.UpdatedAt = dao.UpdatedAt.Time
}
