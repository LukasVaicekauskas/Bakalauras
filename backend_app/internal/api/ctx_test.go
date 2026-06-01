package api

import (
	"context"
	"testing"
)

func TestUserIDContext(t *testing.T) {
	ctx := context.Background()
	if _, ok := userIDFrom(ctx); ok {
		t.Fatal("empty ctx")
	}
	ctx = withUserID(ctx, "u1")
	id, ok := userIDFrom(ctx)
	if !ok || id != "u1" {
		t.Fatal(id, ok)
	}
	ctx = withUserID(ctx, "")
	if _, ok := userIDFrom(ctx); ok {
		t.Fatal("empty string should be invalid")
	}
}

func TestWithTreeID(t *testing.T) {
	ctx := withTreeID(context.Background(), "t1")
	if v := ctx.Value(treeIDKey); v != "t1" {
		t.Fatal(v)
	}
}
