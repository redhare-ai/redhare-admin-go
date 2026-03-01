package httptransport

import (
	"testing"

	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
)

// TestParseUint32Param provides functionality for TestParseUint32Param.
func TestParseUint32Param(t *testing.T) {
	t.Parallel()

	got, err := parseUint32Param("123")
	if err != nil {
		t.Fatalf("parseUint32Param() error = %v", err)
	}
	if got != 123 {
		t.Fatalf("parseUint32Param() = %d, want 123", got)
	}

	if _, err = parseUint32Param("abc"); err == nil {
		t.Fatalf("parseUint32Param() should fail for non-numeric input")
	}
}

// TestApplyGetUserQueryBy provides functionality for TestApplyGetUserQueryBy.
func TestApplyGetUserQueryBy(t *testing.T) {
	t.Parallel()

	t.Run("by id", func(t *testing.T) {
		req := &identityV1.GetUserRequest{}
		if err := applyGetUserQueryBy(req, "42", "alice"); err != nil {
			t.Fatalf("applyGetUserQueryBy() error = %v", err)
		}
		if req.GetId() != 42 {
			t.Fatalf("GetId() = %d, want 42", req.GetId())
		}
	})

	t.Run("by username", func(t *testing.T) {
		req := &identityV1.GetUserRequest{}
		if err := applyGetUserQueryBy(req, "", "alice"); err != nil {
			t.Fatalf("applyGetUserQueryBy() error = %v", err)
		}
		if req.GetUsername() != "alice" {
			t.Fatalf("GetUsername() = %q, want %q", req.GetUsername(), "alice")
		}
	})
}

// TestApplyDeleteUserDeleteBy provides functionality for TestApplyDeleteUserDeleteBy.
func TestApplyDeleteUserDeleteBy(t *testing.T) {
	t.Parallel()

	t.Run("by id", func(t *testing.T) {
		req := &identityV1.DeleteUserRequest{}
		if err := applyDeleteUserDeleteBy(req, "7", "bob"); err != nil {
			t.Fatalf("applyDeleteUserDeleteBy() error = %v", err)
		}
		if req.GetId() != 7 {
			t.Fatalf("GetId() = %d, want 7", req.GetId())
		}
	})

	t.Run("by username", func(t *testing.T) {
		req := &identityV1.DeleteUserRequest{}
		if err := applyDeleteUserDeleteBy(req, "", "bob"); err != nil {
			t.Fatalf("applyDeleteUserDeleteBy() error = %v", err)
		}
		if req.GetUsername() != "bob" {
			t.Fatalf("GetUsername() = %q, want %q", req.GetUsername(), "bob")
		}
	})
}

// TestApplyUserExistsQueryBy provides functionality for TestApplyUserExistsQueryBy.
func TestApplyUserExistsQueryBy(t *testing.T) {
	t.Parallel()

	t.Run("by id", func(t *testing.T) {
		req := &identityV1.UserExistsRequest{}
		if err := applyUserExistsQueryBy(req, "5", "charlie"); err != nil {
			t.Fatalf("applyUserExistsQueryBy() error = %v", err)
		}
		if req.GetId() != 5 {
			t.Fatalf("GetId() = %d, want 5", req.GetId())
		}
	})

	t.Run("by username", func(t *testing.T) {
		req := &identityV1.UserExistsRequest{}
		if err := applyUserExistsQueryBy(req, "", "charlie"); err != nil {
			t.Fatalf("applyUserExistsQueryBy() error = %v", err)
		}
		if req.GetUsername() != "charlie" {
			t.Fatalf("GetUsername() = %q, want %q", req.GetUsername(), "charlie")
		}
	})

	t.Run("invalid id", func(t *testing.T) {
		req := &identityV1.UserExistsRequest{}
		if err := applyUserExistsQueryBy(req, "abc", "charlie"); err == nil {
			t.Fatalf("applyUserExistsQueryBy() should fail for invalid id")
		}
	})
}
