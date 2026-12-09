package auth

import (
	"context"
	"testing"
)

func TestHashAndVerifyPassword(t *testing.T) {
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("esperaba error para contraseña menor a 8 caracteres")
	}

	secret := "Lugano2026Acceso"
	hash, err := HashPassword(secret)
	if err != nil {
		t.Fatalf("error inesperado al hashear: %v", err)
	}
	if hash == secret {
		t.Fatal("el hash no debe coincidir con texto plano")
	}
	if !VerifyPassword(hash, secret) {
		t.Fatal("esperaba verificación positiva")
	}
	if VerifyPassword(hash, "otra-clave") {
		t.Fatal("esperaba verificación negativa para contraseña incorrecta")
	}
	if VerifyPassword(hash, "") {
		t.Fatal("esperaba verificación negativa para contraseña vacía")
	}
}

func TestRateLimitWindow(t *testing.T) {
	a := &Admin{}
	for i := 0; i < 12; i++ {
		if !a.allow() {
			t.Fatalf("intento %d debió permitirse", i+1)
		}
	}
	if a.allow() {
		t.Fatal("el intento 13 dentro del minuto debía bloquearse")
	}
}

func TestEnsureListedUsersRejectsBadEntries(t *testing.T) {
	a := &Admin{}
	for _, spec := range []string{
		"solo|dueno|Nombre",
		"x|jefe|Nombre|$2a$12$abcdefghijklmnopqrstuuJ0Zy7Q0Zy7Q0Zy7Q0Zy7Q0Zy7Q0Zy7Q",
		"x|dueno|Nombre|texto-plano",
	} {
		if _, err := a.EnsureListedUsers(context.Background(), spec); err == nil {
			t.Errorf("esperaba error para %q", spec)
		}
	}
	if users, err := a.EnsureListedUsers(context.Background(), " ; "); err != nil || len(users) != 0 {
		t.Fatalf("una lista vacía no debe hacer nada: %v %v", users, err)
	}
}
