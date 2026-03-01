package user

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
	"redhare-admin/app/admin/service/internal/transport/httpx"
)

// AdminHTTPHandler handles user management routes in admin scope.
type AdminHTTPHandler struct {
	service AdminService
}

// NewAdminHTTPHandler creates a new instance.
func NewAdminHTTPHandler(svc AdminService) *AdminHTTPHandler {
	if svc == nil {
		return nil
	}
	return &AdminHTTPHandler{service: svc}
}

// RegisterRoutes implements the RegisterRoutes method.
func (h *AdminHTTPHandler) RegisterRoutes(api *gin.RouterGroup) {
	if h == nil || h.service == nil || api == nil {
		return
	}

	api.GET("/users", h.listUsers)
	api.GET("/users/username/:username", h.getUserByUsername)
	api.GET("/users/:id", h.getUserByID)
	api.POST("/users", h.createUser)
	api.PUT("/users/:id", h.updateUser)
	api.DELETE("/users/username/:username", h.deleteUserByUsername)
	api.DELETE("/users/:id", h.deleteUserByID)
	api.POST("/users/:user_id/password", h.editUserPassword)
	api.GET("/users:exists", h.userExists)
}

// Listusers handles the request.
// Route: GET /users
// Auth: Not Required
// Request: *paginationV1.PagingRequest
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
func (h *AdminHTTPHandler) listUsers(c *gin.Context) {
	req := &paginationV1.PagingRequest{}
	if err := httpx.BindProtoRequest(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	resp, err := h.service.List(c.Request.Context(), req)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}

// Getuserbyusername handles the request.
// Route: GET /users/username/:username
// Auth: Not Required
// Request: *identityV1.GetUserRequest
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
func (h *AdminHTTPHandler) getUserByUsername(c *gin.Context) {
	req := &identityV1.GetUserRequest{}
	if err := httpx.BindProtoRequest(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	if err := httpx.BindProtoVars(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	if err := applyGetUserQueryBy(req, "", c.Param("username")); err != nil {
		httpx.WriteProtoError(c, identityV1.ErrorBadRequest("invalid username"))
		return
	}
	resp, err := h.service.Get(c.Request.Context(), req)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}

// Getuserbyid handles the request.
// Route: GET /users/:id
// Auth: Not Required
// Request: *identityV1.GetUserRequest
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
func (h *AdminHTTPHandler) getUserByID(c *gin.Context) {
	req := &identityV1.GetUserRequest{}
	if err := httpx.BindProtoRequest(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	if err := httpx.BindProtoVars(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	if err := applyGetUserQueryBy(req, c.Param("id"), ""); err != nil {
		httpx.WriteProtoError(c, identityV1.ErrorBadRequest("invalid id"))
		return
	}
	resp, err := h.service.Get(c.Request.Context(), req)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}

// Createuser handles the request.
// Route: POST /users
// Auth: Not Required
// Request: *identityV1.CreateUserRequest
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
func (h *AdminHTTPHandler) createUser(c *gin.Context) {
	req := &identityV1.CreateUserRequest{}
	if err := httpx.BindProtoRequest(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	resp, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}

// Updateuser handles the request.
// Route: PUT /users/:id
// Auth: Not Required
// Request: *identityV1.UpdateUserRequest
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
func (h *AdminHTTPHandler) updateUser(c *gin.Context) {
	req := &identityV1.UpdateUserRequest{}
	if err := httpx.BindProtoRequest(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	if err := httpx.BindProtoVars(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	resp, err := h.service.Update(c.Request.Context(), req)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}

// Deleteuserbyusername handles the request.
// Route: DELETE /users/username/:username
// Auth: Not Required
// Request: *identityV1.DeleteUserRequest
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
func (h *AdminHTTPHandler) deleteUserByUsername(c *gin.Context) {
	req := &identityV1.DeleteUserRequest{}
	if err := httpx.BindProtoRequest(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	if err := httpx.BindProtoVars(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	if err := applyDeleteUserDeleteBy(req, "", c.Param("username")); err != nil {
		httpx.WriteProtoError(c, identityV1.ErrorBadRequest("invalid username"))
		return
	}
	resp, err := h.service.Delete(c.Request.Context(), req)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}

// Deleteuserbyid handles the request.
// Route: DELETE /users/:id
// Auth: Not Required
// Request: *identityV1.DeleteUserRequest
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
func (h *AdminHTTPHandler) deleteUserByID(c *gin.Context) {
	req := &identityV1.DeleteUserRequest{}
	if err := httpx.BindProtoRequest(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	if err := httpx.BindProtoVars(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	if err := applyDeleteUserDeleteBy(req, c.Param("id"), ""); err != nil {
		httpx.WriteProtoError(c, identityV1.ErrorBadRequest("invalid id"))
		return
	}
	resp, err := h.service.Delete(c.Request.Context(), req)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}

// Edituserpassword handles the request.
// Route: POST /users/:user_id/password
// Auth: Not Required
// Request: *identityV1.EditUserPasswordRequest
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
func (h *AdminHTTPHandler) editUserPassword(c *gin.Context) {
	req := &identityV1.EditUserPasswordRequest{}
	if err := httpx.BindProtoRequest(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	if err := httpx.BindProtoVars(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	resp, err := h.service.EditUserPassword(c.Request.Context(), req)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}

// Userexists handles the request.
// Route: GET /users:exists
// Auth: Not Required
// Request: *identityV1.UserExistsRequest
// Response: Proto Message (dynamic)
// Errors: Mapped by httpx.WriteProtoError
// NewAdminHTTPHandler creates a new instance.

// RegisterRoutes implements the RegisterRoutes method.

func (h *AdminHTTPHandler) userExists(c *gin.Context) {
	req := &identityV1.UserExistsRequest{}
	if err := httpx.BindProtoRequest(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	if req.QueryBy == nil {
		if err := applyUserExistsQueryBy(req, c.Query("id"), c.Query("username")); err != nil {
			httpx.WriteProtoError(c, identityV1.ErrorBadRequest("invalid id"))
			return
		}
	}
	resp, err := h.service.UserExists(c.Request.Context(), req)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}

func parseUint32Param(v string) (uint32, error) {
	n, err := strconv.ParseUint(strings.TrimSpace(v), 10, 32)
	if err != nil {
		return 0, err
	}
	return uint32(n), nil
}

func applyGetUserQueryBy(req *identityV1.GetUserRequest, rawID, rawUsername string) error {
	if req == nil {
		return nil
	}
	if rawID = strings.TrimSpace(rawID); rawID != "" {
		id, err := parseUint32Param(rawID)
		if err != nil {
			return err
		}
		req.QueryBy = &identityV1.GetUserRequest_Id{Id: id}
		return nil
	}
	if rawUsername = strings.TrimSpace(rawUsername); rawUsername != "" {
		req.QueryBy = &identityV1.GetUserRequest_Username{Username: rawUsername}
	}
	return nil
}

func applyDeleteUserDeleteBy(req *identityV1.DeleteUserRequest, rawID, rawUsername string) error {
	if req == nil {
		return nil
	}
	if rawID = strings.TrimSpace(rawID); rawID != "" {
		id, err := parseUint32Param(rawID)
		if err != nil {
			return err
		}
		req.DeleteBy = &identityV1.DeleteUserRequest_Id{Id: id}
		return nil
	}
	if rawUsername = strings.TrimSpace(rawUsername); rawUsername != "" {
		req.DeleteBy = &identityV1.DeleteUserRequest_Username{Username: rawUsername}
	}
	return nil
}

func applyUserExistsQueryBy(req *identityV1.UserExistsRequest, rawID, rawUsername string) error {
	if req == nil {
		return nil
	}
	if rawID = strings.TrimSpace(rawID); rawID != "" {
		id, err := parseUint32Param(rawID)
		if err != nil {
			return err
		}
		req.QueryBy = &identityV1.UserExistsRequest_Id{Id: id}
		return nil
	}
	if rawUsername = strings.TrimSpace(rawUsername); rawUsername != "" {
		req.QueryBy = &identityV1.UserExistsRequest_Username{Username: rawUsername}
	}
	return nil
}
