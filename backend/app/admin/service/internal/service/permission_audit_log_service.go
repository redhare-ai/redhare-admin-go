package service

import (
	"context"

	log "redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"google.golang.org/protobuf/types/known/emptypb"

	"redhare-admin/app/admin/service/internal/data"

	adminV1 "redhare-admin/api/gen/go/admin/service/v1"
	auditV1 "redhare-admin/api/gen/go/audit/service/v1"
)

// PermissionAuditLogService defines the data structure.
type PermissionAuditLogService struct {
	log *log.Helper

	permissionAuditLogRepo data.PermissionAuditLogRepository
}

// NewPermissionAuditLogService creates a new instance.
func NewPermissionAuditLogService(
	ctx *bootstrap.Context,
	permissionAuditLogRepo data.PermissionAuditLogRepository,
) *PermissionAuditLogService {
	return &PermissionAuditLogService{
		log:                    ctx.NewLoggerHelper("permission-audit-log/service/admin-service"),
		permissionAuditLogRepo: permissionAuditLogRepo,
	}
}

// List implements the List method.
func (s *PermissionAuditLogService) List(ctx context.Context, req *paginationV1.PagingRequest) (*auditV1.ListPermissionAuditLogResponse, error) {
	resp, err := s.permissionAuditLogRepo.List(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// Get implements the Get method.
func (s *PermissionAuditLogService) Get(ctx context.Context, req *auditV1.GetPermissionAuditLogRequest) (*auditV1.PermissionAuditLog, error) {
	resp, err := s.permissionAuditLogRepo.Get(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// Create implements the Create method.
func (s *PermissionAuditLogService) Create(ctx context.Context, req *auditV1.CreatePermissionAuditLogRequest) (*emptypb.Empty, error) {
	if req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	if err := s.permissionAuditLogRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
