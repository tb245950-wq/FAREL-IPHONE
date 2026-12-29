package auth

import (
	"strings"
	"testing"
)

func TestPasswordPolicyAndHash(t *testing.T) {
	if ValidPassword("short") || !ValidPassword("this-is-a-long-password") || !ValidPassword(strings.Repeat("a", 64)) {
		t.Fatal("password length policy is wrong")
	}
	hash, err := HashPassword("this-is-a-long-password")
	if err != nil || !VerifyPassword(hash, "this-is-a-long-password") || VerifyPassword(hash, "wrong-password") || VerifyPassword("synthetic-no-login", "anything") {
		t.Fatal("password hash verification failed")
	}
	second, err := HashPassword("this-is-a-long-password")
	if err != nil || second == hash {
		t.Fatal("per-password random salt is missing")
	}
}
