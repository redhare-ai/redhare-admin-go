package service

import (
	"context"

	log "redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"

	"github.com/tx7do/go-utils/trans"
	"google.golang.org/genproto/protobuf/field_mask"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"

	"redhare-admin/app/admin/service/internal/data"

	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
	identityV1 "redhare-admin/api/gen/go/identity/service/v1"

	"redhare-admin/pkg/middleware/auth"
)

// UserProfileService defines the data structure.
type UserProfileService struct {
	userRepo           data.UserRepo
	roleRepo           data.RoleRepository
	userCredentialRepo data.UserCredentialRepository
	membershipRepo     data.MembershipRepository

	log *log.Helper
}

// NewUserProfileService creates a new instance.
func NewUserProfileService(
	ctx *bootstrap.Context,
	userRepo data.UserRepo,
	roleRepo data.RoleRepository,
	userCredentialRepo data.UserCredentialRepository,
	membershipRepo data.MembershipRepository,
) *UserProfileService {
	return &UserProfileService{
		log:                ctx.NewLoggerHelper("user-profile/service/admin-service"),
		userRepo:           userRepo,
		roleRepo:           roleRepo,
		userCredentialRepo: userCredentialRepo,
		membershipRepo:     membershipRepo,
	}
}

// GetUser implements the GetUser method.
func (s *UserProfileService) GetUser(ctx context.Context, _ *emptypb.Empty) (*identityV1.User, error) {
	// Get operator information
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{
			Id: operator.UserId,
		},
	})
	if err != nil {
		s.log.Errorf("查询User失败[%s]", err.Error())
		return nil, authenticationV1.ErrorNotFound("user not found")
	}

	roleCodes, err := s.roleRepo.ListRoleCodesByRoleIds(ctx, user.GetRoleIds())
	if err != nil {
		s.log.Errorf("get user role codes failed [%s]", err.Error())
	}
	if roleCodes != nil {
		user.Roles = roleCodes
	}

	return user, err
}

// UpdateUser implements the UpdateUser method.
func (s *UserProfileService) UpdateUser(ctx context.Context, req *identityV1.UpdateUserRequest) (*emptypb.Empty, error) {
	// Get operator information
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.Id = trans.Ptr(operator.UserId)
	req.Id = operator.UserId

	if err = s.userRepo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// ChangePassword implements the ChangePassword method.
func (s *UserProfileService) ChangePassword(ctx context.Context, req *identityV1.ChangePasswordRequest) (*emptypb.Empty, error) {
	// Get operator information
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	err = s.userCredentialRepo.ChangeCredential(ctx, &authenticationV1.ChangeCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    operator.GetUsername(),
		OldCredential: req.GetOldPassword(),
		NewCredential: req.GetNewPassword(),
	})
	return &emptypb.Empty{}, err
}

// DeleteAvatar deletes avatar
func (s *UserProfileService) DeleteAvatar(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	// Get operator information
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	if err = s.userRepo.Update(ctx, &identityV1.UpdateUserRequest{
		Data: &identityV1.User{
			Id:     trans.Ptr(operator.UserId),
			Avatar: trans.Ptr(""),
		},
		UpdateMask: &field_mask.FieldMask{
			Paths: []string{"avatar"},
		},
	}); err != nil {
		s.log.Errorf("delete user avatar failed [%s]", err.Error())
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// UploadAvatar uploads avatar
func (s *UserProfileService) UploadAvatar(ctx context.Context, req *identityV1.UploadAvatarRequest) (*identityV1.UploadAvatarResponse, error) {
	// Get operator information
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	var avatarURL string
	switch req.GetSource().(type) {
	case *identityV1.UploadAvatarRequest_ImageBase64:
	case *identityV1.UploadAvatarRequest_ImageUrl:
		avatarURL = req.GetImageUrl()
	default:
		s.log.Errorf("upload avatar failed, invalid avatar source")
		return nil, authenticationV1.ErrorBadRequest("invalid avatar source")
	}

	if err = s.userRepo.Update(ctx, &identityV1.UpdateUserRequest{
		Data: &identityV1.User{
			Id:     trans.Ptr(operator.UserId),
			Avatar: trans.Ptr(avatarURL),
		},
		UpdateMask: &field_mask.FieldMask{
			Paths: []string{"avatar"},
		},
	}); err != nil {
		s.log.Errorf("delete user avatar failed [%s]", err.Error())
		return nil, err
	}

	return &identityV1.UploadAvatarResponse{
		Url: avatarURL,
	}, nil
}

// BindContact binds phone number or email
func (s *UserProfileService) BindContact(context.Context, *identityV1.BindContactRequest) (*emptypb.Empty, error) {
	return nil, nil
}

// VerifyContact verifies phone number or email

func (s *UserProfileService) VerifyContact(context.Context, *identityV1.VerifyContactRequest) (*emptypb.Empty, error) {
	return nil, nil
}

// ListUserTenants returns the list of tenants the current user has active memberships in.
func (s *UserProfileService) ListUserTenants(ctx context.Context) ([]*identityV1.Membership, error) {
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// Query memberships from control-plane context without tenant scoping, otherwise
	// the tenant guard would only return memberships for the currently active tenant.
	queryPayload, _ := proto.Clone(operator).(*authenticationV1.UserTokenPayload)
	if queryPayload == nil {
		queryPayload = &authenticationV1.UserTokenPayload{
			UserId: operator.UserId,
			Roles:  append([]string(nil), operator.GetRoles()...),
		}
	}
	queryPayload.TenantId = nil

	queryCtx := data.WithControlPlaneDB(ctx)
	queryCtx = auth.NewContext(queryCtx, queryPayload)

	memberships, err := s.membershipRepo.GetUserActiveMemberships(queryCtx, operator.UserId)
	if err != nil {
		s.log.Errorf("list user tenants failed [%s]", err.Error())
		return nil, err
	}

	return memberships, nil
}
