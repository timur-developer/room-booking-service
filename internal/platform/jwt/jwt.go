package jwt

import (
	"errors"
	"fmt"
	"strings"
	"time"

	golangjwt "github.com/golang-jwt/jwt/v5"

	"test-backend-1-timur-developer/internal/platform/clock"
)

var ErrInvalidToken = errors.New("invalid token")

const (
	roleAdmin = "admin"
	roleUser  = "user"
)

type Claims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	golangjwt.RegisteredClaims
}

type Service struct {
	secret []byte
	ttl    time.Duration
	clock  clock.Clock
}

func NewService(secret string, ttl time.Duration, clk clock.Clock) *Service {
	return &Service{
		secret: []byte(secret),
		ttl:    ttl,
		clock:  clk,
	}
}

func (s *Service) IssueToken(userID, role string) (string, error) {
	now := s.clock.Now()

	token := golangjwt.NewWithClaims(golangjwt.SigningMethodHS256, Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: golangjwt.RegisteredClaims{
			IssuedAt:  golangjwt.NewNumericDate(now),
			ExpiresAt: golangjwt.NewNumericDate(now.Add(s.ttl)),
		},
	})

	signed, err := token.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}

	return signed, nil
}

func (s *Service) ParseToken(token string) (Claims, error) {
	claims := Claims{}
	parser := golangjwt.NewParser(
		golangjwt.WithTimeFunc(s.clock.Now),
		golangjwt.WithValidMethods([]string{golangjwt.SigningMethodHS256.Alg()}),
	)

	parsed, err := parser.ParseWithClaims(token, &claims, func(t *golangjwt.Token) (any, error) {
		if t.Method != golangjwt.SigningMethodHS256 {
			return nil, ErrInvalidToken
		}

		return s.secret, nil
	})
	if err != nil {
		return Claims{}, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}

	if !parsed.Valid || !isValidUUID(claims.UserID) || !isValidRole(claims.Role) {
		return Claims{}, ErrInvalidToken
	}

	return claims, nil
}

func isValidRole(role string) bool {
	switch role {
	case roleAdmin, roleUser:
		return true
	default:
		return false
	}
}

func isValidUUID(value string) bool {
	if len(value) != 36 {
		return false
	}

	for i, ch := range value {
		switch i {
		case 8, 13, 18, 23:
			if ch != '-' {
				return false
			}
		default:
			if !strings.ContainsRune("0123456789abcdefABCDEF", ch) {
				return false
			}
		}
	}

	return true
}
