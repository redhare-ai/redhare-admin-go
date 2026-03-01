package httptransport

import (
	"strings"

	kerrors "redhare-admin/pkg/apperrors"

	"github.com/gin-gonic/gin"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"google.golang.org/protobuf/types/known/emptypb"

	dictV1 "redhare-admin/api/gen/go/dict/service/v1"
	storageV1 "redhare-admin/api/gen/go/storage/service/v1"
	taskV1 "redhare-admin/api/gen/go/task/service/v1"
	"redhare-admin/app/admin/service/internal/service"
	"redhare-admin/app/admin/service/internal/transport/httpx"
)

func registerNativeOpsRoutes(
	engine *gin.Engine,
	dictTypeService *service.DictTypeService,
	dictEntryService *service.DictEntryService,
	languageService *service.LanguageService,
	taskService *service.TaskService,
	fileService *service.FileService,
	middlewares ...gin.HandlerFunc,
) {
	if engine == nil || len(middlewares) == 0 {
		return
	}

	api := engine.Group("/admin/v1")
	api.Use(middlewares...)

	registerNativeDictTypeRoutes(api, dictTypeService)
	registerNativeDictEntryRoutes(api, dictEntryService)
	registerNativeLanguageRoutes(api, languageService)
	registerNativeTaskRoutes(api, taskService)
	registerNativeFileRoutes(api, fileService)
}

func registerNativeDictTypeRoutes(api *gin.RouterGroup, svc *service.DictTypeService) {
	if api == nil || svc == nil {
		return
	}

	api.GET("/dict/types", httpx.ProtoHandler(
		func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
		svc.List,
	))
	api.GET("/dict/types/code/:code", httpx.ProtoHandler(
		func() *dictV1.GetDictTypeRequest { return &dictV1.GetDictTypeRequest{} },
		svc.Get,
		httpx.WithPathVars(),
	))
	api.GET("/dict/types/:id", httpx.ProtoHandler(
		func() *dictV1.GetDictTypeRequest { return &dictV1.GetDictTypeRequest{} },
		svc.Get,
		httpx.WithPathVars(),
	))
	api.POST("/dict/types", httpx.ProtoHandler(
		func() *dictV1.CreateDictTypeRequest { return &dictV1.CreateDictTypeRequest{} },
		svc.Create,
	))
	api.PUT("/dict/types/:id", httpx.ProtoHandler(
		func() *dictV1.UpdateDictTypeRequest { return &dictV1.UpdateDictTypeRequest{} },
		svc.Update,
		httpx.WithPathVars(),
	))
	api.DELETE("/dict/types", httpx.ProtoHandler(
		func() *dictV1.DeleteDictTypeRequest { return &dictV1.DeleteDictTypeRequest{} },
		svc.Delete,
	))
}

func registerNativeDictEntryRoutes(api *gin.RouterGroup, svc *service.DictEntryService) {
	if api == nil || svc == nil {
		return
	}

	api.GET("/dict/entries", httpx.ProtoHandler(
		func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
		svc.List,
	))
	api.POST("/dict/entries", httpx.ProtoHandler(
		func() *dictV1.CreateDictEntryRequest { return &dictV1.CreateDictEntryRequest{} },
		svc.Create,
	))
	api.PUT("/dict/entries/:id", httpx.ProtoHandler(
		func() *dictV1.UpdateDictEntryRequest { return &dictV1.UpdateDictEntryRequest{} },
		svc.Update,
		httpx.WithPathVars(),
	))
	api.DELETE("/dict/entries", httpx.ProtoHandler(
		func() *dictV1.DeleteDictEntryRequest { return &dictV1.DeleteDictEntryRequest{} },
		svc.Delete,
	))
}

func registerNativeLanguageRoutes(api *gin.RouterGroup, svc *service.LanguageService) {
	if api == nil || svc == nil {
		return
	}

	api.GET("/dict/langs", httpx.ProtoHandler(
		func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
		svc.List,
	))
	api.GET("/dict/langs/:id", httpx.ProtoHandler(
		func() *dictV1.GetLanguageRequest { return &dictV1.GetLanguageRequest{} },
		svc.Get,
		httpx.WithPathVars(),
	))
	api.POST("/dict/langs", httpx.ProtoHandler(
		func() *dictV1.CreateLanguageRequest { return &dictV1.CreateLanguageRequest{} },
		svc.Create,
	))
	api.PUT("/dict/langs/:id", httpx.ProtoHandler(
		func() *dictV1.UpdateLanguageRequest { return &dictV1.UpdateLanguageRequest{} },
		svc.Update,
		httpx.WithPathVars(),
	))
	api.DELETE("/dict/langs", httpx.ProtoHandler(
		func() *dictV1.DeleteLanguageRequest { return &dictV1.DeleteLanguageRequest{} },
		svc.Delete,
	))
	api.POST("/dict/langs/batch", httpx.ProtoHandler(
		func() *dictV1.BatchCreateLanguagesRequest { return &dictV1.BatchCreateLanguagesRequest{} },
		svc.BatchCreate,
	))
}

func registerNativeTaskRoutes(api *gin.RouterGroup, svc *service.TaskService) {
	if api == nil || svc == nil {
		return
	}

	api.GET("/tasks", httpx.ProtoHandler(
		func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
		svc.List,
	))
	api.GET("/tasks/type-name/:type_name", httpx.ProtoHandler(
		func() *taskV1.GetTaskRequest { return &taskV1.GetTaskRequest{} },
		svc.Get,
		httpx.WithPathVars(),
	))
	api.GET("/tasks/:id", httpx.ProtoHandler(
		func() *taskV1.GetTaskRequest { return &taskV1.GetTaskRequest{} },
		svc.Get,
		httpx.WithPathVars(),
	))
	api.POST("/tasks", httpx.ProtoHandler(
		func() *taskV1.CreateTaskRequest { return &taskV1.CreateTaskRequest{} },
		svc.Create,
	))
	api.PUT("/tasks/:id", httpx.ProtoHandler(
		func() *taskV1.UpdateTaskRequest { return &taskV1.UpdateTaskRequest{} },
		svc.Update,
		httpx.WithPathVars(),
	))
	api.DELETE("/tasks/:id", httpx.ProtoHandler(
		func() *taskV1.DeleteTaskRequest { return &taskV1.DeleteTaskRequest{} },
		svc.Delete,
		httpx.WithPathVars(),
	))
	api.GET("/tasks:type-names", httpx.ProtoHandler(
		func() *emptypb.Empty { return &emptypb.Empty{} },
		svc.ListTaskTypeName,
	))

	api.POST("/tasks:action", func(c *gin.Context) {
		action := strings.TrimPrefix(c.Param("action"), ":")
		switch action {
		case "restart":
			httpx.ProtoHandler(
				func() *emptypb.Empty { return &emptypb.Empty{} },
				svc.RestartAllTask,
			)(c)
		case "start":
			httpx.ProtoHandler(
				func() *emptypb.Empty { return &emptypb.Empty{} },
				svc.StartAllTask,
			)(c)
		case "stop":
			httpx.ProtoHandler(
				func() *emptypb.Empty { return &emptypb.Empty{} },
				svc.StopAllTask,
			)(c)
		case "control":
			httpx.ProtoHandler(
				func() *taskV1.ControlTaskRequest { return &taskV1.ControlTaskRequest{} },
				svc.ControlTask,
			)(c)
		default:
			httpx.WriteProtoError(c, kerrors.NotFound("NOT_FOUND", "not found"))
		}
	})
}

func registerNativeFileRoutes(api *gin.RouterGroup, svc *service.FileService) {
	if api == nil || svc == nil {
		return
	}

	api.GET("/files", httpx.ProtoHandler(
		func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
		svc.List,
	))
	api.GET("/files/:id", httpx.ProtoHandler(
		func() *storageV1.GetFileRequest { return &storageV1.GetFileRequest{} },
		svc.Get,
		httpx.WithPathVars(),
	))
	api.POST("/files", httpx.ProtoHandler(
		func() *storageV1.CreateFileRequest { return &storageV1.CreateFileRequest{} },
		svc.Create,
	))
	api.PUT("/files/:id", httpx.ProtoHandler(
		func() *storageV1.UpdateFileRequest { return &storageV1.UpdateFileRequest{} },
		svc.Update,
		httpx.WithPathVars(),
	))
	api.DELETE("/files/:id", httpx.ProtoHandler(
		func() *storageV1.DeleteFileRequest { return &storageV1.DeleteFileRequest{} },
		svc.Delete,
		httpx.WithPathVars(),
	))
}
