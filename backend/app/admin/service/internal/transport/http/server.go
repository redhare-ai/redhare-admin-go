package httptransport

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	kerrors "redhare-admin/pkg/apperrors"
	log "redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"

	"github.com/gin-gonic/gin"

	moduleAuth "redhare-admin/app/admin/service/internal/module/auth"
	moduleBusiness "redhare-admin/app/admin/service/internal/module/business"
	moduleRbac "redhare-admin/app/admin/service/internal/module/rbac"
	moduleUser "redhare-admin/app/admin/service/internal/module/user"
	"redhare-admin/app/admin/service/internal/transport/httpx"
	appAuth "redhare-admin/pkg/middleware/auth"
)

// HTTPServer wraps the HTTP transport server for admin routes.
type HTTPServer struct {
	addr     string
	server   *http.Server
	logger   *log.Helper
	endpoint *url.URL
}

// NewHTTPServer creates the admin HTTP transport server.
func NewHTTPServer(
	ctx *bootstrap.Context,
	accessTokenChecker appAuth.AccessTokenChecker,
	deps *ServerDeps,
) *HTTPServer {
	if ctx == nil {
		return nil
	}
	if deps == nil {
		deps = &ServerDeps{Audit: &AuditDeps{}, Routes: &RouteDeps{}}
	}

	cfg := ctx.GetConfig()
	if cfg == nil || cfg.Server == nil || cfg.Server.Rest == nil {
		return nil
	}

	addr := strings.TrimSpace(cfg.Server.Rest.GetAddr())
	if addr == "" {
		addr = ":7788"
	}
	l := ctx.NewLoggerHelper("transport/http/admin-service")

	r := deps.Routes // shorthand for route deps

	// HTTP transport entrypoint for admin service routes.
	engine := gin.New()
	engine.Use(newRequestIDMiddleware())
	engine.Use(newCORSMiddleware(cfg.Server.Rest.GetCors()))
	engine.Use(newBodyLimitMiddleware(defaultMaxBodySize))
	engine.Use(newRecoveryMiddleware(l))
	engine.Use(newAuditLogMiddleware(deps.Audit, l))
	engine.Use(newUnhandledErrorMiddleware(l))
	restMiddleware := cfg.Server.Rest.GetMiddleware()
	if restMiddleware == nil || restMiddleware.GetEnableLogging() {
		engine.Use(gin.Logger())
	}
	registerHealthRoutes(engine)
	registerNativeDocsRoutes(engine, cfg.Server.Rest.GetEnableSwagger())

	authRequired := newAccessTokenMiddleware(accessTokenChecker)
	tenantContextRequired := newTenantContextMiddleware(deps.EntClient.Client())

	authAPI := engine.Group("/admin/v1")
	authAPI.Use(newRateLimitMiddleware(10, 20)) // 10 req/s, burst 20 — protects login from brute-force
	moduleAuth.NewHTTPHandler(r.AuthenticationService).RegisterRoutes(authAPI, authRequired)

	userAPI := engine.Group("/admin/v1")
	userAPI.Use(authRequired, tenantContextRequired)
	moduleUser.NewAdminHTTPHandler(r.UserService).RegisterRoutes(userAPI)
	moduleUser.NewProfileHTTPHandler(r.UserProfileService).RegisterRoutes(userAPI)
	registerNativePortalRoutes(engine, r.PortalService, authRequired, tenantContextRequired)
	rbacAPI := engine.Group("/admin/v1")
	rbacAPI.Use(authRequired, tenantContextRequired)
	moduleRbac.NewHTTPHandler(
		r.RoleService,
		r.MenuService,
		r.PermissionService,
		r.PermissionGroupService,
	).RegisterRoutes(rbacAPI)
	businessAPI := engine.Group("/admin/v1")
	businessAPI.Use(authRequired, tenantContextRequired)
	moduleBusiness.NewHTTPHandler(
		r.ApiService,
		r.OrgUnitService,
		r.PositionService,
		r.TenantService,
	).RegisterRoutes(businessAPI)
	if r.ApiService != nil {
		r.ApiService.RegisterRouteWalker(newRouteWalker(engine))
	}
	registerNativeOpsRoutes(
		engine,
		r.DictTypeService,
		r.DictEntryService,
		r.LanguageService,
		r.TaskService,
		r.FileService,
		authRequired,
		tenantContextRequired,
	)
	registerNativeTransferRoutes(
		engine,
		r.FileTransferService,
		authRequired,
		tenantContextRequired,
	)
	registerNativeExtendedRoutes(
		engine,
		r.LoginPolicyService,
		r.PermissionAuditLogService,
		r.PolicyEvaluationLogService,
		r.LoginAuditLogService,
		r.ApiAuditLogService,
		r.OperationAuditLogService,
		r.DataAccessAuditLogService,
		r.UEditorService,
		r.InternalMessageService,
		r.InternalMessageCategoryService,
		r.InternalMessageRecipientService,
		authRequired,
		tenantContextRequired,
	)

	engine.NoRoute(func(c *gin.Context) {
		httpx.WriteProtoError(c, kerrors.NotFound("NOT_FOUND", "not found"))
		c.Abort()
	})
	engine.NoMethod(func(c *gin.Context) {
		httpx.WriteProtoError(c, kerrors.New(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed"))
		c.Abort()
	})

	return &HTTPServer{
		addr:   addr,
		logger: l,
		server: &http.Server{
			Addr:    addr,
			Handler: engine,
		},
		endpoint: newHTTPEndpoint(addr),
	}
}

// Start implements the Start method.
func (s *HTTPServer) Start(context.Context) error {
	if s == nil || s.server == nil {
		return nil
	}

	s.logger.Infof("[HTTP] server listening on: %s", s.addr)

	err := s.server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// Stop implements the Stop method.
func (s *HTTPServer) Stop(ctx context.Context) error {
	if s == nil || s.server == nil {
		return nil
	}

	s.logger.Info("[HTTP] server stopping")
	return s.server.Shutdown(ctx)
}

// Endpoint implements the Endpoint method.
func (s *HTTPServer) Endpoint() (*url.URL, error) {
	if s == nil {
		return nil, nil
	}
	return s.endpoint, nil
}

func newHTTPEndpoint(addr string) *url.URL {
	host := strings.TrimSpace(addr)
	if host == "" {
		return nil
	}
	if strings.HasPrefix(host, ":") {
		host = "127.0.0.1" + host
	}
	return &url.URL{
		Scheme: "http",
		Host:   host,
	}
}
