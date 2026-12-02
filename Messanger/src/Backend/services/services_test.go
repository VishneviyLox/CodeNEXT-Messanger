package services

import (
	"testing"
	"time"

	model "Messanger/src/Backend/models"

	"github.com/golang-jwt/jwt/v5"
)

func TestHashPasswordAndCheckPassword(t *testing.T) {
	password := "S3cret!pass"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	if len(hash) == 0 {
		t.Fatal("HashPassword() returned empty hash")
	}
	if string(hash) == password {
		t.Fatal("HashPassword() returned plain password")
	}

	if err := CheckPassword(password, string(hash)); err != nil {
		t.Fatalf("CheckPassword() with correct password error = %v", err)
	}
	if err := CheckPassword("wrong", string(hash)); err == nil {
		t.Fatal("CheckPassword() accepted wrong password")
	}
}

func TestHashPasswordIsSalted(t *testing.T) {
	first, err := HashPassword("same")
	if err != nil {
		t.Fatalf("first HashPassword() error = %v", err)
	}
	second, err := HashPassword("same")
	if err != nil {
		t.Fatalf("second HashPassword() error = %v", err)
	}

	if string(first) == string(second) {
		t.Fatal("two hashes of the same password are equal, salt is missing")
	}
}

func TestCheckPasswordRejectsMalformedHash(t *testing.T) {
	if err := CheckPassword("password", "not-a-bcrypt-hash"); err == nil {
		t.Fatal("CheckPassword() accepted malformed hash")
	}
}

func TestGenerateAndValidateToken(t *testing.T) {
	oldSecret := jwtSecret
	jwtSecret = []byte("test-secret")
	t.Cleanup(func() { jwtSecret = oldSecret })

	token, err := GenerateToken(42, "neo")
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}
	if token == "" {
		t.Fatal("GenerateToken() returned empty token")
	}

	claims, err := ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}

	userID, ok := claims["user_id"].(float64)
	if !ok || int(userID) != 42 {
		t.Fatalf("user_id claim = %v, want 42", claims["user_id"])
	}
	if claims["nickname"] != "neo" {
		t.Fatalf("nickname claim = %v, want neo", claims["nickname"])
	}

	exp, ok := claims["exp"].(float64)
	if !ok {
		t.Fatalf("exp claim missing or wrong type: %v", claims["exp"])
	}
	ttl := time.Until(time.Unix(int64(exp), 0))
	if ttl < 23*time.Hour || ttl > 25*time.Hour {
		t.Fatalf("token ttl = %v, want about 24h", ttl)
	}
}

func TestValidateTokenRejectsGarbage(t *testing.T) {
	if _, err := ValidateToken("not.a.token"); err == nil {
		t.Fatal("ValidateToken() accepted garbage")
	}
	if _, err := ValidateToken(""); err == nil {
		t.Fatal("ValidateToken() accepted empty token")
	}
}

func TestValidateTokenRejectsWrongSignature(t *testing.T) {
	oldSecret := jwtSecret
	jwtSecret = []byte("test-secret")
	t.Cleanup(func() { jwtSecret = oldSecret })

	foreign := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": 1,
		"exp":     time.Now().Add(time.Hour).Unix(),
	})
	foreignToken, err := foreign.SignedString([]byte("another-secret"))
	if err != nil {
		t.Fatalf("failed to sign foreign token: %v", err)
	}

	if _, err := ValidateToken(foreignToken); err == nil {
		t.Fatal("ValidateToken() accepted token signed with another secret")
	}
}

func TestValidateTokenRejectsExpiredToken(t *testing.T) {
	oldSecret := jwtSecret
	jwtSecret = []byte("test-secret")
	t.Cleanup(func() { jwtSecret = oldSecret })

	expired := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": 1,
		"exp":     time.Now().Add(-time.Hour).Unix(),
	})
	token, err := expired.SignedString(jwtSecret)
	if err != nil {
		t.Fatalf("failed to sign expired token: %v", err)
	}

	if _, err := ValidateToken(token); err == nil {
		t.Fatal("ValidateToken() accepted expired token")
	}
}

func TestValidateTokenRejectsWrongSigningMethod(t *testing.T) {
	oldSecret := jwtSecret
	jwtSecret = []byte("test-secret")
	t.Cleanup(func() { jwtSecret = oldSecret })

	unsigned := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{
		"user_id": 1,
		"exp":     time.Now().Add(time.Hour).Unix(),
	})
	token, err := unsigned.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("failed to create unsigned token: %v", err)
	}

	if _, err := ValidateToken(token); err == nil {
		t.Fatal("ValidateToken() accepted token with alg=none")
	}
}

func TestIsOnline(t *testing.T) {
	tests := []struct {
		name     string
		lastSeen time.Time
		want     bool
	}{
		{name: "never seen", lastSeen: time.Time{}, want: false},
		{name: "just now", lastSeen: time.Now(), want: true},
		{name: "four minutes ago", lastSeen: time.Now().Add(-4 * time.Minute), want: true},
		{name: "six minutes ago", lastSeen: time.Now().Add(-6 * time.Minute), want: false},
		{name: "yesterday", lastSeen: time.Now().Add(-24 * time.Hour), want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := IsOnline(model.User{LastSeen: tc.lastSeen})
			if got != tc.want {
				t.Fatalf("IsOnline() = %v, want %v", got, tc.want)
			}
		})
	}
}
