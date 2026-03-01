# Gin Backend Migration Frontend Regression Checklist

## Goal

Verify that frontend behavior is unchanged after backend HTTP transport migration from Gin routing entrypoint to pure Gin routing.

## Preconditions

- Backend branch includes commits:
  - `91f586bc` (`feat(admin): migrate backend HTTP transport to full gin routes`)
  - `0296db4e` (`test: fix flaky assumptions and local-infra dependency in backend tests`)
- Backend passes:
  - `go test ./... -count=1`
- Frontend and backend environments are started with your normal local config.

## Smoke Flow

- [ ] Open login page and submit valid credentials.
- [ ] Verify login success and redirect to dashboard.
- [ ] Refresh browser and verify session remains valid.
- [ ] Trigger token refresh path (wait near token expiry or force refresh flow).
- [ ] Logout and confirm return to login page.
- [ ] Access protected page after logout and confirm redirect/unauthorized handling.

## Core Module Checks

- [ ] User Management: list/create/edit/delete user, reset user password, user exists check.
- [ ] Role Management: list/create/edit/delete role.
- [ ] Menu Management: list/create/edit/delete menu.
- [ ] Permission Management: list/create/edit/delete permission, sync permissions.
- [ ] Permission Group: list/create/edit/delete permission group.
- [ ] Tenant Management: list/create/edit/delete tenant, tenant exists, create tenant with admin.
- [ ] Org Unit: list/create/edit/delete org unit.
- [ ] Position: list/create/edit/delete position.
- [ ] API Resource: list/create/edit/delete API, sync APIs, walk-route data.
- [ ] Login Policy: list/create/edit/delete policy.

## Profile and Portal Checks

- [ ] `/me`: query profile, update profile.
- [ ] Password change.
- [ ] Avatar upload and delete.
- [ ] Bind contact and verify contact.
- [ ] Navigation routes fetch.
- [ ] Permission codes fetch.
- [ ] Initial context fetch.

## Dictionary and Language Checks

- [ ] Dict type list/get/get-by-code/create/update/delete.
- [ ] Dict entry list/create/update/delete.
- [ ] Language list/get/create/update/delete/batch-create.

## Task and File Checks

- [ ] Task list/get-by-id/get-by-type/create/update/delete.
- [ ] Task type names.
- [ ] Task restart/start/stop/control.
- [ ] File metadata list/get/create/update/delete.
- [ ] File upload (`POST`/`PUT`), download (`GET`), range download.
- [ ] UEditor query (`GET /admin/v1/ueditor`) and upload (`POST`/`PUT /admin/v1/ueditor`).

## Audit and Internal Message Checks

- [ ] Permission audit log list/get.
- [ ] Policy evaluation log list/get.
- [ ] Login audit log list/get.
- [ ] API audit log list/get.
- [ ] Operation audit log list/get.
- [ ] Data access audit log list/get.
- [ ] Internal message list/get/update/delete/send/revoke.
- [ ] Internal message category list/get/create/update/delete.
- [ ] Internal message inbox/list/delete/read.

## Compatibility Expectations

- [ ] Response JSON fields are unchanged for existing frontend parsing code.
- [ ] Error code/reason/message format is unchanged for frontend error handling.
- [ ] Route-level auth behavior matches previous behavior.
- [ ] No newly introduced CORS or status code regressions.

## Completion Criteria

- [ ] All required flows above pass.
- [ ] No new frontend code change required for backend migration compatibility.
