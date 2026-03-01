package user

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"google.golang.org/protobuf/types/known/emptypb"
	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
)

type testAdminService struct {
	createReq *identityV1.CreateUserRequest
}

// List implements the List method.
func (s *testAdminService) List(context.Context, *paginationV1.PagingRequest) (*identityV1.ListUserResponse, error) {
	return &identityV1.ListUserResponse{}, nil
} // Get implements the Get method.
// Get implements the Get method.
func (s *testAdminService) Get(context.Context, *identityV1.GetUserRequest) (*identityV1.User, error) {
	return &identityV1.User{}, nil
} // Create implements the Create method.
// Create implements the Create method.
func (s *testAdminService) Create(_ context.Context, req *identityV1.CreateUserRequest) (*emptypb.Empty, error) {
	s.createReq = req
	return &emptypb.Empty{}, nil
} // Update implements the Update method.
// Update implements the Update method.
func (s *testAdminService) Update(context.Context, *identityV1.UpdateUserRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
} // Delete implements the Delete method.
// Delete implements the Delete method.
func (s *testAdminService) Delete(context.Context, *identityV1.DeleteUserRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
} // EditUserPassword implements the EditUserPassword method.
// EditUserPassword implements the EditUserPassword method.
func (s *testAdminService) EditUserPassword(context.Context, *identityV1.EditUserPasswordRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
} // UserExists implements the UserExists method.
// UserExists implements the UserExists method.
func (s *testAdminService) UserExists(context.Context, *identityV1.UserExistsRequest) (*identityV1.UserExistsResponse, error) {
	return &identityV1.UserExistsResponse{Exist: false}, nil
}

// TestAdminHTTPHandler_CreateUserRoute provides functionality for TestAdminHTTPHandler_CreateUserRoute.
// Get implements the Get method.

// Create implements the Create method.

// Update implements the Update method.

// Delete implements the Delete method.

// EditUserPassword implements the EditUserPassword method.

// UserExists implements the UserExists method.

func TestAdminHTTPHandler_CreateUserRoute(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	svc := &testAdminService{}
	h := NewAdminHTTPHandler(svc)

	r := gin.New()
	api := r.Group("/admin/v1")
	h.RegisterRoutes(api)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(
		http.MethodPost,
		"/admin/v1/users",
		strings.NewReader(`{"data":{"username":"alice"},"password":"p@ss"}`),
	)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if svc.createReq == nil || svc.createReq.GetData() == nil {
		t.Fatal("Create user request was not forwarded")
	}
	if svc.createReq.GetData().GetUsername() != "alice" {
		t.Fatalf("username = %q, want %q", svc.createReq.GetData().GetUsername(), "alice")
	}
	if svc.createReq.GetPassword() != "p@ss" {
		t.Fatalf("password = %q, want %q", svc.createReq.GetPassword(), "p@ss")
	}
}
