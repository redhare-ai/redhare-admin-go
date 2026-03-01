package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tx7do/go-utils/trans"
	"go.uber.org/mock/gomock"

	permissionV1 "redhare-admin/api/gen/go/permission/service/v1"
	"redhare-admin/app/admin/service/internal/data/mocks"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
)

// TestRoleService_Get provides functionality for TestRoleService_Get.
func TestRoleService_Get(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRoleRepo := mocks.NewMockRoleRepository(ctrl)
	mockTenantRepo := mocks.NewMockTenantRepository(ctrl)

	srv := &RoleService{
		roleRepo:   mockRoleRepo,
		tenantRepo: mockTenantRepo,
	}

	ctx := context.Background()
	req := &permissionV1.GetRoleRequest{
		QueryBy: &permissionV1.GetRoleRequest_Id{
			Id: 1,
		},
	}

	expectedRole := &permissionV1.Role{
		Id:   trans.Ptr(uint32(1)),
		Name: trans.Ptr("Test Role"),
	}

	mockRoleRepo.EXPECT().Get(ctx, req).Return(expectedRole, nil)

	// Since tenantId is 0, tenantRepo fetchRelationInfo is a no-op
	// TestRoleService_Get provides functionality for TestRoleService_Get.

	resp, err := srv.Get(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, uint32(1), *resp.Id)
	assert.Equal(t, "Test Role", *resp.Name)
}

// TestRoleService_List provides functionality for TestRoleService_List.
func TestRoleService_List(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRoleRepo := mocks.NewMockRoleRepository(ctrl)
	mockTenantRepo := mocks.NewMockTenantRepository(ctrl)

	srv := &RoleService{
		roleRepo:   mockRoleRepo,
		tenantRepo: mockTenantRepo,
	}

	ctx := context.Background()
	req := &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	}

	expectedResp := &permissionV1.ListRoleResponse{
		Total: 1,
		Items: []*permissionV1.Role{
			{
				Id:   trans.Ptr(uint32(1)),
				Name: trans.Ptr("Test Role"),
			},
		},
	}

	mockRoleRepo.EXPECT().List(ctx, req).Return(expectedResp, nil)

	resp, err := srv.List(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, uint64(1), resp.Total)
	assert.Len(t, resp.Items, 1)
}

// TestRoleService_Count provides functionality for TestRoleService_Count.
func TestRoleService_Count(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRoleRepo := mocks.NewMockRoleRepository(ctrl)

	srv := &RoleService{
		roleRepo: mockRoleRepo,
	}

	ctx := context.Background()
	req := &paginationV1.PagingRequest{}

	mockRoleRepo.EXPECT().Count(ctx, req).Return(42, nil)

	resp, err := srv.Count(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, uint64(42), resp.Count)
}
