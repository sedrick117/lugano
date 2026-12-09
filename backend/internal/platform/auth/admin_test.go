package auth

import "testing"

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
