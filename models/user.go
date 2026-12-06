package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Role string

const (
	RoleAdmin   Role = "admin"
	RoleCliente Role = "cliente"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	Role            Role       `json:"role" db:",default"`
	Ativo           bool       `json:"ativo"`
	ClienteID          *int64     `json:"cliente_id"`
	AvatarURL          string     `json:"avatar_url"`
	Whatsapp           string     `json:"whatsapp"`
	EnderecoEscritorio string     `json:"endereco_escritorio"`
	UltimoLogin        *time.Time `json:"ultimo_login"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Cliente *Cliente `json:"cliente,omitzero" model:"belongs_to"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u *User) IsAdmin() bool {
	return u != nil && u.Role == RoleAdmin && u.Ativo
}

func (u *User) IsCliente() bool {
	return u != nil && u.Role == RoleCliente && u.Ativo && u.ClienteID != nil
}

func AccessAdmin() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin())
	}
}

func AccessPortal() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsCliente() || user.IsAdmin())
	}
}
