package user

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	identityV1 "redhare-admin/api/gen/go/identity/service/v1"

	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/types/known/emptypb"
)

type testProfileService struct {
	getUserCalls      int
	updateReq         *identityV1.UpdateUserRequest
	changePasswordReq *identityV1.ChangePasswordRequest
}

// GetUser implements the GetUser method.
func (s *testProfileService) GetUser(context.Context, *emptypb.Empty) (*identityV1.User, error) {
	s.getUserCalls++
	username := "alice"
	return &identityV1.User{Username: &username}, nil
}

// UpdateUser implements the UpdateUser method.
func (s *testProfileService) UpdateUser(_ context.Context, req *identityV1.UpdateUserRequest) (*emptypb.Empty, error) {
	s.updateReq = req
	return &emptypb.Empty{}, nil
}

// ChangePassword implements the ChangePassword method.
func (s *testProfileService) ChangePassword(_ context.Context, req *identityV1.ChangePasswordRequest) (*emptypb.Empty, error) {
	s.changePasswordReq = req
	return &emptypb.Empty{}, nil
}

// UploadAvatar implements the UploadAvatar method.
func (s *testProfileService) UploadAvatar(context.Context, *identityV1.UploadAvatarRequest) (*identityV1.UploadAvatarResponse, error) {
	return &identityV1.UploadAvatarResponse{}, nil
}

// DeleteAvatar implements the DeleteAvatar method.
func (s *testProfileService) DeleteAvatar(context.Context, *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

// BindContact implements the BindContact method.
func (s *testProfileService) BindContact(context.Context, *identityV1.BindContactRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

// VerifyContact implements the VerifyContact method.
func (s *testProfileService) VerifyContact(context.Context, *identityV1.VerifyContactRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

// ListUserTenants implements the ListUserTenants method.
func (s *testProfileService) ListUserTenants(context.Context) ([]*identityV1.Membership, error) {
	return []*identityV1.Membership{}, nil
}

// TestProfileHTTPHandler_GetMeRoute provides functionality for TestProfileHTTPHandler_GetMeRoute.
func TestProfileHTTPHandler_GetMeRoute(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	svc := &testProfileService{}
	h := NewProfileHTTPHandler(svc)

	r := gin.New()
	api := r.Group("/admin/v1")
	h.RegisterRoutes(api)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/v1/me", nil)
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if svc.getUserCalls != 1 {
		t.Fatalf("get user calls = %d, want %d", svc.getUserCalls, 1)
	}
	if !strings.Contains(rec.Body.String(), `"username":"alice"`) {
		t.Fatalf("response body = %s, want username alice", rec.Body.String())
	}
}

// TestProfileHTTPHandler_UpdateMeRoute provides functionality for TestProfileHTTPHandler_UpdateMeRoute.
func TestProfileHTTPHandler_UpdateMeRoute(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	svc := &testProfileService{}
	h := NewProfileHTTPHandler(svc)

	r := gin.New()
	api := r.Group("/admin/v1")
	h.RegisterRoutes(api)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(
		http.MethodPut,
		"/admin/v1/me",
		strings.NewReader(`{"data":{"nickname":"Alice"}}`),
	)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if svc.updateReq == nil || svc.updateReq.GetData() == nil {
		t.Fatal("update me request was not forwarded")
	}
	if svc.updateReq.GetData().GetNickname() != "Alice" {
		t.Fatalf("nickname = %q, want %q", svc.updateReq.GetData().GetNickname(), "Alice")
	}
}

// TestProfileHTTPHandler_ChangePasswordRoute provides functionality for TestProfileHTTPHandler_ChangePasswordRoute.
func TestProfileHTTPHandler_ChangePasswordRoute(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	svc := &testProfileService{}
	h := NewProfileHTTPHandler(svc)

	r := gin.New()
	api := r.Group("/admin/v1")
	h.RegisterRoutes(api)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(
		http.MethodPost,
		"/admin/v1/me/password",
		strings.NewReader(`{"old_password":"old-secret","new_password":"new-secret"}`),
	)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if svc.changePasswordReq == nil {
		t.Fatal("change password request was not forwarded")
	}
	if svc.changePasswordReq.GetOldPassword() != "old-secret" {
		t.Fatalf("old password = %q, want %q", svc.changePasswordReq.GetOldPassword(), "old-secret")
	}
	if svc.changePasswordReq.GetNewPassword() != "new-secret" {
		t.Fatalf("new password = %q, want %q", svc.changePasswordReq.GetNewPassword(), "new-secret")
	}
}
