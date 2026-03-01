package service

import (
	"context"

	log "redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"

	"github.com/getkin/kin-openapi/openapi3"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"

	"redhare-admin/app/admin/service/cmd/server/assets"
	"redhare-admin/app/admin/service/internal/data"

	adminV1 "redhare-admin/api/gen/go/admin/service/v1"
	resourceV1 "redhare-admin/api/gen/go/resource/service/v1"

	"redhare-admin/pkg/authorizer"
	appViewer "redhare-admin/pkg/entgo/viewer"
	"redhare-admin/pkg/middleware/auth"
)

// ApiService defines the data structure.
type ApiService struct {
	log *log.Helper

	repo        data.ApiRepository
	authorizer  *authorizer.Authorizer
	routeWalker RouteWalker
}

// NewApiService creates a new instance.
func NewApiService(
	ctx *bootstrap.Context,
	repo data.ApiRepository,
	authorizer *authorizer.Authorizer,
) *ApiService {
	svc := &ApiService{
		log:        ctx.NewLoggerHelper("api/service/admin-service"),
		repo:       repo,
		authorizer: authorizer,
	}

	svc.init()

	return svc
}

func (s *ApiService) init() {
	ctx := appViewer.NewSystemViewerContext(context.Background())
	count, err := s.repo.Count(ctx, &paginationV1.PagingRequest{})
	if err != nil {
		s.log.Errorf("count api failed during init: %v", err)
		return
	}
	if count == nil {
		s.log.Error("count api response is nil during init")
		return
	}

	if count.GetCount() == 0 {
		_, _ = s.SyncApis(ctx, &emptypb.Empty{})
	}
}

// RegisterRouteWalker implements the RegisterRouteWalker method.
func (s *ApiService) RegisterRouteWalker(routeWalker RouteWalker) {
	s.routeWalker = routeWalker
}

// List implements the List method.
func (s *ApiService) List(ctx context.Context, req *paginationV1.PagingRequest) (*resourceV1.ListApiResponse, error) {
	return s.repo.List(ctx, req)
}

// Get implements the Get method.
func (s *ApiService) Get(ctx context.Context, req *resourceV1.GetApiRequest) (*resourceV1.Api, error) {
	return s.repo.Get(ctx, req)
}

// Create implements the Create method.
func (s *ApiService) Create(ctx context.Context, req *resourceV1.CreateApiRequest) (*emptypb.Empty, error) {
	if req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// Get operator information
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.CreatedBy = trans.Ptr(operator.UserId)

	if err = s.repo.Create(ctx, req); err != nil {
		return nil, err
	}

	// Permission
	if err = s.authorizer.ResetPolicies(ctx); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// Update implements the Update method.
func (s *ApiService) Update(ctx context.Context, req *resourceV1.UpdateApiRequest) (*emptypb.Empty, error) {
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

	if err = s.repo.Update(ctx, req); err != nil {
		return nil, err
	}

	// Permission
	if err = s.authorizer.ResetPolicies(ctx); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// Delete implements the Delete method.
func (s *ApiService) Delete(ctx context.Context, req *resourceV1.DeleteApiRequest) (*emptypb.Empty, error) {
	if err := s.repo.Delete(ctx, req); err != nil {
		return nil, err
	}

	// Permission
	if err := s.authorizer.ResetPolicies(ctx); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// SyncApis implements the SyncApis method.
func (s *ApiService) SyncApis(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	_ = s.repo.Truncate(ctx)

	if err := s.syncWithOpenAPI(ctx); err != nil {
		return nil, err
	}

	// Permission
	if err := s.authorizer.ResetPolicies(ctx); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// syncWithOpenAPI syncs API resources using OpenAPI spec
func (s *ApiService) syncWithOpenAPI(ctx context.Context) error {
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromData(assets.OpenApiData)
	if err != nil {
		s.log.Fatalf("加载 OpenAPI 文档失败: %v", err)
		return adminV1.ErrorInternalServerError("load OpenAPI document failed")
	}

	if doc == nil {
		s.log.Fatal("OpenAPI 文档为空")
		return adminV1.ErrorInternalServerError("OpenAPI document is nil")
	}
	if doc.Paths == nil {
		s.log.Fatal("OpenAPI 文档的路径为空")
		return adminV1.ErrorInternalServerError("OpenAPI document paths is nil")
	}

	var count uint32 = 0
	var apiList []*resourceV1.Api

	// Iterate through all paths and operations
	for path, pathItem := range doc.Paths.Map() {
		for method, operation := range pathItem.Operations() {

			var module string
			var moduleDescription string
			if len(operation.Tags) > 0 {
				tag := doc.Tags.Get(operation.Tags[0])
				if tag != nil {
					module = tag.Name
					moduleDescription = tag.Description
				}
			}

			count++

			apiList = append(apiList, &resourceV1.Api{
				Id:                trans.Ptr(count),
				Path:              trans.Ptr(path),
				Method:            trans.Ptr(method),
				Module:            trans.Ptr(module),
				ModuleDescription: trans.Ptr(moduleDescription),
				Description:       trans.Ptr(operation.Description),
				Operation:         trans.Ptr(operation.OperationID),
			})
		}
	}

	for i, res := range apiList {
		res.Id = trans.Ptr(uint32(i + 1))
		_ = s.repo.Update(ctx, &resourceV1.UpdateApiRequest{
			AllowMissing: trans.Ptr(true),
			Data:         res,
		})
	}

	return nil
}

// GetWalkRouteData gets routing data via WalkRoute for debugging
func (s *ApiService) GetWalkRouteData(_ context.Context, _ *emptypb.Empty) (*resourceV1.ListApiResponse, error) {
	if s.routeWalker == nil {
		return nil, adminV1.ErrorInternalServerError("router walker is nil")
	}

	resp := &resourceV1.ListApiResponse{
		Items: []*resourceV1.Api{},
	}
	var count uint32 = 0
	if err := s.routeWalker.WalkRoute(func(info RouteInfo) error {
		//log.Infof("Path[%s] Method[%s]", info.Path, info.Method)
		// ApiService defines the data structure.

		// NewApiService creates a new instance.

		// RegisterRouteWalker implements the RegisterRouteWalker method.

		// List implements the List method.

		// Get implements the Get method.

		// Create implements the Create method.

		// Update implements the Update method.

		// Delete implements the Delete method.

		// SyncApis implements the SyncApis method.

		count++
		resp.Items = append(resp.Items, &resourceV1.Api{
			Id:     trans.Ptr(count),
			Path:   trans.Ptr(info.Path),
			Method: trans.Ptr(info.Method),
			Status: trans.Ptr(resourceV1.Api_ON),
		})
		return nil
	}); err != nil {
		s.log.Errorf("failed to walk route: %v", err)
		return nil, adminV1.ErrorInternalServerError("failed to walk route")
	}
	resp.Total = uint64(count)

	return resp, nil
}
