package helpers

import (
	"strings"
	"testing"
)

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		valid    bool
	}{
		{"too short", strings.Repeat("a", MinPasswordLength-1), false},
		{"minimum length", strings.Repeat("a", MinPasswordLength), true},
		{"maximum length", strings.Repeat("a", MaxPasswordLength), true},
		{"too long", strings.Repeat("a", MaxPasswordLength+1), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidatePassword(tt.password) == ""; got != tt.valid {
				t.Fatalf("ValidatePassword() valid = %v, want %v", got, tt.valid)
			}
		})
	}
}

func TestHashPassword_VerifiesOnlyTheRightPassword(t *testing.T) {
	hash, err := HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if VerifyPassword("correct horse", hash) == false {
		t.Fatal("VerifyPassword() rejected the right password")
	}
	if VerifyPassword("wrong horse", hash) == true {
		t.Fatal("VerifyPassword() accepted a wrong password")
	}
	other, err := HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if other == hash {
		t.Fatal("two hashes of the same password are equal; the salt is not random")
	}
}

func TestVerifyDummyPassword_DoesNotPanic(t *testing.T) {
	VerifyDummyPassword("anything")
}
