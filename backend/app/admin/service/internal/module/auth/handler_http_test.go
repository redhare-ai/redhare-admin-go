package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/types/known/emptypb"
	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
)

type testAuthService struct {
	loginReq    *authenticationV1.LoginRequest
	refreshReq  *authenticationV1.LoginRequest
	logoutCalls int
}

// Login implements the Login method.
func (s *testAuthService) Login(_ context.Context, req *authenticationV1.LoginRequest) (*authenticationV1.LoginResponse, error) {
	s.loginReq = req
	return &authenticationV1.LoginResponse{}, nil
}

// RefreshToken implements the RefreshToken method.
func (s *testAuthService) RefreshToken(_ context.Context, req *authenticationV1.LoginRequest) (*authenticationV1.LoginResponse, error) {
	s.refreshReq = req
	return &authenticationV1.LoginResponse{}, nil
}

// Logout implements the Logout method.
func (s *testAuthService) Logout(_ context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	s.logoutCalls++
	return &emptypb.Empty{}, nil
}

// TestHTTPHandler_LoginRoute provides functionality for TestHTTPHandler_LoginRoute.
func TestHTTPHandler_LoginRoute(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	svc := &testAuthService{}
	h := NewHTTPHandler(svc)

	r := gin.New()
	authTriggered := false
	authRequired := func(c *gin.Context) {
		authTriggered = true
		c.Next()
	}

	api := r.Group("/admin/v1")
	h.RegisterRoutes(api, authRequired)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/admin/v1/login", strings.NewReader(`{"username":"admin"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if svc.loginReq == nil {
		t.Fatal("login request was not forwarded to service")
	}
	if svc.loginReq.GetUsername() != "admin" {
		t.Fatalf("username = %q, want %q", svc.loginReq.GetUsername(), "admin")
	}
	if authTriggered {
		t.Fatal("auth middleware should not run for /login")
	}
}

// TestHTTPHandler_RefreshTokenRoute provides functionality for TestHTTPHandler_RefreshTokenRoute.
func TestHTTPHandler_RefreshTokenRoute(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	svc := &testAuthService{}
	h := NewHTTPHandler(svc)

	r := gin.New()
	authTriggered := false
	authRequired := func(c *gin.Context) {
		authTriggered = true
		c.Next()
	}

	api := r.Group("/admin/v1")
	h.RegisterRoutes(api, authRequired)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(
		http.MethodPost,
		"/admin/v1/refresh-token",
		strings.NewReader(`{"refresh_token":"refresh-demo"}`),
	)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if svc.refreshReq == nil {
		t.Fatal("refresh-token request was not forwarded to service")
	}
	if svc.refreshReq.GetRefreshToken() != "refresh-demo" {
		t.Fatalf("refresh token = %q, want %q", svc.refreshReq.GetRefreshToken(), "refresh-demo")
	}
	if authTriggered {
		t.Fatal("auth middleware should not run for /refresh-token")
	}
}

// TestHTTPHandler_LogoutRouteRequiresAuth provides functionality for TestHTTPHandler_LogoutRouteRequiresAuth.
func TestHTTPHandler_LogoutRouteRequiresAuth(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	svc := &testAuthService{}
	h := NewHTTPHandler(svc)

	r := gin.New()
	authTriggered := false
	authRequired := func(c *gin.Context) {
		authTriggered = true
		c.AbortWithStatus(http.StatusUnauthorized)
	}

	api := r.Group("/admin/v1")
	h.RegisterRoutes(api, authRequired)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/admin/v1/logout", nil)
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if !authTriggered {
		t.Fatal("auth middleware should run for /logout")
	}
	if svc.logoutCalls != 0 {
		t.Fatalf("logout calls = %d, want %d", svc.logoutCalls, 0)
	}
}

// TestHTTPHandler_LogoutRoute provides functionality for TestHTTPHandler_LogoutRoute.
func TestHTTPHandler_LogoutRoute(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	svc := &testAuthService{}
	h := NewHTTPHandler(svc)

	r := gin.New()
	authTriggered := false
	authRequired := func(c *gin.Context) {
		authTriggered = true
		c.Next()
	}

	api := r.Group("/admin/v1")
	h.RegisterRoutes(api, authRequired)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/admin/v1/logout", nil)
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !authTriggered {
		t.Fatal("auth middleware should run for /logout")
	}
	if svc.logoutCalls != 1 {
		t.Fatalf("logout calls = %d, want %d", svc.logoutCalls, 1)
	}
}
