package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/types/known/emptypb"
	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
	"redhare-admin/app/admin/service/internal/transport/httpx"
)

// HTTPHandler handles auth HTTP routes.
type HTTPHandler struct {
	service Service
}

// NewHTTPHandler creates a new instance.
func NewHTTPHandler(svc Service) *HTTPHandler {
	if svc == nil {
		return nil
	}
	return &HTTPHandler{service: svc}
}

// RegisterRoutes implements the RegisterRoutes method.
func (h *HTTPHandler) RegisterRoutes(api *gin.RouterGroup, authRequired gin.HandlerFunc) {
	if h == nil || h.service == nil || api == nil {
		return
	}

	api.POST("/login", h.login)
	api.POST("/refresh-token", h.refreshToken)
	api.POST("/logout", authRequired, h.logout)
}

// Login handles the request.
// Route: POST /login
// Auth: Not Required
// Request: *authenticationV1.LoginRequest
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
func (h *HTTPHandler) login(c *gin.Context) {
	req := &authenticationV1.LoginRequest{}
	if err := httpx.BindProtoRequest(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}

	resp, err := h.service.Login(c.Request.Context(), req)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}

	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}

// Refreshtoken handles the request.
// Route: POST /refresh-token
// Auth: Not Required
// Request: *authenticationV1.LoginRequest
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
func (h *HTTPHandler) refreshToken(c *gin.Context) {
	req := &authenticationV1.LoginRequest{}
	if err := httpx.BindProtoRequest(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}

	resp, err := h.service.RefreshToken(c.Request.Context(), req)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}

	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}

// Logout handles the request.
// Route: POST /logout
// Auth: Required
// Request: None
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
// NewHTTPHandler creates a new instance.

// RegisterRoutes implements the RegisterRoutes method.

func (h *HTTPHandler) logout(c *gin.Context) {
	resp, err := h.service.Logout(c.Request.Context(), &emptypb.Empty{})
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}

	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}
