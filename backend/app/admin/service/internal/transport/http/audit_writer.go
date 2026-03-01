package httptransport

// audit_writer.go — Async dispatch of audit log bundles to service layer.

import (
	"context"

	log "redhare-admin/pkg/applog"
)

func writeAuditBundleAsync(
	ctx context.Context,
	deps *AuditDeps,
	logger *log.Helper,
	path string,
	bundle *auditWriteBundle,
) {
	if deps == nil || bundle == nil {
		return
	}
	if bundle.apiRequest == nil &&
		bundle.dataAccessRequest == nil &&
		bundle.operationRequest == nil &&
		bundle.permissionRequest == nil &&
		bundle.loginRequest == nil {
		return
	}

	go func() {
		writeCtx, cancel := context.WithTimeout(ctx, auditWriteTimeout)
		defer cancel()

		if deps.ApiAuditLogService != nil && bundle.apiRequest != nil {
			if _, err := deps.ApiAuditLogService.Create(writeCtx, bundle.apiRequest); err != nil && logger != nil {
				logger.Warnf("[AUDIT] create api log failed path=%s err=%v", path, err)
			}
		}

		if deps.DataAccessAuditLogService != nil && bundle.dataAccessRequest != nil {
			if _, err := deps.DataAccessAuditLogService.Create(writeCtx, bundle.dataAccessRequest); err != nil && logger != nil {
				logger.Warnf("[AUDIT] create data-access log failed path=%s err=%v", path, err)
			}
		}

		if deps.OperationAuditLogService != nil && bundle.operationRequest != nil {
			if _, err := deps.OperationAuditLogService.Create(writeCtx, bundle.operationRequest); err != nil && logger != nil {
				logger.Warnf("[AUDIT] create operation log failed path=%s err=%v", path, err)
			}
		}

		if deps.PermissionAuditLogService != nil && bundle.permissionRequest != nil {
			if _, err := deps.PermissionAuditLogService.Create(writeCtx, bundle.permissionRequest); err != nil && logger != nil {
				logger.Warnf("[AUDIT] create permission log failed path=%s err=%v", path, err)
			}
		}

		if deps.LoginAuditLogService != nil && bundle.loginRequest != nil {
			if _, err := deps.LoginAuditLogService.Create(writeCtx, bundle.loginRequest); err != nil && logger != nil {
				logger.Warnf("[AUDIT] create login log failed path=%s err=%v", path, err)
			}
		}
	}()
}
