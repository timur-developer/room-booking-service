package usecase

import (
	"context"
	"errors"
	"fmt"

	"test-backend-1-timur-developer/internal/model"
)

var (
	ErrInvalidRole        = errors.New("invalid role")
	ErrSystemUserNotFound = errors.New("system user not found")
)

type UserReader interface {
	GetSystemUserByRole(ctx context.Context, role model.Role) (model.User, error)
}

type TokenIssuer interface {
	IssueToken(userID, role string) (string, error)
}

type AuthUsecase interface {
	DummyLogin(ctx context.Context, role string) (string, error)
}

type authUsecase struct {
	userReader  UserReader
	tokenIssuer TokenIssuer
}

func NewAuthUsecase(userReader UserReader, tokenIssuer TokenIssuer) AuthUsecase {
	return &authUsecase{
		userReader:  userReader,
		tokenIssuer: tokenIssuer,
	}
}

func (u *authUsecase) DummyLogin(ctx context.Context, role string) (string, error) {
	parsedRole, ok := model.ParseRole(role)
	if !ok {
		return "", ErrInvalidRole
	}

	user, err := u.userReader.GetSystemUserByRole(ctx, parsedRole)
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
