package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

func RegistrarEvento(ctx context.Context, user *models.User, acao, alvo, detalhe, ip string) {
	var userID *int64
	var userEmail string
	if user != nil {
		id := user.ID
		userID = &id
		userEmail = user.Email
	}

	ev := models.Evento{
		Momento:   date.Now(ctx).UTC(),
		UserID:    userID,
		UserEmail: userEmail,
		Acao:      acao,
		Alvo:      alvo,
		Detalhe:   detalhe,
		IP:        ip,
	}

	_ = model.Create(ctx, &ev)
}
