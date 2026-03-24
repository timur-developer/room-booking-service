package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"test-backend-1-timur-developer/internal/model"

	"github.com/google/uuid"
)

var (
	ErrInvalidRole        = errors.New("invalid role")
	ErrSystemUserNotFound = errors.New("system user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidSubject     = errors.New("invalid subject")
)

type SystemUserReader interface {
	GetSystemUserByRole(ctx context.Context, role model.Role) (model.User, error)
}

type UserCreator interface {
	CreateUser(ctx context.Context, user model.User) (model.User, error)
}

type PasswordUserReader interface {
	GetPasswordUserByEmail(ctx context.Context, email string) (model.User, error)
}

type UserByIDReader interface {
	GetUserByID(ctx context.Context, userID string) (model.User, error)
}

type PasswordService interface {
	Hash(password string) (string, error)
	Verify(hash, password string) (bool, error)
}

type TokenIssuer interface {
	IssueToken(userID, role string) (string, error)
}

type AuthUsecase interface {
	DummyLogin(ctx context.Context, role string) (string, error)
	Register(ctx context.Context, email, password, role string) (model.User, error)
	Login(ctx context.Context, email, password string) (string, error)
	ValidateSubject(ctx context.Context, userID, role string) error
}

type authUsecase struct {
	systemUserReader   SystemUserReader
	userCreator        UserCreator
	passwordUserReader PasswordUserReader
	userByIDReader     UserByIDReader
	passwordService    PasswordService
	tokenIssuer        TokenIssuer
}

func NewAuthUsecase(
	systemUserReader SystemUserReader,
	userCreator UserCreator,
	passwordUserReader PasswordUserReader,
	userByIDReader UserByIDReader,
	passwordService PasswordService,
	tokenIssuer TokenIssuer,
) AuthUsecase {
	return &authUsecase{
		systemUserReader:   systemUserReader,
		userCreator:        userCreator,
		passwordUserReader: passwordUserReader,
		userByIDReader:     userByIDReader,
		passwordService:    passwordService,
		tokenIssuer:        tokenIssuer,
	}
}

func (u *authUsecase) DummyLogin(ctx context.Context, role string) (string, error) {
	parsedRole, ok := model.ParseRole(role)
	if !ok {
		return "", ErrInvalidRole
	}

	user, err := u.systemUserReader.GetSystemUserByRole(ctx, parsedRole)
	if err != nil {
		if errors.Is(err, model.ErrUserNotFound) {
			return "", ErrSystemUserNotFound
		}

		return "", fmt.Errorf("get system user by role: %w", err)
	}

	token, err := u.tokenIssuer.IssueToken(user.ID, string(user.Role))
	if err != nil {
		return "", fmt.Errorf("issue token: %w", err)
	}

	return token, nil
}

func (u *authUsecase) Register(ctx context.Context, email, password, role string) (model.User, error) {
	parsedRole, ok := model.ParseRole(role)
	if !ok {
		return model.User{}, ErrInvalidRole
	}

	passwordHash, err := u.passwordService.Hash(password)
	if err != nil {
		return model.User{}, fmt.Errorf("hash password: %w", err)
	}

	user := model.User{
		ID:           uuid.NewString(),
		Email:        normalizeEmail(email),
		Role:         parsedRole,
		PasswordHash: passwordHash,
		IsSystem:     false,
	}

	createdUser, err := u.userCreator.CreateUser(ctx, user)
	if err != nil {
		if errors.Is(err, model.ErrUserEmailAlreadyExists) {
			return model.User{}, err
		}

		return model.User{}, fmt.Errorf("create user: %w", err)
	}

	return createdUser, nil
}

func (u *authUsecase) Login(ctx context.Context, email, password string) (string, error) {
	user, err := u.passwordUserReader.GetPasswordUserByEmail(ctx, normalizeEmail(email))
	if err != nil {
		if errors.Is(err, model.ErrUserNotFound) {
			return "", ErrInvalidCredentials
		}

		return "", fmt.Errorf("get password user by email: %w", err)
	}

	if strings.TrimSpace(user.PasswordHash) == "" {
		return "", ErrInvalidCredentials
	}

	valid, err := u.passwordService.Verify(user.PasswordHash, password)
	if err != nil {
		return "", fmt.Errorf("verify password: %w", err)
	}

	if !valid {
		return "", ErrInvalidCredentials
	}

	token, err := u.tokenIssuer.IssueToken(user.ID, string(user.Role))
	if err != nil {
		return "", fmt.Errorf("issue token: %w", err)
	}

	return token, nil
}

func (u *authUsecase) ValidateSubject(ctx context.Context, userID, role string) error {
	parsedRole, ok := model.ParseRole(role)
	if !ok {
		return ErrInvalidSubject
	}

	user, err := u.userByIDReader.GetUserByID(ctx, strings.TrimSpace(userID))
	if err != nil {
		if errors.Is(err, model.ErrUserNotFound) {
			return ErrInvalidSubject
		}

		return fmt.Errorf("get user by id: %w", err)
	}

	if user.Role != parsedRole {
		return ErrInvalidSubject
	}

	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
