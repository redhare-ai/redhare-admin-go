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

// LoginAuditLogService defines the data structure.
type LoginAuditLogService struct {
	log *log.Helper

	loginAuditLogRepo data.LoginAuditLogRepository
}

// NewLoginAuditLogService creates a new instance.
func NewLoginAuditLogService(
	ctx *bootstrap.Context,
	loginAuditLogRepo data.LoginAuditLogRepository,
) *LoginAuditLogService {
	return &LoginAuditLogService{
		log:               ctx.NewLoggerHelper("login-audit-log/service/admin-service"),
		loginAuditLogRepo: loginAuditLogRepo,
	}
}

// List implements the List method.
func (s *LoginAuditLogService) List(ctx context.Context, req *paginationV1.PagingRequest) (*auditV1.ListLoginAuditLogResponse, error) {
	return s.loginAuditLogRepo.List(ctx, req)
}

// Get implements the Get method.
func (s *LoginAuditLogService) Get(ctx context.Context, req *auditV1.GetLoginAuditLogRequest) (*auditV1.LoginAuditLog, error) {
	return s.loginAuditLogRepo.Get(ctx, req)
}

// Create implements the Create method.
func (s *LoginAuditLogService) Create(ctx context.Context, req *auditV1.CreateLoginAuditLogRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	if err := s.loginAuditLogRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
