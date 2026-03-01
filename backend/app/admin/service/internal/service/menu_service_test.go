package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tx7do/go-utils/trans"
	"go.uber.org/mock/gomock"

	resourceV1 "redhare-admin/api/gen/go/resource/service/v1"
	"redhare-admin/app/admin/service/internal/data/mocks"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
)

// TestMenuService_Get provides functionality for TestMenuService_Get.
func TestMenuService_Get(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockMenuRepo := mocks.NewMockMenuRepository(ctrl)

	srv := &MenuService{
		menuRepo: mockMenuRepo,
	}

	ctx := context.Background()
	req := &resourceV1.GetMenuRequest{
		QueryBy: &resourceV1.GetMenuRequest_Id{
			Id: 1,
		},
	}

	expectedMenu := &resourceV1.Menu{
		Id:   trans.Ptr(uint32(1)),
		Name: trans.Ptr("Test Menu"),
	}

	mockMenuRepo.EXPECT().Get(ctx, req).Return(expectedMenu, nil)

	resp, err := srv.Get(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, uint32(1), *resp.Id)
	assert.Equal(t, "Test Menu", *resp.Name)
}

// TestMenuService_List provides functionality for TestMenuService_List.
func TestMenuService_List(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockMenuRepo := mocks.NewMockMenuRepository(ctrl)

	srv := &MenuService{
		menuRepo: mockMenuRepo,
	}

	ctx := context.Background()
	req := &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	}

	expectedResp := &resourceV1.ListMenuResponse{
		Total: 1,
		Items: []*resourceV1.Menu{
			{
				Id:   trans.Ptr(uint32(1)),
				Name: trans.Ptr("Test Menu"),
			},
		},
	}

	// menu service list has a third argument: treeTravel boolean
	// TestMenuService_Get provides functionality for TestMenuService_Get.

	// TestMenuService_List provides functionality for TestMenuService_List.

	mockMenuRepo.EXPECT().List(ctx, req, false).Return(expectedResp, nil)

	resp, err := srv.List(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, uint64(1), resp.Total)
	assert.Len(t, resp.Items, 1)
}
