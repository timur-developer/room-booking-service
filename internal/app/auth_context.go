package app

import "context"

type AuthSubject struct {
	UserID string
	Role   string
}

type authSubjectContextKey struct{}

func WithAuthSubject(ctx context.Context, subject AuthSubject) context.Context {
	return context.WithValue(ctx, authSubjectContextKey{}, subject)
}

func AuthSubjectFromContext(ctx context.Context) (AuthSubject, bool) {
	subject, ok := ctx.Value(authSubjectContextKey{}).(AuthSubject)
	return subject, ok
}
