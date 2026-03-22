package user

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidEmail    = errors.New("invalid email")
	ErrInvalidNickname = errors.New("invalid nickname")
	ErrInvalidStatus   = errors.New("invalid user status")
	ErrUserNotFound    = errors.New("user not found")
	ErrUserDisabled    = errors.New("user disabled")
)

type Role string

type Status string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"

	StatusActive   Status = "active"
	StatusDisabled Status = "disabled"
)

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	Nickname     string
	Bio          string
	Role         Role
	Status       Status
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func New(email string, passwordHash string, nickname string) (User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	nickname = strings.TrimSpace(nickname)

	if !strings.Contains(email, "@") {
		return User{}, ErrInvalidEmail
	}
	if nickname == "" {
		return User{}, ErrInvalidNickname
	}

	return User{
		Email:        email,
		PasswordHash: passwordHash,
		Nickname:     nickname,
		Bio:          "",
		Role:         RoleUser,
		Status:       StatusActive,
	}, nil
}

func (u *User) UpdateProfile(nickname string, bio string) error {
	nickname = strings.TrimSpace(nickname)
	if nickname == "" {
		return ErrInvalidNickname
	}

	u.Nickname = nickname
	u.Bio = strings.TrimSpace(bio)
	return nil
}

func (u *User) UpdateStatus(status Status) error {
	if status != StatusActive && status != StatusDisabled {
		return ErrInvalidStatus
	}
	u.Status = status
	return nil
}

func (u User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

func (u User) IsDisabled() bool {
	return u.Status == StatusDisabled
}
