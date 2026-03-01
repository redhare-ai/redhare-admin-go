package service

import (
	"context"

	log "redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"

	"entgo.io/ent/dialect/sql"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"

	"redhare-admin/app/admin/service/internal/data"

	adminV1 "redhare-admin/api/gen/go/admin/service/v1"
	dictV1 "redhare-admin/api/gen/go/dict/service/v1"

	"redhare-admin/pkg/constants"
	appViewer "redhare-admin/pkg/entgo/viewer"
	"redhare-admin/pkg/middleware/auth"
)

// LanguageService defines the data structure.
type LanguageService struct {
	log *log.Helper

	languageRepo data.LanguageRepository
}

// NewLanguageService creates a new instance.
func NewLanguageService(
	ctx *bootstrap.Context,
	languageRepo data.LanguageRepository,
) *LanguageService {
	svc := &LanguageService{
		log:          ctx.NewLoggerHelper("language/service/admin-service"),
		languageRepo: languageRepo,
	}

	svc.init()

	return svc
}

func (s *LanguageService) init() {
	ctx := appViewer.NewSystemViewerContext(context.Background())
	if count, _ := s.languageRepo.Count(ctx, []func(s *sql.Selector){}); count == 0 {
		_ = s.createDefaultLanguage(ctx)
	}
}

// List implements the List method.
func (s *LanguageService) List(ctx context.Context, req *paginationV1.PagingRequest) (*dictV1.ListLanguageResponse, error) {
	resp, err := s.languageRepo.List(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// Get implements the Get method.
func (s *LanguageService) Get(ctx context.Context, req *dictV1.GetLanguageRequest) (*dictV1.Language, error) {
	resp, err := s.languageRepo.Get(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// Create implements the Create method.
func (s *LanguageService) Create(ctx context.Context, req *dictV1.CreateLanguageRequest) (*emptypb.Empty, error) {
	if req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// Get operator information
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.CreatedBy = trans.Ptr(operator.UserId)

	if err = s.languageRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// Update implements the Update method.
func (s *LanguageService) Update(ctx context.Context, req *dictV1.UpdateLanguageRequest) (*emptypb.Empty, error) {
	if req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// Get operator information
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.UpdatedBy = trans.Ptr(operator.UserId)
	if req.UpdateMask != nil {
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "updated_by")
	}

	if err = s.languageRepo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// Delete implements the Delete method.
func (s *LanguageService) Delete(ctx context.Context, req *dictV1.DeleteLanguageRequest) (*emptypb.Empty, error) {
	if err := s.languageRepo.Delete(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// BatchCreate implements the BatchCreate method.
func (s *LanguageService) BatchCreate(ctx context.Context, req *dictV1.BatchCreateLanguagesRequest) (*emptypb.Empty, error) {
	if req == nil || len(req.GetItems()) == 0 {
		return &emptypb.Empty{}, nil
	}

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	for _, item := range req.GetItems() {
		if item == nil {
			continue
		}

		item.CreatedBy = trans.Ptr(operator.UserId)
		if err = s.languageRepo.Create(ctx, &dictV1.CreateLanguageRequest{Data: item}); err != nil {
			return nil, err
		}
	}

	return &emptypb.Empty{}, nil
}

// createDefaultLanguage
// LanguageService defines the data structure.

// NewLanguageService creates a new instance.

// List implements the List method.

// Get implements the Get method.

// Create implements the Create method.

// Update implements the Update method.

// Delete implements the Delete method.

// BatchCreate implements the BatchCreate method.

func (s *LanguageService) createDefaultLanguage(ctx context.Context) (err error) {
	for _, user := range constants.DefaultLanguages {
		if err = s.languageRepo.Create(ctx, &dictV1.CreateLanguageRequest{
			Data: user,
		}); err != nil {
			s.log.Errorf("create default language err: %v", err)
			return err
		}
	}

	return err
}
