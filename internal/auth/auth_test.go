package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMakeJWTAndValidateJWT(t *testing.T) {
	id := uuid.New()
	secretString := "baba chops"
	expirationDuration := time.Second * 30
	signedString, err := MakeJWT(id, secretString, expirationDuration)
	if err != nil {
		t.Fatalf("unexpected error bozo: %v", err)
	}

	if signedString == "" {
		t.Fatalf("expected result to be non-empty")
	}

	parsedID, err := ValidateJWT(signedString, secretString)
	if err != nil {
		t.Fatalf("unexpected error bozo: %v", err)
	}
	if parsedID != id {
		t.Fatalf("wrong id bozo: got %v, want %v", parsedID, id)
	}
}
