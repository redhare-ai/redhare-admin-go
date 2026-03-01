package data

import (
	"context"

	"time"

	"entgo.io/ent/dialect/sql"
	"redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"

	"redhare-admin/app/admin/service/internal/data/ent"
	"redhare-admin/app/admin/service/internal/data/ent/api"
	"redhare-admin/app/admin/service/internal/data/ent/predicate"

	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"

	resourceV1 "redhare-admin/api/gen/go/resource/service/v1"
)

// ApiRepo defines the data structure.
type ApiRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	mapper         *mapper.CopierMapper[resourceV1.Api, ent.Api]
	scopeConverter *mapper.EnumTypeConverter[resourceV1.Api_Scope, api.Scope]

	repository *entCrud.Repository[
		ent.APIQuery, ent.APISelect,
		ent.APICreate, ent.APICreateBulk,
		ent.APIUpdate, ent.APIUpdateOne,
		ent.APIDelete,
		predicate.Api,
		resourceV1.Api, ent.Api,
	]
}

// NewApiRepo creates a new instance.
func NewApiRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) ApiRepository {
	repo := &ApiRepo{
		log:       ctx.NewLoggerHelper("api/repo/admin-service"),
		entClient: entClient,
		mapper:    mapper.NewCopierMapper[resourceV1.Api, ent.Api](),
		scopeConverter: mapper.NewEnumTypeConverter[resourceV1.Api_Scope, api.Scope](
			resourceV1.Api_Scope_name, resourceV1.Api_Scope_value,
		),
	}

	repo.init()

	return repo
}

func (r *ApiRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.APIQuery, ent.APISelect,
		ent.APICreate, ent.APICreateBulk,
		ent.APIUpdate, ent.APIUpdateOne,
		ent.APIDelete,
		predicate.Api,
		resourceV1.Api, ent.Api,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())

	r.mapper.AppendConverters(r.scopeConverter.NewConverterPair())
}

// Count implements the Count method.
func (r *ApiRepo) Count(ctx context.Context, req *paginationV1.PagingRequest) (*resourceV1.CountApiResponse, error) {
	if req == nil {
		req = &paginationV1.PagingRequest{}
	}

	builder := r.entClient.Client().Api.Query()

	whereSelectors, _, err := r.repository.BuildListSelectorWithPaging(builder, req)
	if err != nil {
		r.log.Errorf("build api list selector failed: %s", err.Error())
		return nil, resourceV1.ErrorBadRequest("invalid query parameter")
	}
	if len(whereSelectors) != 0 {
		builder.Modify(whereSelectors...)
	}

	count, err := builder.Count(ctx)
	if err != nil {
		r.log.Errorf("query api count failed: %s", err.Error())
		return nil, resourceV1.ErrorInternalServerError("query api count failed")
	}

	return &resourceV1.CountApiResponse{
		Count: uint64(count),
	}, nil
}

// List implements the List method.
func (r *ApiRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*resourceV1.ListApiResponse, error) {
	if req == nil {
		return nil, resourceV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Api.Query()

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &resourceV1.ListApiResponse{Total: 0, Items: nil}, nil
	}

	return &resourceV1.ListApiResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

// IsExist implements the IsExist method.
func (r *ApiRepo) IsExist(ctx context.Context, id uint32) (bool, error) {
	exist, err := r.entClient.Client().Api.Query().
		Where(api.IDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf("query exist failed: %s", err.Error())
		return false, resourceV1.ErrorInternalServerError("query exist failed")
	}
	return exist, nil
}

// Get implements the Get method.
func (r *ApiRepo) Get(ctx context.Context, req *resourceV1.GetApiRequest) (*resourceV1.Api, error) {
	if req == nil {
		return nil, resourceV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Api.Query()

	var whereCond []func(s *sql.Selector)
	switch req.QueryBy.(type) {
	default:
	case *resourceV1.GetApiRequest_Id:
		whereCond = append(whereCond, api.IDEQ(req.GetId()))
	}

	dto, err := r.repository.Get(ctx, builder, req.GetViewMask(), whereCond...)
	if err != nil {
		return nil, err
	}

	return dto, err
}

// GetApiByEndpoint Get/FetchAPI
func (r *ApiRepo) GetApiByEndpoint(ctx context.Context, path, method string) (*resourceV1.Api, error) {
	if path == "" || method == "" {
		return nil, resourceV1.ErrorBadRequest("invalid parameter")
	}

	entity, err := r.entClient.Client().Api.Query().
		Where(
			api.PathEQ(path),
			api.MethodEQ(method),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, resourceV1.ErrorNotFound("api not found")
		}

		r.log.Errorf("query one data failed: %s", err.Error())

		return nil, resourceV1.ErrorInternalServerError("query data failed")
	}

	return r.mapper.ToDTO(entity), nil
}

// GetApiByIDs IDGet/FetchAPI
func (r *ApiRepo) GetApiByIDs(ctx context.Context, ids []uint32) ([]*resourceV1.Api, error) {
	if len(ids) == 0 {
		return nil, resourceV1.ErrorBadRequest("invalid parameter")
	}

	entities, err := r.entClient.Client().Api.Query().
		Where(
			api.IDIn(ids...),
		).
		All(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, resourceV1.ErrorNotFound("api not found")
		}

		r.log.Errorf("query one data failed: %s", err.Error())

		return nil, resourceV1.ErrorInternalServerError("query data failed")
	}

	dtos := make([]*resourceV1.Api, 0, len(entities))
	for _, entity := range entities {
		dto := r.mapper.ToDTO(entity)
		dtos = append(dtos, dto)
	}

	return dtos, nil
}

// Create implements the Create method.
func (r *ApiRepo) Create(ctx context.Context, req *resourceV1.CreateApiRequest) error {
	if req == nil || req.Data == nil {
		return resourceV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.newApiCreate(req.Data)

	if err := builder.Exec(ctx); err != nil {
		r.log.Errorf("insert api failed: %s", err.Error())
		return resourceV1.ErrorInternalServerError("insert api failed")
	}

	return nil
}

func (r *ApiRepo) newApiCreate(api *resourceV1.Api) *ent.APICreate {
	builder := r.entClient.Client().Api.Create().
		SetNillableDescription(api.Description).
		SetNillableModule(api.Module).
		SetNillableModuleDescription(api.ModuleDescription).
		SetNillableOperation(api.Operation).
		SetNillablePath(api.Path).
		SetNillableMethod(api.Method).
		SetNillableScope(r.scopeConverter.ToEntity(api.Scope)).
		SetNillableCreatedBy(api.CreatedBy).
		SetCreatedAt(time.Now())

	if api.Id != nil {
		builder.SetID(api.GetId())
	}

	return builder
}

// BatchCreate implements the BatchCreate method.
func (r *ApiRepo) BatchCreate(ctx context.Context, apis []*resourceV1.Api) error {
	if len(apis) == 0 {
		return nil
	}

	bulk := make([]*ent.APICreate, 0, len(apis))
	for _, dto := range apis {
		builder := r.newApiCreate(dto)
		bulk = append(bulk, builder)
	}

	bulkBuilder := r.entClient.Client().Api.CreateBulk(bulk...)

	if err := bulkBuilder.Exec(ctx); err != nil {
		r.log.Errorf("batch insert apis failed: %s", err.Error())
		return resourceV1.ErrorInternalServerError("batch insert apis failed")
	}

	return nil
}

// Update implements the Update method.
func (r *ApiRepo) Update(ctx context.Context, req *resourceV1.UpdateApiRequest) error {
	if req == nil || req.Data == nil {
		return resourceV1.ErrorBadRequest("invalid parameter")
	}

	// Create
	if req.GetAllowMissing() {
		exist, err := r.IsExist(ctx, req.GetId())
		if err != nil {
			return err
		}
		if !exist {
			createReq := &resourceV1.CreateApiRequest{Data: req.Data}
			createReq.Data.CreatedBy = createReq.Data.UpdatedBy
			createReq.Data.UpdatedBy = nil
			return r.Create(ctx, createReq)
		}
	}

	builder := r.entClient.Client().Debug().Api.Update()
	err := r.repository.UpdateX(ctx, builder, req.Data, req.GetUpdateMask(),
		func(dto *resourceV1.Api) {
			builder.
				SetNillableDescription(req.Data.Description).
				SetNillableModule(req.Data.Module).
				SetNillableModuleDescription(req.Data.ModuleDescription).
				SetNillableOperation(req.Data.Operation).
				SetNillablePath(req.Data.Path).
				SetNillableMethod(req.Data.Method).
				SetNillableScope(r.scopeConverter.ToEntity(req.Data.Scope)).
				SetNillableUpdatedBy(req.Data.UpdatedBy).
				SetUpdatedAt(time.Now())
		},
		func(s *sql.Selector) {
			s.Where(sql.EQ(api.FieldID, req.GetId()))
		},
	)

	return err
}

// Delete implements the Delete method.
func (r *ApiRepo) Delete(ctx context.Context, req *resourceV1.DeleteApiRequest) error {
	if req == nil {
		return resourceV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Debug().Api.Delete()

	_, err := r.repository.Delete(ctx, builder, func(s *sql.Selector) {
		s.Where(sql.EQ(api.FieldID, req.GetId()))
	})
	if err != nil {
		r.log.Errorf("delete api failed: %s", err.Error())
		return resourceV1.ErrorInternalServerError("delete api failed")
	}

	return nil
}

// Truncate Clear
// ApiRepo defines the data structure.

// NewApiRepo creates a new instance.

// Count implements the Count method.

// List implements the List method.

// IsExist implements the IsExist method.

// Get implements the Get method.

// Create implements the Create method.

// BatchCreate implements the BatchCreate method.

// Update implements the Update method.

// Delete implements the Delete method.

func (r *ApiRepo) Truncate(ctx context.Context) error {
	if _, err := r.entClient.Client().Api.Delete().Exec(ctx); err != nil {
		r.log.Errorf("failed to truncate apis table: %s", err.Error())
		return resourceV1.ErrorInternalServerError("truncate failed")
	}
	return nil
}
