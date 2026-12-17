package auth

import (
	"strings"
	"testing"
)

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("geheimes-passwort")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("unexpected hash format: %s", hash)
	}

	ok, err := VerifyPassword(hash, "geheimes-passwort")
	if err != nil || !ok {
		t.Fatalf("correct password rejected: ok=%v err=%v", ok, err)
	}
	ok, err = VerifyPassword(hash, "falsch")
	if err != nil || ok {
		t.Fatalf("wrong password accepted: ok=%v err=%v", ok, err)
	}
	if _, err := VerifyPassword("not-a-hash", "x"); err == nil {
		t.Fatal("malformed hash should fail")
	}
}

func TestGenerateTemporaryPassword(t *testing.T) {
	a, _ := GenerateTemporaryPassword()
	b, _ := GenerateTemporaryPassword()
	if len(a) != 14 || a == b {
		t.Fatalf("weak temporary passwords: %q %q", a, b)
	}
	if strings.ContainsAny(a, "0O1lI") {
		t.Fatalf("temporary password contains look-alike characters: %q", a)
	}
}
