package usecase

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"test-backend-1-timur-developer/internal/model"
)

type stubUserReader struct {
	user  model.User
	err   error
	role  model.Role
	calls int
}

func (s *stubUserReader) GetSystemUserByRole(_ context.Context, role model.Role) (model.User, error) {
	s.calls++
	s.role = role

	if s.err != nil {
		return model.User{}, s.err
	}

	return s.user, nil
}

type stubTokenIssuer struct {
	token  string
	err    error
	userID string
	role   string
	calls  int
}

func (s *stubTokenIssuer) IssueToken(userID, role string) (string, error) {
	s.calls++
	s.userID = userID
	s.role = role

	if s.err != nil {
		return "", s.err
	}

	return s.token, nil
}

func TestAuthUsecaseDummyLoginAdminSuccess(t *testing.T) {
	t.Parallel()

	userReader := &stubUserReader{
		user: model.User{
			ID:       "00000000-0000-0000-0000-000000000001",
			Email:    "admin@example.com",
			Role:     model.RoleAdmin,
			IsSystem: true,
		},
	}
	tokenIssuer := &stubTokenIssuer{token: "admin-token"}
	authUsecase := NewAuthUsecase(userReader, tokenIssuer)

	token, err := authUsecase.DummyLogin(context.Background(), string(model.RoleAdmin))
	if err != nil {
		t.Fatalf("dummy login: %v", err)
	}

	if token != "admin-token" {
		t.Fatalf("unexpected token: %q", token)
	}

	if userReader.role != model.RoleAdmin {
		t.Fatalf("unexpected repo role: %q", userReader.role)
	}

	if tokenIssuer.userID != "00000000-0000-0000-0000-000000000001" {
		t.Fatalf("unexpected user id: %q", tokenIssuer.userID)
	}

	if tokenIssuer.role != string(model.RoleAdmin) {
		t.Fatalf("unexpected issuer role: %q", tokenIssuer.role)
	}
}

func TestAuthUsecaseDummyLoginUserSuccess(t *testing.T) {
	t.Parallel()

	userReader := &stubUserReader{
		user: model.User{
			ID:       "00000000-0000-0000-0000-000000000002",
			Email:    "user@example.com",
			Role:     model.RoleUser,
			IsSystem: true,
		},
	}
	tokenIssuer := &stubTokenIssuer{token: "user-token"}
	authUsecase := NewAuthUsecase(userReader, tokenIssuer)

	token, err := authUsecase.DummyLogin(context.Background(), string(model.RoleUser))
	if err != nil {
		t.Fatalf("dummy login: %v", err)
	}

	if token != "user-token" {
		t.Fatalf("unexpected token: %q", token)
	}

	if userReader.role != model.RoleUser {
		t.Fatalf("unexpected repo role: %q", userReader.role)
	}
}

func TestAuthUsecaseDummyLoginInvalidRole(t *testing.T) {
	t.Parallel()

	userReader := &stubUserReader{}
	tokenIssuer := &stubTokenIssuer{}
	authUsecase := NewAuthUsecase(userReader, tokenIssuer)

	_, err := authUsecase.DummyLogin(context.Background(), "manager")
	if !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("expected ErrInvalidRole, got %v", err)
	}

	if userReader.calls != 0 {
		t.Fatalf("user reader should not be called, got %d calls", userReader.calls)
	}

	if tokenIssuer.calls != 0 {
		t.Fatalf("token issuer should not be called, got %d calls", tokenIssuer.calls)
	}
}

func TestAuthUsecaseDummyLoginSystemUserNotFound(t *testing.T) {
	t.Parallel()

	userReader := &stubUserReader{err: model.ErrUserNotFound}
	tokenIssuer := &stubTokenIssuer{}
	authUsecase := NewAuthUsecase(userReader, tokenIssuer)

	_, err := authUsecase.DummyLogin(context.Background(), string(model.RoleAdmin))
	if !errors.Is(err, ErrSystemUserNotFound) {
		t.Fatalf("expected ErrSystemUserNotFound, got %v", err)
	}

	if tokenIssuer.calls != 0 {
		t.Fatalf("token issuer should not be called, got %d calls", tokenIssuer.calls)
	}
}

func TestAuthUsecaseDummyLoginWrappedSystemUserNotFound(t *testing.T) {
	t.Parallel()

	userReader := &stubUserReader{err: fmt.Errorf("read system user: %w", model.ErrUserNotFound)}
	tokenIssuer := &stubTokenIssuer{}
	authUsecase := NewAuthUsecase(userReader, tokenIssuer)

	_, err := authUsecase.DummyLogin(context.Background(), string(model.RoleAdmin))
	if !errors.Is(err, ErrSystemUserNotFound) {
		t.Fatalf("expected ErrSystemUserNotFound, got %v", err)
	}

	if tokenIssuer.calls != 0 {
		t.Fatalf("token issuer should not be called, got %d calls", tokenIssuer.calls)
	}
}

func TestAuthUsecaseDummyLoginTokenIssuerError(t *testing.T) {
	t.Parallel()

	tokenErr := errors.New("issue failed")
	userReader := &stubUserReader{
		user: model.User{
			ID:       "00000000-0000-0000-0000-000000000001",
			Role:     model.RoleAdmin,
			IsSystem: true,
		},
	}
	tokenIssuer := &stubTokenIssuer{err: tokenErr}
	authUsecase := NewAuthUsecase(userReader, tokenIssuer)

	_, err := authUsecase.DummyLogin(context.Background(), string(model.RoleAdmin))
	if !errors.Is(err, tokenErr) {
		t.Fatalf("expected wrapped token error, got %v", err)
	}
}
