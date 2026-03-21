package jwt

import (
	"errors"
	"testing"
	"time"

	golangjwt "github.com/golang-jwt/jwt/v5"

	"test-backend-1-timur-developer/internal/platform/clock"
)

type stubClock struct {
	now time.Time
}

func (s stubClock) Now() time.Time {
	return s.now
}

func TestServiceIssueAndParseToken(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 21, 12, 0, 0, 0, time.UTC)
	service := NewService("secret", time.Hour, stubClock{now: now})

	token, err := service.IssueToken("00000000-0000-0000-0000-000000000002", "user")
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	claims, err := service.ParseToken(token)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}

	if claims.UserID != "00000000-0000-0000-0000-000000000002" {
		t.Fatalf("unexpected user id: %s", claims.UserID)
	}

	if claims.Role != "user" {
		t.Fatalf("unexpected role: %s", claims.Role)
	}
}

func TestServiceParseInvalidSignature(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 21, 12, 0, 0, 0, time.UTC)
	issuer := NewService("secret", time.Hour, stubClock{now: now})
	parser := NewService("other-secret", time.Hour, stubClock{now: now})

	token, err := issuer.IssueToken("00000000-0000-0000-0000-000000000002", "user")
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	if _, err := parser.ParseToken(token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestServiceParseExpiredToken(t *testing.T) {
	t.Parallel()

	issueTime := time.Date(2026, 3, 21, 12, 0, 0, 0, time.UTC)
	parseTime := issueTime.Add(2 * time.Hour)

	issuer := NewService("secret", time.Hour, stubClock{now: issueTime})
	token, err := issuer.IssueToken("00000000-0000-0000-0000-000000000002", "user")
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	parser := NewService("secret", time.Hour, stubClock{now: parseTime})
	if _, err := parser.ParseToken(token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestServiceParseRejectsInvalidRole(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 21, 12, 0, 0, 0, time.UTC)
	service := NewService("secret", time.Hour, stubClock{now: now})

	token := golangjwt.NewWithClaims(golangjwt.SigningMethodHS256, Claims{
		UserID: "00000000-0000-0000-0000-000000000002",
		Role:   "manager",
		RegisteredClaims: golangjwt.RegisteredClaims{
			IssuedAt:  golangjwt.NewNumericDate(now),
			ExpiresAt: golangjwt.NewNumericDate(now.Add(time.Hour)),
		},
	})

	signed, err := token.SignedString([]byte("secret"))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	if _, err := service.ParseToken(signed); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestServiceParseRejectsInvalidUserID(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 21, 12, 0, 0, 0, time.UTC)
	service := NewService("secret", time.Hour, stubClock{now: now})

	token := golangjwt.NewWithClaims(golangjwt.SigningMethodHS256, Claims{
		UserID: "user-id",
		Role:   "user",
		RegisteredClaims: golangjwt.RegisteredClaims{
			IssuedAt:  golangjwt.NewNumericDate(now),
			ExpiresAt: golangjwt.NewNumericDate(now.Add(time.Hour)),
		},
	})

	signed, err := token.SignedString([]byte("secret"))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	if _, err := service.ParseToken(signed); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestServiceParseRejectsNonHS256(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 21, 12, 0, 0, 0, time.UTC)
	service := NewService("secret", time.Hour, stubClock{now: now})

	token := golangjwt.NewWithClaims(golangjwt.SigningMethodHS384, Claims{
		UserID: "00000000-0000-0000-0000-000000000002",
		Role:   "user",
		RegisteredClaims: golangjwt.RegisteredClaims{
			IssuedAt:  golangjwt.NewNumericDate(now),
			ExpiresAt: golangjwt.NewNumericDate(now.Add(time.Hour)),
		},
	})

	signed, err := token.SignedString([]byte("secret"))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	if _, err := service.ParseToken(signed); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

var _ clock.Clock = stubClock{}
