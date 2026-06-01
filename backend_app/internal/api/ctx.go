package api

import "context"

type ctxKey int

const (
	userIDKey ctxKey = iota
	treeIDKey
)

func withUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

func userIDFrom(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(userIDKey).(string)
	return v, ok && v != ""
}

func withTreeID(ctx context.Context, treeID string) context.Context {
	return context.WithValue(ctx, treeIDKey, treeID)
}
