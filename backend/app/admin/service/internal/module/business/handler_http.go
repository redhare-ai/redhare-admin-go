package business

import "github.com/gin-gonic/gin"

// HTTPHandler handles business HTTP routes.
type HTTPHandler struct {
	apiService      APIService
	orgUnitService  OrgUnitService
	positionService PositionService
	tenantService   TenantService
}

// NewHTTPHandler creates a new instance.
func NewHTTPHandler(
	apiSvc APIService,
	orgUnitSvc OrgUnitService,
	positionSvc PositionService,
	tenantSvc TenantService,
) *HTTPHandler {
	return &HTTPHandler{
		apiService:      apiSvc,
		orgUnitService:  orgUnitSvc,
		positionService: positionSvc,
		tenantService:   tenantSvc,
	}
}

// RegisterRoutes implements the RegisterRoutes method.
func (h *HTTPHandler) RegisterRoutes(api *gin.RouterGroup) {
	if h == nil || api == nil {
		return
	}

	h.registerAPIRoutes(api)
	h.registerOrgUnitRoutes(api)
	h.registerPositionRoutes(api)
	h.registerTenantRoutes(api)
}
