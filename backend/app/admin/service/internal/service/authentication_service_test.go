package service

import (
	"context"
	"testing"

	"github.com/tx7do/go-crud/viewer"
)

// TestPrepareUnauthenticatedContext provides functionality for TestPrepareUnauthenticatedContext.
func TestPrepareUnauthenticatedContext(t *testing.T) {
	t.Parallel()

	type contextKey string

	const key contextKey = "request-id"

	svc := &AuthenticationService{}
	parent := context.WithValue(context.Background(), key, "req-123")

	ctx := svc.prepareUnauthenticatedContext(parent)

	if got := ctx.Value(key); got != "req-123" {
		t.Fatalf("context value = %v, want %q", got, "req-123")
	}

	vc, ok := viewer.FromContext(ctx)
	if !ok {
		t.Fatal("viewer context was not attached")
	}
	if vc == nil {
		t.Fatal("viewer context is nil")
	}
	if vc.UserID() != 0 {
		t.Fatalf("viewer user id = %d, want 0", vc.UserID())
	}
}
