package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tx7do/go-utils/trans"
	"go.uber.org/mock/gomock"

	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
	"redhare-admin/app/admin/service/internal/data/mocks"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
)

// TestUserService_Get provides functionality for TestUserService_Get.
func TestUserService_Get(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockUserRepo(ctrl)
	mockRoleRepo := mocks.NewMockRoleRepository(ctrl)
	mockTenantRepo := mocks.NewMockTenantRepository(ctrl)
	mockOrgUnitRepo := mocks.NewMockOrgUnitRepository(ctrl)
	mockPositionRepo := mocks.NewMockPositionRepository(ctrl)

	srv := &UserService{
		userRepo:     mockUserRepo,
		roleRepo:     mockRoleRepo,
		tenantRepo:   mockTenantRepo,
		orgUnitRepo:  mockOrgUnitRepo,
		positionRepo: mockPositionRepo,
	}

	ctx := context.Background()
	req := &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{
			Id: 1,
		},
	}

	expectedUser := &identityV1.User{
		Id:       trans.Ptr(uint32(1)),
		Username: trans.Ptr("testuser"),
	}

	mockUserRepo.EXPECT().Get(ctx, req).Return(expectedUser, nil)

	// Since enrichRelations is called, it extracts RelationIDs, but if they are 0/empty,
	// fetchRelationInfo is a no-op, skipping roleRepo/tenantRepo mock requirements.
	// TestUserService_Get provides functionality for TestUserService_Get.

	resp, err := srv.Get(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, uint32(1), *resp.Id)
	assert.Equal(t, "testuser", *resp.Username)
}

// TestUserService_List provides functionality for TestUserService_List.
func TestUserService_List(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockUserRepo(ctrl)
	mockRoleRepo := mocks.NewMockRoleRepository(ctrl)
	mockTenantRepo := mocks.NewMockTenantRepository(ctrl)
	mockOrgUnitRepo := mocks.NewMockOrgUnitRepository(ctrl)
	mockPositionRepo := mocks.NewMockPositionRepository(ctrl)

	srv := &UserService{
		userRepo:     mockUserRepo,
		roleRepo:     mockRoleRepo,
		tenantRepo:   mockTenantRepo,
		orgUnitRepo:  mockOrgUnitRepo,
		positionRepo: mockPositionRepo,
	}

	ctx := context.Background()
	req := &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	}

	expectedResp := &identityV1.ListUserResponse{
		Total: 1,
		Items: []*identityV1.User{
			{
				Id:       trans.Ptr(uint32(1)),
				Username: trans.Ptr("testuser"),
			},
		},
	}

	mockUserRepo.EXPECT().List(ctx, req).Return(expectedResp, nil)

	resp, err := srv.List(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, uint64(1), resp.Total)
	assert.Len(t, resp.Items, 1)
}

// TestUserService_Count provides functionality for TestUserService_Count.
func TestUserService_Count(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockUserRepo(ctrl)

	srv := &UserService{
		userRepo: mockUserRepo,
	}

	ctx := context.Background()
	req := &paginationV1.PagingRequest{}

	mockUserRepo.EXPECT().Count(ctx, req).Return(42, nil)

	resp, err := srv.Count(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, uint64(42), resp.Count)
}
