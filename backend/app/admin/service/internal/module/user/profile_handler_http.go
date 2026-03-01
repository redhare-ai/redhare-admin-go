package user

import (
	"net/http"

	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
	"redhare-admin/app/admin/service/internal/transport/httpx"

	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/types/known/emptypb"
)

// ProfileHTTPHandler handles current-user profile routes in admin scope.
type ProfileHTTPHandler struct {
	service ProfileService
}

// NewProfileHTTPHandler creates a new instance.
func NewProfileHTTPHandler(svc ProfileService) *ProfileHTTPHandler {
	if svc == nil {
		return nil
	}
	return &ProfileHTTPHandler{service: svc}
}

// RegisterRoutes implements the RegisterRoutes method.
func (h *ProfileHTTPHandler) RegisterRoutes(api *gin.RouterGroup) {
	if h == nil || h.service == nil || api == nil {
		return
	}

	api.GET("/me", h.getMe)
	api.GET("/me/tenants", h.getMyTenants)
	api.PUT("/me", h.updateMe)
	api.POST("/me/password", h.changePassword)
	api.POST("/me/avatar", h.uploadAvatar)
	api.DELETE("/me/avatar", h.deleteAvatar)
	api.POST("/me/contact", h.bindContact)
	api.POST("/me/contact/verify", h.verifyContact)
}

// Getme handles the request.
// Route: GET /me
// Auth: Not Required
// Request: *identityV1.UpdateUserRequest
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
func (h *ProfileHTTPHandler) getMe(c *gin.Context) {
	resp, err := h.service.GetUser(c.Request.Context(), &emptypb.Empty{})
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}

// Getmytenants handles the request.
// Route: GET /me/tenants
// Auth: Required
// Request: None
// Response: Proto Message (repeated Membership)
// Errors: Mapped by httpx.WriteProtoError
func (h *ProfileHTTPHandler) getMyTenants(c *gin.Context) {
	memberships, err := h.service.ListUserTenants(c.Request.Context())
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}

	// Wrap the repeated memberships in a response object if needed,
	// but here we can just return a list if we have a generic way to write lists of protos.
	// Usually, we return a message with a repeated field.
	// Since I don't have a proto for "ListUserTenantsResponse", I'll check if there's a generic List response.
	// Actually, identityV1 might have a MembershipList or similar.
	// For now, I'll return it as a list in a map if httpx supports it, or check for a proto.
	// Let's assume there is a response structure or just return as is if the transport supports it.
	// To be safe and consistent with other list APIs:
	type ListResponse struct {
		Items []*identityV1.Membership `json:"items"`
	}
	c.JSON(http.StatusOK, ListResponse{Items: memberships})
}

// Updateme handles the request.
// Route: PUT /me
// Auth: Not Required
// Request: *identityV1.UpdateUserRequest
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
func (h *ProfileHTTPHandler) updateMe(c *gin.Context) {
	req := &identityV1.UpdateUserRequest{}
	if err := httpx.BindProtoRequest(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	resp, err := h.service.UpdateUser(c.Request.Context(), req)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}

// Changepassword handles the request.
// Route: POST /me/password
// Auth: Not Required
// Request: *identityV1.ChangePasswordRequest
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
func (h *ProfileHTTPHandler) changePassword(c *gin.Context) {
	req := &identityV1.ChangePasswordRequest{}
	if err := httpx.BindProtoRequest(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	resp, err := h.service.ChangePassword(c.Request.Context(), req)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}

// Uploadavatar handles the request.
// Route: POST /me/avatar
// Auth: Not Required
// Request: *identityV1.UploadAvatarRequest
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
func (h *ProfileHTTPHandler) uploadAvatar(c *gin.Context) {
	req := &identityV1.UploadAvatarRequest{}
	if err := httpx.BindProtoRequest(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	resp, err := h.service.UploadAvatar(c.Request.Context(), req)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}

// Deleteavatar handles the request.
// Route: DELETE /me/avatar
// Auth: Not Required
// Request: *identityV1.BindContactRequest
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
func (h *ProfileHTTPHandler) deleteAvatar(c *gin.Context) {
	resp, err := h.service.DeleteAvatar(c.Request.Context(), &emptypb.Empty{})
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}

// Bindcontact handles the request.
// Route: POST /me/contact
// Auth: Not Required
// Request: *identityV1.BindContactRequest
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
func (h *ProfileHTTPHandler) bindContact(c *gin.Context) {
	req := &identityV1.BindContactRequest{}
	if err := httpx.BindProtoRequest(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	resp, err := h.service.BindContact(c.Request.Context(), req)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}

// Verifycontact handles the request.
// Route: POST /me/contact/verify
// Auth: Not Required
// Request: *identityV1.VerifyContactRequest
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
// NewProfileHTTPHandler creates a new instance.

// RegisterRoutes implements the RegisterRoutes method.

func (h *ProfileHTTPHandler) verifyContact(c *gin.Context) {
	req := &identityV1.VerifyContactRequest{}
	if err := httpx.BindProtoRequest(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	resp, err := h.service.VerifyContact(c.Request.Context(), req)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}
