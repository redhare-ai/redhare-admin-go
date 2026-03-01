package service

import (
	"context"

	log "redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"

	"google.golang.org/protobuf/types/known/emptypb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	"redhare-admin/app/admin/service/internal/data"

	adminV1 "redhare-admin/api/gen/go/admin/service/v1"
	auditV1 "redhare-admin/api/gen/go/audit/service/v1"
)

// DataAccessAuditLogService defines the data structure.
type DataAccessAuditLogService struct {
	log *log.Helper

	dataAccessAuditLogRepo data.DataAccessAuditLogRepository
}

// NewDataAccessAuditLogService creates a new instance.
func NewDataAccessAuditLogService(
	ctx *bootstrap.Context,
	dataAccessAuditLogRepo data.DataAccessAuditLogRepository,
) *DataAccessAuditLogService {
	return &DataAccessAuditLogService{
		log:                    ctx.NewLoggerHelper("data-access-audit-log/service/admin-service"),
		dataAccessAuditLogRepo: dataAccessAuditLogRepo,
	}
}

// List implements the List method.
func (s *DataAccessAuditLogService) List(ctx context.Context, req *paginationV1.PagingRequest) (*auditV1.ListDataAccessAuditLogResponse, error) {
	return s.dataAccessAuditLogRepo.List(ctx, req)
}

// Get implements the Get method.
func (s *DataAccessAuditLogService) Get(ctx context.Context, req *auditV1.GetDataAccessAuditLogRequest) (*auditV1.DataAccessAuditLog, error) {
	return s.dataAccessAuditLogRepo.Get(ctx, req)
}

// Create implements the Create method.
func (s *DataAccessAuditLogService) Create(ctx context.Context, req *auditV1.CreateDataAccessAuditLogRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	if err := s.dataAccessAuditLogRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
