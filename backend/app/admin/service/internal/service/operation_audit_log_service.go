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

// OperationAuditLogService defines the data structure.
type OperationAuditLogService struct {
	log *log.Helper

	operationAuditLogRepo data.OperationAuditLogRepository
}

// NewOperationAuditLogService creates a new instance.
func NewOperationAuditLogService(
	ctx *bootstrap.Context,
	operationAuditLogRepo data.OperationAuditLogRepository,
) *OperationAuditLogService {
	return &OperationAuditLogService{
		log:                   ctx.NewLoggerHelper("operation-audit-log/service/admin-service"),
		operationAuditLogRepo: operationAuditLogRepo,
	}
}

// List implements the List method.
func (s *OperationAuditLogService) List(ctx context.Context, req *paginationV1.PagingRequest) (*auditV1.ListOperationAuditLogResponse, error) {
	return s.operationAuditLogRepo.List(ctx, req)
}

// Get implements the Get method.
func (s *OperationAuditLogService) Get(ctx context.Context, req *auditV1.GetOperationAuditLogRequest) (*auditV1.OperationAuditLog, error) {
	return s.operationAuditLogRepo.Get(ctx, req)
}

// Create implements the Create method.
func (s *OperationAuditLogService) Create(ctx context.Context, req *auditV1.CreateOperationAuditLogRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	if err := s.operationAuditLogRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
