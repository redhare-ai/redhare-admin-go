package user

import (
	"context"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"google.golang.org/protobuf/types/known/emptypb"
	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
)

// AdminService defines user-management use-cases required by admin HTTP handlers.
type AdminService interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListUserResponse, error)
	Get(ctx context.Context, req *identityV1.GetUserRequest) (*identityV1.User, error)
	Create(ctx context.Context, req *identityV1.CreateUserRequest) (*emptypb.Empty, error)
	Update(ctx context.Context, req *identityV1.UpdateUserRequest) (*emptypb.Empty, error)
	Delete(ctx context.Context, req *identityV1.DeleteUserRequest) (*emptypb.Empty, error)
	EditUserPassword(ctx context.Context, req *identityV1.EditUserPasswordRequest) (*emptypb.Empty, error)
	UserExists(ctx context.Context, req *identityV1.UserExistsRequest) (*identityV1.UserExistsResponse, error)
}
