package utils

import "context"

type contextKey string

const uuidContextKey contextKey = "uuid"

func WithUUID(ctx context.Context, uuid string) context.Context {
	return context.WithValue(ctx, uuidContextKey, uuid)
}

func UUIDFromContext(ctx context.Context) string {
	if v := ctx.Value(uuidContextKey); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
