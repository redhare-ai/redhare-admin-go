# Tenant Full Test Cases

## Scope

The test suite validates tenant security boundaries across backend middleware, data isolation, and frontend runtime behavior.

## Automated Cases

| ID | Scenario | Expected Result | Automated By |
| --- | --- | --- | --- |
| TENANT-001 | Query list under tenant A context | Only tenant A data returned | `backend/app/admin/service/internal/data/tenant_isolation_test.go` |
| TENANT-002 | Direct `Get(id)` for tenant B record under tenant A context | Not found | `backend/app/admin/service/internal/data/tenant_isolation_test.go` |
| TENANT-003 | `Query().Only(id)` for tenant B record under tenant A context | Not found | `backend/app/admin/service/internal/data/tenant_isolation_test.go` |
| TENANT-004 | Bulk update tenant B data under tenant A context | 0 rows affected | `backend/app/admin/service/internal/data/tenant_isolation_test.go` |
| TENANT-005 | `UpdateOneID` tenant B record under tenant A context | Not found | `backend/app/admin/service/internal/data/tenant_isolation_test.go` |
| TENANT-006 | Create with forged `tenant_id` | Forbidden | `backend/app/admin/service/internal/data/tenant_isolation_test.go` |
| TENANT-007 | Create without `tenant_id` | `tenant_id` auto-injected from context | `backend/app/admin/service/internal/data/tenant_isolation_test.go` |
| TENANT-008 | Resolve tenant by `X-Tenant-ID` with valid membership | Request allowed | `backend/app/admin/service/internal/transport/http/tenant_middleware_test.go` |
| TENANT-009 | Resolve tenant by `X-Tenant-ID` without membership | Request blocked | `backend/app/admin/service/internal/transport/http/tenant_middleware_test.go` |
| TENANT-010 | Resolve tenant by custom domain with membership | Request allowed | `backend/app/admin/service/internal/transport/http/tenant_middleware_test.go` |
| TENANT-011 | Resolve tenant by custom domain without membership | Request blocked | `backend/app/admin/service/internal/transport/http/tenant_middleware_test.go` |
| TENANT-012 | Resolve tenant by subdomain with membership | Request allowed | `backend/app/admin/service/internal/transport/http/tenant_middleware_test.go` |
| TENANT-013 | Tenant status `FREEZE` | Request blocked | `backend/app/admin/service/internal/transport/http/tenant_middleware_test.go` |
| TENANT-014 | Tenant status `EXPIRED` | Request blocked | `backend/app/admin/service/internal/transport/http/tenant_middleware_test.go` |
| TENANT-015 | Tenant `expired_at` in the past (status still `ON`) | Request blocked | `backend/app/admin/service/internal/transport/http/tenant_middleware_test.go` |
| TENANT-016 | Tenant `unsubscribe_at` in the past (status still `ON`) | Request blocked | `backend/app/admin/service/internal/transport/http/tenant_middleware_test.go` |
| TENANT-017 | Platform admin with no tenant context visits tenant-scoped page | Redirected to `/tenant/required` | `frontend/apps/admin/e2e/tenant-context.spec.ts` |
| TENANT-018 | Tenant switch action triggers `/admin/v1/me` request | No `X-Tenant-ID` header on `/admin/v1/me` | `frontend/apps/admin/e2e/tenant-context.spec.ts` |
| TENANT-019 | Non-platform user visits `/tenant/databases` | Redirected away | `frontend/apps/admin/e2e/tenant-database-access.spec.ts` |
| TENANT-020 | Platform admin visits `/tenant/databases` | Page allowed and DB mappings loaded | `frontend/apps/admin/e2e/tenant-database-access.spec.ts` |

## Commands

```bash
# Backend
cd backend
go test ./app/admin/service/internal/data ./app/admin/service/internal/transport/http -count=1
make ci

# Frontend quality gates
cd ../frontend
pnpm run check
pnpm run lint

# Frontend tenant e2e
cd apps/admin
pnpm test:e2e -- --grep tenant
```

## Notes

- `check-circular` is currently in compatibility mode and warns when `circular-dependency-scanner` API is unavailable.
- `make ci` may print a non-strict warning for `govulncheck` depending on toolchain/network, while still succeeding.
