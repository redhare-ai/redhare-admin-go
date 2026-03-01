package user

import (
	"context"

	identityV1 "redhare-admin/api/gen/go/identity/service/v1"

	"google.golang.org/protobuf/types/known/emptypb"
)

// ProfileService defines self-profile use-cases required by HTTP handlers.
type ProfileService interface {
	GetUser(ctx context.Context, req *emptypb.Empty) (*identityV1.User, error)
	UpdateUser(ctx context.Context, req *identityV1.UpdateUserRequest) (*emptypb.Empty, error)
	ChangePassword(ctx context.Context, req *identityV1.ChangePasswordRequest) (*emptypb.Empty, error)
	UploadAvatar(ctx context.Context, req *identityV1.UploadAvatarRequest) (*identityV1.UploadAvatarResponse, error)
	DeleteAvatar(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error)
	BindContact(ctx context.Context, req *identityV1.BindContactRequest) (*emptypb.Empty, error)
	VerifyContact(ctx context.Context, req *identityV1.VerifyContactRequest) (*emptypb.Empty, error)
	ListUserTenants(ctx context.Context) ([]*identityV1.Membership, error)
}
