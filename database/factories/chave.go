package factories

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"

	"go.laravel.com/factory"

	"app/models"
)

var Chave = factory.New(func(fake *factory.Faker) models.Chave {
	raw := make([]byte, 24)
	_, _ = rand.Read(raw)
	plain := "rj_live_" + hex.EncodeToString(raw)
	sum := sha256.Sum256([]byte(plain))

	return models.Chave{
		Nome:    "Chave " + fake.Word(),
		Prefixo: plain[:16],
		Hash:    hex.EncodeToString(sum[:]),
	}
})
