package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"go.uber.org/mock/gomock"

	adminV1 "redhare-admin/api/gen/go/admin/service/v1"
	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
	"redhare-admin/app/admin/service/internal/data/mocks"
	"redhare-admin/pkg/constants"
	"redhare-admin/pkg/middleware/auth"
)

// TestTenantService_Get provides functionality for TestTenantService_Get.
func TestTenantService_Get(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTenantRepo := mocks.NewMockTenantRepository(ctrl)
	mockUserRepo := mocks.NewMockUserRepo(ctrl)

	// Create service directly to avoid complex bootstrap context initialization mock
	srv := &TenantService{
		tenantRepo: mockTenantRepo,
		userRepo:   mockUserRepo,
	}

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          uint32(9001),
		IsPlatformAdmin: trans.Ptr(true),
	})
	req := &identityV1.GetTenantRequest{
		QueryBy: &identityV1.GetTenantRequest_Id{
			Id: 1,
		},
	}

	expectedTenant := &identityV1.Tenant{
		Id:   trans.Ptr(uint32(1)),
		Name: trans.Ptr("Test Tenant"),
	}

	// Expect Get to be called
	mockTenantRepo.EXPECT().Get(ctx, req).Return(expectedTenant, nil)

	// Note(redhare-ai): enrichRelations is called but since AdminUserId is nil/0, it won't trigger userRepo.ListUsersByIds
	// TestTenantService_Get provides functionality for TestTenantService_Get.

	resp, err := srv.Get(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, uint32(1), *resp.Id)
	assert.Equal(t, "Test Tenant", *resp.Name)
}

// TestTenantService_List provides functionality for TestTenantService_List.
func TestTenantService_List(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTenantRepo := mocks.NewMockTenantRepository(ctrl)
	mockUserRepo := mocks.NewMockUserRepo(ctrl)

	srv := &TenantService{
		tenantRepo: mockTenantRepo,
		userRepo:   mockUserRepo,
	}

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          uint32(9002),
		IsPlatformAdmin: trans.Ptr(true),
	})
	req := &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	}

	expectedResp := &identityV1.ListTenantResponse{
		Total: 1,
		Items: []*identityV1.Tenant{
			{
				Id:   trans.Ptr(uint32(1)),
				Name: trans.Ptr("Test Tenant"),
			},
		},
	}

	mockTenantRepo.EXPECT().List(ctx, req).Return(expectedResp, nil)

	resp, err := srv.List(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, uint64(1), resp.Total)
	assert.Len(t, resp.Items, 1)
}

// TestTenantService_Count provides functionality for TestTenantService_Count.
func TestTenantService_Count(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTenantRepo := mocks.NewMockTenantRepository(ctrl)

	srv := &TenantService{
		tenantRepo: mockTenantRepo,
	}

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          uint32(9003),
		IsPlatformAdmin: trans.Ptr(true),
	})
	req := &paginationV1.PagingRequest{}

	mockTenantRepo.EXPECT().Count(ctx, req).Return(42, nil)

	resp, err := srv.Count(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, uint64(42), resp.Count)
}

func TestTenantService_List_NonPlatformRestrictedToOwnTenant(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTenantRepo := mocks.NewMockTenantRepository(ctrl)

	srv := &TenantService{
		tenantRepo: mockTenantRepo,
	}

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   uint32(1001),
		TenantId: trans.Ptr(uint32(2)),
		Roles:    []string{constants.TenantAdminRoleCode},
	})

	expectedTenant := &identityV1.Tenant{
		Id:   trans.Ptr(uint32(2)),
		Name: trans.Ptr("Tenant-2"),
	}
	mockTenantRepo.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, req *identityV1.GetTenantRequest) (*identityV1.Tenant, error) {
			assert.Equal(t, uint32(2), req.GetId())
			return expectedTenant, nil
		},
	)

	resp, err := srv.List(ctx, &paginationV1.PagingRequest{})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, uint64(1), resp.GetTotal())
	assert.Len(t, resp.GetItems(), 1)
	assert.Equal(t, uint32(2), resp.GetItems()[0].GetId())
}

func TestTenantService_Get_NonPlatformIgnoresRequestedTenant(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTenantRepo := mocks.NewMockTenantRepository(ctrl)

	srv := &TenantService{
		tenantRepo: mockTenantRepo,
	}

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   uint32(1002),
		TenantId: trans.Ptr(uint32(2)),
		Roles:    []string{constants.TenantAdminRoleCode},
	})

	expectedTenant := &identityV1.Tenant{
		Id:   trans.Ptr(uint32(2)),
		Name: trans.Ptr("Tenant-2"),
	}
	mockTenantRepo.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, req *identityV1.GetTenantRequest) (*identityV1.Tenant, error) {
			assert.Equal(t, uint32(2), req.GetId())
			return expectedTenant, nil
		},
	)

	resp, err := srv.Get(ctx, &identityV1.GetTenantRequest{
		QueryBy: &identityV1.GetTenantRequest_Id{Id: 1},
	})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, uint32(2), resp.GetId())
}

func TestRequirePlatformAdmin_ByFlag(t *testing.T) {
	t.Parallel()

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          uint32(100),
		TenantId:        trans.Ptr(uint32(1)),
		IsPlatformAdmin: trans.Ptr(true),
	})

	payload, err := requirePlatformAdmin(ctx)
	assert.NoError(t, err)
	assert.NotNil(t, payload)
	assert.True(t, payload.GetIsPlatformAdmin())
}

func TestRequirePlatformAdmin_ByRoleCode(t *testing.T) {
	t.Parallel()

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   uint32(101),
		TenantId: trans.Ptr(uint32(2)),
		Roles:    []string{constants.PlatformAdminRoleCode},
	})

	payload, err := requirePlatformAdmin(ctx)
	assert.NoError(t, err)
	assert.NotNil(t, payload)
}

func TestRequirePlatformAdmin_RejectsTenantRole(t *testing.T) {
	t.Parallel()

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   uint32(102),
		TenantId: trans.Ptr(uint32(3)),
		Roles:    []string{constants.TenantAdminRoleCode},
	})

	payload, err := requirePlatformAdmin(ctx)
	assert.Nil(t, payload)
	assert.Error(t, err)
	assert.True(t, adminV1.IsForbidden(err))
}
