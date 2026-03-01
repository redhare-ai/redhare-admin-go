package service

import (
	"context"
	"strings"
	"sync"

	log "redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"

	"redhare-admin/app/admin/service/internal/data"

	adminV1 "redhare-admin/api/gen/go/admin/service/v1"
	auditV1 "redhare-admin/api/gen/go/audit/service/v1"
	resourceV1 "redhare-admin/api/gen/go/resource/service/v1"
)

// ApiAuditLogService defines the data structure.
type ApiAuditLogService struct {
	log *log.Helper

	apiAuditLogRepo data.ApiAuditLogRepository
	apiRepo         data.ApiRepository

	apis     []*resourceV1.Api
	apiMutex sync.RWMutex
}

// NewApiAuditLogService creates a new instance.
func NewApiAuditLogService(
	ctx *bootstrap.Context,
	apiAuditLogRepo data.ApiAuditLogRepository,
	apiRepo data.ApiRepository,
) *ApiAuditLogService {
	return &ApiAuditLogService{
		log:             ctx.NewLoggerHelper("api-audit-log/service/admin-service"),
		apiAuditLogRepo: apiAuditLogRepo,
		apiRepo:         apiRepo,
	}
}

func (s *ApiAuditLogService) queryApis(ctx context.Context, path, method string) (*resourceV1.Api, error) {
	if len(s.apis) == 0 {
		s.apiMutex.Lock()
		apis, err := s.apiRepo.List(ctx, &paginationV1.PagingRequest{
			NoPaging: trans.Ptr(true),
		})
		if err != nil {
			s.apiMutex.Unlock()
			return nil, err
		}
		s.apis = apis.Items
		s.apiMutex.Unlock()
	}

	if len(s.apis) == 0 {
		return nil, adminV1.ErrorNotFound("no apis found")
	}

	for _, api := range s.apis {
		if api.GetPath() == path && api.GetMethod() == method {
			return api, nil
		}
	}

	return nil, nil
}

// List implements the List method.
func (s *ApiAuditLogService) List(ctx context.Context, req *paginationV1.PagingRequest) (*auditV1.ListApiAuditLogResponse, error) {
	resp, err := s.apiAuditLogRepo.List(ctx, req)
	if err != nil {
		return nil, err
	}

	for i := 0; i < len(resp.Items); i++ {
		l := resp.Items[i]
		if l == nil {
			continue
		}
		normalizeApiAuditLog(l)
		a, _ := s.queryApis(ctx, l.GetPath(), l.GetHttpMethod())
		if a != nil {
			l.ApiDescription = a.Description
			l.ApiModule = a.ModuleDescription
		}
	}

	return resp, nil
}

// Get implements the Get method.
func (s *ApiAuditLogService) Get(ctx context.Context, req *auditV1.GetApiAuditLogRequest) (*auditV1.ApiAuditLog, error) {
	resp, err := s.apiAuditLogRepo.Get(ctx, req)
	if err != nil {
		return nil, err
	}

	a, _ := s.queryApis(ctx, resp.GetPath(), resp.GetHttpMethod())
	if a != nil {
		resp.ApiDescription = a.Description
		resp.ApiModule = a.ModuleDescription
	}
	normalizeApiAuditLog(resp)

	return resp, nil
}

// Create implements the Create method.
func (s *ApiAuditLogService) Create(ctx context.Context, req *auditV1.CreateApiAuditLogRequest) (*emptypb.Empty, error) {
	if req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	if err := s.apiAuditLogRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func normalizeApiAuditLog(logItem *auditV1.ApiAuditLog) {
	if logItem == nil {
		return
	}

	if strings.TrimSpace(logItem.GetUsername()) == "" {
		logItem.Username = trans.Ptr("anonymous")
	}
	if strings.TrimSpace(logItem.GetHttpMethod()) == "" {
		logItem.HttpMethod = trans.Ptr("UNKNOWN")
	}
	if strings.TrimSpace(logItem.GetPath()) == "" {
		logItem.Path = trans.Ptr("UNKNOWN")
	}
	if strings.TrimSpace(logItem.GetIpAddress()) == "" {
		logItem.IpAddress = trans.Ptr("0.0.0.0")
	}
	if logItem.LatencyMs == nil {
		logItem.LatencyMs = trans.Ptr(uint32(0))
	}
	if logItem.StatusCode == nil {
		logItem.StatusCode = trans.Ptr(uint32(0))
	}
	if logItem.Success == nil {
		statusCode := logItem.GetStatusCode()
		logItem.Success = trans.Ptr(statusCode > 0 && statusCode < 400)
	}

	if logItem.DeviceInfo == nil {
		logItem.DeviceInfo = &auditV1.DeviceInfo{}
	}
	if strings.TrimSpace(logItem.DeviceInfo.GetPlatform()) == "" {
		logItem.DeviceInfo.Platform = trans.Ptr("Unknown")
	}
	if strings.TrimSpace(logItem.DeviceInfo.GetOsName()) == "" {
		logItem.DeviceInfo.OsName = trans.Ptr("Unknown")
	}
	if strings.TrimSpace(logItem.DeviceInfo.GetBrowserName()) == "" {
		logItem.DeviceInfo.BrowserName = trans.Ptr("Unknown")
	}

	if logItem.GeoLocation == nil {
		logItem.GeoLocation = &auditV1.GeoLocation{}
	}
	if strings.TrimSpace(logItem.GeoLocation.GetProvince()) == "" {
		logItem.GeoLocation.Province = trans.Ptr("UNKNOWN")
	}
	if strings.TrimSpace(logItem.GeoLocation.GetCity()) == "" {
		logItem.GeoLocation.City = trans.Ptr("UNKNOWN")
	}
}
