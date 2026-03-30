package domain

import "time"

type UserLoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type UserRegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type UpdateProfileRequest struct {
	FullName string `json:"full_name"`
	Phone    string `json:"phone"`
	Email    string `json:"email" validate:"omitempty,email"`
}

type UserProfileResponse struct {
	ID           uint64     `json:"id"`
	Email        string     `json:"email"`
	FullName     string     `json:"full_name"`
	Phone        string     `json:"phone"`
	CreatedAt    *time.Time `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
	IsGoogleUser bool       `json:"is_google_user"`
}

func (u *User) MapFromDomain(dto *UserProfileResponse) {
	dto.ID = u.ID
	dto.Email = u.Email
	dto.FullName = u.FullName
	dto.Phone = u.Phone
	if u.CreatedAt != nil {
		dto.CreatedAt = u.CreatedAt
	}
	if u.UpdatedAt != nil {
		dto.UpdatedAt = u.UpdatedAt
	}
	if u.GoogleID != "" {
		dto.IsGoogleUser = true
	}
}
