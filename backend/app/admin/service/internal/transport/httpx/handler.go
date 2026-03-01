package httpx

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/proto"
)

// HandlerOption configures the generic proto handler.
type HandlerOption func(*handlerCfg)

type handlerCfg struct {
	bindVars   bool
	statusCode int
}

// WithPathVars enables automatic binding of Gin path parameters (e.g. :id)
// into the proto request message via BindProtoVars.
func WithPathVars() HandlerOption {
	return func(c *handlerCfg) { c.bindVars = true }
}

// WithStatusCode overrides the default HTTP 200 OK status code for the response.
func WithStatusCode(code int) HandlerOption {
	return func(c *handlerCfg) { c.statusCode = code }
}

// ProtoHandler returns a gin.HandlerFunc that:
//  1. Creates a new request message via newReq()
//  2. Binds query/body params via BindProtoRequest
//  3. Optionally binds path params via BindProtoVars (when WithPathVars is set)
//  4. Calls the service function
//  5. Writes the proto response or error
//
// This eliminates the repetitive bind→call→respond boilerplate across all CRUD routes.
//
// Usage:
//
//	api.GET("/roles", httpx.ProtoHandler(
//	    func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
//	    svc.List,
//	))
//
//	api.GET("/roles/:id", httpx.ProtoHandler(
//	    func() *permissionV1.GetRoleRequest { return &permissionV1.GetRoleRequest{} },
//	    svc.Get,
//	    httpx.WithPathVars(),
//	))
func ProtoHandler[Req proto.Message, Resp proto.Message](
	newReq func() Req,
	call func(ctx context.Context, req Req) (Resp, error),
	opts ...HandlerOption,
) gin.HandlerFunc {
	cfg := &handlerCfg{statusCode: http.StatusOK}
	for _, o := range opts {
		o(cfg)
	}
	return func(c *gin.Context) {
		req := newReq()
		if err := BindProtoRequest(c, req); err != nil {
			WriteProtoError(c, err)
			return
		}
		if cfg.bindVars {
			if err := BindProtoVars(c, req); err != nil {
				WriteProtoError(c, err)
				return
			}
		}
		resp, err := call(c.Request.Context(), req)
		if err != nil {
			WriteProtoError(c, err)
			return
		}
		WriteProtoResponse(c, cfg.statusCode, resp)
	}
}
