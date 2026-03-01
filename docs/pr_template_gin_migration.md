# PR Template: Gin HTTP Entry -> Pure Gin Routing

## Title Suggestion

`feat(admin): migrate backend HTTP transport to pure gin routing`

## Branch and Push Commands

```bash
# create feature branch from current HEAD (contains migration commits)
git switch -c codex/gin-backend-migration

# push branch
git push -u origin codex/gin-backend-migration
```

## PR Description Template

```md
## Summary

Migrate admin backend HTTP transport from gin HTTP entrypoint forwarding mode to pure Gin routing, while keeping frontend behavior compatible.

## What Changed

- Added Gin server entrypoint and native route modules:
  - auth/profile/portal
  - rbac/user-role-menu-permission
  - tenant/org-unit/position/api-resource
  - dict/language/task/file
  - login policy, audit logs, internal message
  - file transfer + ueditor upload/download
- Removed gin HTTP fallback proxy in Gin server.
- Kept response/error shape compatible via proto codec helpers.
- Updated DI wiring (`main.go`, `wire_gen.go`) to inject all required services.
- Added missing service methods used by generated HTTP contracts:
  - `AdminPortalService.GetInitialContext`
  - `LanguageService.BatchCreate`
- Fixed unrelated existing test issues so `go test ./...` is green.

## Route Coverage

- Generated + custom backend routes: `136`
- Native Gin routes: `136`
- Missing: `0`
- Extra: `0`

## Validation

- `go test ./app/admin/service/internal/transport/http -count=1`
- `go test ./app/admin/service/cmd/server -count=1`
- `go test ./app/admin/service/internal/service -count=1`
- `go test ./... -count=1`
- Frontend regression checklist: `docs/frontend_gin_regression_checklist.md`

## Compatibility / Risk

- Frontend API paths unchanged.
- Auth and viewer context injection preserved.
- Error response format preserved.
- Remaining risk is behavior-level edge cases; mitigated via full regression checklist.

## Rollback Plan

Revert migration commits:
- `91f586bc` (gin routing migration)
- `0296db4e` (test stability fixes)

## Checklist

- [ ] CI passes
- [ ] Frontend regression checklist executed
- [ ] Key flows verified: login/menu/permission/upload/internal-message/audit
```

## Recommended PR Attachments

- Screenshot/video of smoke flow (login -> dashboard -> logout)
- Screenshot/video of file upload/download flow
- API diff note (confirm no endpoint path change)
