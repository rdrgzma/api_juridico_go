package ged

import (
	"testing"

	"app/models"
)

func TestGEDZeroTrustIsolation(t *testing.T) {
	c1 := int64(1)
	c2 := int64(2)

	userA := &models.User{ID: 10, Role: models.RoleCliente, Ativo: true, ClienteID: &c1}
	userB := &models.User{ID: 20, Role: models.RoleCliente, Ativo: true, ClienteID: &c1}
	userOtherTenant := &models.User{ID: 30, Role: models.RoleCliente, Ativo: true, ClienteID: &c2}
	admin1 := &models.User{ID: 1, Role: models.RoleAdmin, Ativo: true}
	admin2 := &models.User{ID: 2, Role: models.RoleAdmin, Ativo: true}

	privadoA := models.GedDocumento{
		EscopoTenant: "portal",
		ClienteID:    &c1,
		OwnerUserID:  10,
		Visibilidade: "privado",
	}

	if !PortalCanRead(privadoA, userA, c1) {
		t.Fatal("dono deve ler seu documento privado")
	}
	if PortalCanRead(privadoA, userB, c1) {
		t.Fatal("outro colaborador do mesmo escritório NÃO deve ler documento privado")
	}
	if PortalCanRead(privadoA, admin1, c1) {
		t.Fatal("admin NÃO deve ler documento privado de usuário do portal")
	}
	if PortalCanModify(privadoA, userB, c1) {
		t.Fatal("outro colaborador NÃO deve modificar documento privado")
	}

	globalTenant1 := models.GedDocumento{
		EscopoTenant: "portal",
		ClienteID:    &c1,
		OwnerUserID:  10,
		Visibilidade: "escritorio",
	}
	if !PortalCanRead(globalTenant1, userB, c1) {
		t.Fatal("colaborador do mesmo escritório deve ler arquivo global do escritório")
	}
	if PortalCanRead(globalTenant1, userOtherTenant, c2) {
		t.Fatal("outro cliente SaaS NÃO deve acessar arquivo de outro tenant")
	}

	adminPrivado := models.GedDocumento{
		EscopoTenant: "admin_saas",
		OwnerUserID:  1,
		Visibilidade: "privado",
	}
	if !AdminCanRead(adminPrivado, admin1) {
		t.Fatal("admin dono deve ler seu arquivo privado")
	}
	if AdminCanRead(adminPrivado, admin2) {
		t.Fatal("outro admin NÃO deve ler arquivo privado de admin1")
	}
	if PortalCanRead(adminPrivado, userA, c1) {
		t.Fatal("usuário do portal NÃO deve acessar arquivo admin_saas")
	}
}
