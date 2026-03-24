package usecase

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"test-backend-1-timur-developer/internal/model"
)

type stubSystemUserReader struct {
	user  model.User
	err   error
	role  model.Role
	calls int
}

func (s *stubSystemUserReader) GetSystemUserByRole(_ context.Context, role model.Role) (model.User, error) {
	s.calls++
	s.role = role

	if s.err != nil {
		return model.User{}, s.err
	}

	return s.user, nil
}

type stubUserCreator struct {
	user  model.User
	err   error
	input model.User
	calls int
}

func (s *stubUserCreator) CreateUser(_ context.Context, user model.User) (model.User, error) {
	s.calls++
	s.input = user

	if s.err != nil {
		return model.User{}, s.err
	}

	if s.user.ID == "" {
		return user, nil
	}

	return s.user, nil
}

type stubPasswordUserReader struct {
	user  model.User
	err   error
	email string
	calls int
}

func (s *stubPasswordUserReader) GetPasswordUserByEmail(_ context.Context, email string) (model.User, error) {
	s.calls++
	s.email = email

	if s.err != nil {
		return model.User{}, s.err
	}

	return s.user, nil
}

type stubUserByIDReader struct {
	user   model.User
	err    error
	userID string
	calls  int
}

func (s *stubUserByIDReader) GetUserByID(_ context.Context, userID string) (model.User, error) {
	s.calls++
	s.userID = userID

	if s.err != nil {
		return model.User{}, s.err
	}

	return s.user, nil
}

type stubPasswordService struct {
	hashValue   string
	hashErr     error
	verifyValid bool
	verifyErr   error
	hashInput   string
	verifyHash  string
	verifyInput string
	hashCalls   int
	verifyCalls int
}

func (s *stubPasswordService) Hash(password string) (string, error) {
	s.hashCalls++
	s.hashInput = password

	if s.hashErr != nil {
		return "", s.hashErr
	}

	return s.hashValue, nil
}

func (s *stubPasswordService) Verify(hash, password string) (bool, error) {
	s.verifyCalls++
	s.verifyHash = hash
	s.verifyInput = password

	if s.verifyErr != nil {
		return false, s.verifyErr
	}

	return s.verifyValid, nil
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

	systemReader := &stubSystemUserReader{
		user: model.User{
			ID:       "00000000-0000-0000-0000-000000000001",
			Email:    "admin@example.com",
			Role:     model.RoleAdmin,
			IsSystem: true,
		},
	}
	tokenIssuer := &stubTokenIssuer{token: "admin-token"}
	authUsecase := NewAuthUsecase(systemReader, &stubUserCreator{}, &stubPasswordUserReader{}, &stubUserByIDReader{}, &stubPasswordService{}, tokenIssuer)

	token, err := authUsecase.DummyLogin(context.Background(), string(model.RoleAdmin))
	if err != nil {
		t.Fatalf("dummy login: %v", err)
	}

	if token != "admin-token" {
		t.Fatalf("unexpected token: %q", token)
	}

	if systemReader.role != model.RoleAdmin {
		t.Fatalf("unexpected repo role: %q", systemReader.role)
	}
}

func TestAuthUsecaseDummyLoginSystemUserNotFound(t *testing.T) {
	t.Parallel()

	systemReader := &stubSystemUserReader{err: model.ErrUserNotFound}
	authUsecase := NewAuthUsecase(systemReader, &stubUserCreator{}, &stubPasswordUserReader{}, &stubUserByIDReader{}, &stubPasswordService{}, &stubTokenIssuer{})

	_, err := authUsecase.DummyLogin(context.Background(), string(model.RoleAdmin))
	if !errors.Is(err, ErrSystemUserNotFound) {
		t.Fatalf("expected ErrSystemUserNotFound, got %v", err)
	}
}

func TestAuthUsecaseDummyLoginInvalidRole(t *testing.T) {
	t.Parallel()

	systemReader := &stubSystemUserReader{}
	tokenIssuer := &stubTokenIssuer{}
	authUsecase := NewAuthUsecase(systemReader, &stubUserCreator{}, &stubPasswordUserReader{}, &stubUserByIDReader{}, &stubPasswordService{}, tokenIssuer)

	_, err := authUsecase.DummyLogin(context.Background(), "manager")
	if !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("expected ErrInvalidRole, got %v", err)
	}

	if systemReader.calls != 0 {
		t.Fatalf("system reader should not be called, got %d calls", systemReader.calls)
	}

	if tokenIssuer.calls != 0 {
		t.Fatalf("token issuer should not be called, got %d calls", tokenIssuer.calls)
	}
}

func TestAuthUsecaseDummyLoginGenericReaderError(t *testing.T) {
	t.Parallel()

	readErr := errors.New("db unavailable")
	systemReader := &stubSystemUserReader{err: readErr}
	authUsecase := NewAuthUsecase(systemReader, &stubUserCreator{}, &stubPasswordUserReader{}, &stubUserByIDReader{}, &stubPasswordService{}, &stubTokenIssuer{})

	_, err := authUsecase.DummyLogin(context.Background(), string(model.RoleAdmin))
	if !errors.Is(err, readErr) {
		t.Fatalf("expected wrapped reader error, got %v", err)
	}
}

func TestAuthUsecaseDummyLoginTokenIssuerError(t *testing.T) {
	t.Parallel()

	tokenErr := errors.New("sign failed")
	systemReader := &stubSystemUserReader{
		user: model.User{
			ID:       "00000000-0000-0000-0000-000000000001",
			Email:    "admin@example.com",
			Role:     model.RoleAdmin,
			IsSystem: true,
		},
	}
	tokenIssuer := &stubTokenIssuer{err: tokenErr}
	authUsecase := NewAuthUsecase(systemReader, &stubUserCreator{}, &stubPasswordUserReader{}, &stubUserByIDReader{}, &stubPasswordService{}, tokenIssuer)

	_, err := authUsecase.DummyLogin(context.Background(), string(model.RoleAdmin))
	if !errors.Is(err, tokenErr) {
		t.Fatalf("expected wrapped token issuer error, got %v", err)
	}
}

func TestAuthUsecaseRegisterSuccess(t *testing.T) {
	t.Parallel()

	passwordService := &stubPasswordService{hashValue: "hashed-password"}
	userCreator := &stubUserCreator{
		user: model.User{
			ID:        "00000000-0000-0000-0000-000000000010",
			Email:     "user@example.com",
			Role:      model.RoleUser,
			CreatedAt: time.Date(2026, time.March, 23, 10, 0, 0, 0, time.UTC),
		},
	}
	authUsecase := NewAuthUsecase(&stubSystemUserReader{}, userCreator, &stubPasswordUserReader{}, &stubUserByIDReader{}, passwordService, &stubTokenIssuer{})

	user, err := authUsecase.Register(context.Background(), " User@Example.com ", "secret123", string(model.RoleUser))
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	if user.Email != "user@example.com" {
		t.Fatalf("unexpected user email: %q", user.Email)
	}

	if passwordService.hashInput != "secret123" {
		t.Fatalf("unexpected hash input: %q", passwordService.hashInput)
	}

	if userCreator.input.Email != "user@example.com" {
		t.Fatalf("unexpected normalized email: %q", userCreator.input.Email)
	}

	if userCreator.input.PasswordHash != "hashed-password" {
		t.Fatalf("unexpected password hash: %q", userCreator.input.PasswordHash)
	}
}

func TestAuthUsecaseRegisterInvalidRole(t *testing.T) {
	t.Parallel()

	passwordService := &stubPasswordService{}
	userCreator := &stubUserCreator{}
	authUsecase := NewAuthUsecase(&stubSystemUserReader{}, userCreator, &stubPasswordUserReader{}, &stubUserByIDReader{}, passwordService, &stubTokenIssuer{})

	_, err := authUsecase.Register(context.Background(), "user@example.com", "secret123", "manager")
	if !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("expected ErrInvalidRole, got %v", err)
	}

	if passwordService.hashCalls != 0 {
		t.Fatalf("password service should not be called, got %d calls", passwordService.hashCalls)
	}

	if userCreator.calls != 0 {
		t.Fatalf("user creator should not be called, got %d calls", userCreator.calls)
	}
}

func TestAuthUsecaseRegisterDuplicateEmail(t *testing.T) {
	t.Parallel()

	userCreator := &stubUserCreator{err: model.ErrUserEmailAlreadyExists}
	authUsecase := NewAuthUsecase(&stubSystemUserReader{}, userCreator, &stubPasswordUserReader{}, &stubUserByIDReader{}, &stubPasswordService{hashValue: "hash"}, &stubTokenIssuer{})

	_, err := authUsecase.Register(context.Background(), "user@example.com", "secret123", string(model.RoleUser))
	if !errors.Is(err, model.ErrUserEmailAlreadyExists) {
		t.Fatalf("expected ErrUserEmailAlreadyExists, got %v", err)
	}
}

func TestAuthUsecaseRegisterHashError(t *testing.T) {
	t.Parallel()

	hashErr := errors.New("hash failed")
	passwordService := &stubPasswordService{hashErr: hashErr}
	authUsecase := NewAuthUsecase(&stubSystemUserReader{}, &stubUserCreator{}, &stubPasswordUserReader{}, &stubUserByIDReader{}, passwordService, &stubTokenIssuer{})

	_, err := authUsecase.Register(context.Background(), "user@example.com", "secret123", string(model.RoleUser))
	if !errors.Is(err, hashErr) {
		t.Fatalf("expected hash error, got %v", err)
	}
}

func TestAuthUsecaseRegisterGenericCreateError(t *testing.T) {
	t.Parallel()

	createErr := errors.New("insert failed")
	userCreator := &stubUserCreator{err: createErr}
	authUsecase := NewAuthUsecase(&stubSystemUserReader{}, userCreator, &stubPasswordUserReader{}, &stubUserByIDReader{}, &stubPasswordService{hashValue: "hash"}, &stubTokenIssuer{})

	_, err := authUsecase.Register(context.Background(), "user@example.com", "secret123", string(model.RoleUser))
	if !errors.Is(err, createErr) {
		t.Fatalf("expected wrapped create error, got %v", err)
	}
}

func TestAuthUsecaseLoginSuccess(t *testing.T) {
	t.Parallel()

	passwordReader := &stubPasswordUserReader{
		user: model.User{
			ID:           "00000000-0000-0000-0000-000000000010",
			Email:        "user@example.com",
			Role:         model.RoleUser,
			PasswordHash: "stored-hash",
		},
	}
	passwordService := &stubPasswordService{verifyValid: true}
	tokenIssuer := &stubTokenIssuer{token: "user-token"}
	authUsecase := NewAuthUsecase(&stubSystemUserReader{}, &stubUserCreator{}, passwordReader, &stubUserByIDReader{}, passwordService, tokenIssuer)

	token, err := authUsecase.Login(context.Background(), " User@Example.com ", "secret123")
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	if token != "user-token" {
		t.Fatalf("unexpected token: %q", token)
	}

	if passwordReader.email != "user@example.com" {
		t.Fatalf("unexpected normalized email: %q", passwordReader.email)
	}

	if passwordService.verifyHash != "stored-hash" || passwordService.verifyInput != "secret123" {
		t.Fatalf("unexpected verify call: hash=%q password=%q", passwordService.verifyHash, passwordService.verifyInput)
	}
}

func TestAuthUsecaseLoginUserNotFound(t *testing.T) {
	t.Parallel()

	passwordReader := &stubPasswordUserReader{err: model.ErrUserNotFound}
	authUsecase := NewAuthUsecase(&stubSystemUserReader{}, &stubUserCreator{}, passwordReader, &stubUserByIDReader{}, &stubPasswordService{}, &stubTokenIssuer{})

	_, err := authUsecase.Login(context.Background(), "user@example.com", "secret123")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthUsecaseLoginGenericReadError(t *testing.T) {
	t.Parallel()

	readErr := errors.New("select failed")
	passwordReader := &stubPasswordUserReader{err: readErr}
	authUsecase := NewAuthUsecase(&stubSystemUserReader{}, &stubUserCreator{}, passwordReader, &stubUserByIDReader{}, &stubPasswordService{}, &stubTokenIssuer{})

	_, err := authUsecase.Login(context.Background(), "user@example.com", "secret123")
	if !errors.Is(err, readErr) {
		t.Fatalf("expected wrapped read error, got %v", err)
	}
}

func TestAuthUsecaseLoginEmptyPasswordHash(t *testing.T) {
	t.Parallel()

	passwordReader := &stubPasswordUserReader{
		user: model.User{
			ID:           "00000000-0000-0000-0000-000000000010",
			Email:        "user@example.com",
			Role:         model.RoleUser,
			PasswordHash: "",
		},
	}
	passwordService := &stubPasswordService{}
	authUsecase := NewAuthUsecase(&stubSystemUserReader{}, &stubUserCreator{}, passwordReader, &stubUserByIDReader{}, passwordService, &stubTokenIssuer{})

	_, err := authUsecase.Login(context.Background(), "user@example.com", "secret123")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	if passwordService.verifyCalls != 0 {
		t.Fatalf("password verify should not be called, got %d calls", passwordService.verifyCalls)
	}
}

func TestAuthUsecaseLoginPasswordMismatch(t *testing.T) {
	t.Parallel()

	passwordReader := &stubPasswordUserReader{
		user: model.User{
			ID:           "00000000-0000-0000-0000-000000000010",
			Email:        "user@example.com",
			Role:         model.RoleUser,
			PasswordHash: "stored-hash",
		},
	}
	passwordService := &stubPasswordService{verifyValid: false}
	authUsecase := NewAuthUsecase(&stubSystemUserReader{}, &stubUserCreator{}, passwordReader, &stubUserByIDReader{}, passwordService, &stubTokenIssuer{})

	_, err := authUsecase.Login(context.Background(), "user@example.com", "secret123")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthUsecaseLoginVerifyError(t *testing.T) {
	t.Parallel()

	verifyErr := errors.New("verify failed")
	passwordReader := &stubPasswordUserReader{
		user: model.User{
			ID:           "00000000-0000-0000-0000-000000000010",
			Email:        "user@example.com",
			Role:         model.RoleUser,
			PasswordHash: "stored-hash",
		},
	}
	passwordService := &stubPasswordService{verifyErr: verifyErr}
	authUsecase := NewAuthUsecase(&stubSystemUserReader{}, &stubUserCreator{}, passwordReader, &stubUserByIDReader{}, passwordService, &stubTokenIssuer{})

	_, err := authUsecase.Login(context.Background(), "user@example.com", "secret123")
	if !errors.Is(err, verifyErr) {
		t.Fatalf("expected verify error, got %v", err)
	}
}

func TestAuthUsecaseLoginTokenIssuerError(t *testing.T) {
	t.Parallel()

	tokenErr := errors.New("issue failed")
	passwordReader := &stubPasswordUserReader{
		user: model.User{
			ID:           "00000000-0000-0000-0000-000000000010",
			Email:        "user@example.com",
			Role:         model.RoleUser,
			PasswordHash: "stored-hash",
		},
	}
	passwordService := &stubPasswordService{verifyValid: true}
	tokenIssuer := &stubTokenIssuer{err: tokenErr}
	authUsecase := NewAuthUsecase(&stubSystemUserReader{}, &stubUserCreator{}, passwordReader, &stubUserByIDReader{}, passwordService, tokenIssuer)

	_, err := authUsecase.Login(context.Background(), "user@example.com", "secret123")
	if !errors.Is(err, tokenErr) {
		t.Fatalf("expected wrapped token error, got %v", err)
	}
}

func TestAuthUsecaseDummyLoginWrappedSystemUserNotFound(t *testing.T) {
	t.Parallel()

	systemReader := &stubSystemUserReader{err: fmt.Errorf("read system user: %w", model.ErrUserNotFound)}
	authUsecase := NewAuthUsecase(systemReader, &stubUserCreator{}, &stubPasswordUserReader{}, &stubUserByIDReader{}, &stubPasswordService{}, &stubTokenIssuer{})

	_, err := authUsecase.DummyLogin(context.Background(), string(model.RoleAdmin))
	if !errors.Is(err, ErrSystemUserNotFound) {
		t.Fatalf("expected ErrSystemUserNotFound, got %v", err)
	}
}

func TestAuthUsecaseValidateSubjectSuccess(t *testing.T) {
	t.Parallel()

	userByIDReader := &stubUserByIDReader{
		user: model.User{
			ID:    "00000000-0000-0000-0000-000000000010",
			Role:  model.RoleAdmin,
			Email: "admin@example.com",
		},
	}
	authUsecase := NewAuthUsecase(&stubSystemUserReader{}, &stubUserCreator{}, &stubPasswordUserReader{}, userByIDReader, &stubPasswordService{}, &stubTokenIssuer{})

	err := authUsecase.ValidateSubject(context.Background(), "00000000-0000-0000-0000-000000000010", string(model.RoleAdmin))
	if err != nil {
		t.Fatalf("validate subject: %v", err)
	}
}

func TestAuthUsecaseValidateSubjectUserNotFound(t *testing.T) {
	t.Parallel()

	userByIDReader := &stubUserByIDReader{err: model.ErrUserNotFound}
	authUsecase := NewAuthUsecase(&stubSystemUserReader{}, &stubUserCreator{}, &stubPasswordUserReader{}, userByIDReader, &stubPasswordService{}, &stubTokenIssuer{})

	err := authUsecase.ValidateSubject(context.Background(), "00000000-0000-0000-0000-000000000010", string(model.RoleAdmin))
	if !errors.Is(err, ErrInvalidSubject) {
		t.Fatalf("expected ErrInvalidSubject, got %v", err)
	}
}

func TestAuthUsecaseValidateSubjectRoleMismatch(t *testing.T) {
	t.Parallel()

	userByIDReader := &stubUserByIDReader{
		user: model.User{
			ID:   "00000000-0000-0000-0000-000000000010",
			Role: model.RoleUser,
		},
	}
	authUsecase := NewAuthUsecase(&stubSystemUserReader{}, &stubUserCreator{}, &stubPasswordUserReader{}, userByIDReader, &stubPasswordService{}, &stubTokenIssuer{})

	err := authUsecase.ValidateSubject(context.Background(), "00000000-0000-0000-0000-000000000010", string(model.RoleAdmin))
	if !errors.Is(err, ErrInvalidSubject) {
		t.Fatalf("expected ErrInvalidSubject, got %v", err)
	}
}

func TestAuthUsecaseValidateSubjectInvalidRole(t *testing.T) {
	t.Parallel()

	userByIDReader := &stubUserByIDReader{}
	authUsecase := NewAuthUsecase(&stubSystemUserReader{}, &stubUserCreator{}, &stubPasswordUserReader{}, userByIDReader, &stubPasswordService{}, &stubTokenIssuer{})

	err := authUsecase.ValidateSubject(context.Background(), "00000000-0000-0000-0000-000000000010", "manager")
	if !errors.Is(err, ErrInvalidSubject) {
		t.Fatalf("expected ErrInvalidSubject, got %v", err)
	}

	if userByIDReader.calls != 0 {
		t.Fatalf("userByID reader should not be called, got %d calls", userByIDReader.calls)
	}
}

func TestAuthUsecaseValidateSubjectGenericReadError(t *testing.T) {
	t.Parallel()

	readErr := errors.New("read failed")
	userByIDReader := &stubUserByIDReader{err: readErr}
	authUsecase := NewAuthUsecase(&stubSystemUserReader{}, &stubUserCreator{}, &stubPasswordUserReader{}, userByIDReader, &stubPasswordService{}, &stubTokenIssuer{})

	err := authUsecase.ValidateSubject(context.Background(), "00000000-0000-0000-0000-000000000010", string(model.RoleAdmin))
	if !errors.Is(err, readErr) {
		t.Fatalf("expected wrapped read error, got %v", err)
	}
}
