package service

import (
	"context"

	"redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"

	storageV1 "redhare-admin/api/gen/go/storage/service/v1"

	"redhare-admin/pkg/oss"
)

const (
	StateOK = "SUCCESS"
)

// UEditorService defines the data structure.
type UEditorService struct {
	log *log.Helper

	mc *oss.MinIOClient
}

// NewUEditorService creates a new instance.
func NewUEditorService(ctx *bootstrap.Context, mc *oss.MinIOClient) *UEditorService {
	return &UEditorService{
		log: ctx.NewLoggerHelper("ueditor/service/admin-service"),
		mc:  mc,
	}
}

// UEditorAPI implements the UEditorAPI method.
func (s *UEditorService) UEditorAPI(ctx context.Context, req *storageV1.UEditorRequest) (*storageV1.UEditorResponse, error) {
	//s.log.Infof("UEditorAPI [%s]", req.GetAction())

	switch req.GetAction() {
	default:
		fallthrough
	case storageV1.UEditorAction_config.String():
		return &storageV1.UEditorResponse{
			// //
			// ImageActionName:     trans.Ptr("uploadImage"),                          // actionName
			// ImageFieldName:      trans.Ptr("file"),                                 // Name
			// ImageMaxSize:        trans.Ptr(int64(2048000)),                         // ，B
			// ImageAllowFiles:     []string{".png", ".jpg", ".jpeg", ".gif", ".bmp"}, //
			// ImageCompressEnable: trans.Ptr(true),                                   // ,true
			// ImageCompressBorder: trans.Ptr(int64(1600)),                            //
			// ImageInsertAlign:    trans.Ptr("none"),                                 //
			// ImageUrlPrefix:      trans.Ptr(""),                                     ///
			// ImagePathFormat:     trans.Ptr(""),                                     // ,
			// //
			// ScrawlActionName:  trans.Ptr("uploadScrawl"), // actionName
			// ScrawlFieldName:   trans.Ptr("file"),         // Name
			// ScrawlPathFormat:  trans.Ptr(""),             //,
			// ScrawlMaxSize:     trans.Ptr(int64(2048000)), // ，B
			// ScrawlUrlPrefix:   trans.Ptr(""),             //
			//ScrawlInsertAlign: trans.Ptr("none"),         //
			// //
			// SnapscreenActionName:  trans.Ptr("uploadImage"), // actionName
			// SnapscreenPathFormat:  trans.Ptr(""),            // ,
			// SnapscreenUrlPrefix:   trans.Ptr(""),            //
			// SnapscreenInsertAlign: trans.Ptr("none"),        //
			// //
			//CatcherLocalDomain: []string{"127.0.0.1", "localhost", "img.baidu.com"},
			// CatcherActionName:  trans.Ptr("catchImage"),                           // actionName
			// CatcherFieldName:   trans.Ptr("file"),                                 // Name
			// CatcherPathFormat:  trans.Ptr(""),                                     // ,
			// CatcherUrlPrefix:   trans.Ptr(""),                                     //
			// CatcherMaxSize:     trans.Ptr(int64(2048000)),                         // ，B
			// CatcherAllowFiles:  []string{".png", ".jpg", ".jpeg", ".gif", ".bmp"}, //
			// //
			// VideoActionName: trans.Ptr("uploadVideo"),    // actionName
			// VideoFieldName:  trans.Ptr("file"),           // Name
			// VideoPathFormat: trans.Ptr(""),               // ,
			// VideoUrlPrefix:  trans.Ptr(""),               //
			// VideoMaxSize:    trans.Ptr(int64(102400000)), // ，B，100MB
			//VideoAllowFiles: []string{".flv", ".swf", ".mkv", ".avi", ".rm", ".rmvb", ".mpeg", ".mpg",
			// ".ogg", ".ogv", ".mov", ".wmv", ".mp4", ".webm", ".mp3", ".wav", ".mid"}, //
			// //
			//FileActionName: trans.Ptr("uploadFile"),
			//FileFieldName:  trans.Ptr("file"),
			//FilePathFormat: trans.Ptr(""),
			//FileUrlPrefix:  trans.Ptr(""),
			//FileMaxSize:    trans.Ptr(int64(51200000)),
			//FileAllowFiles: []string{".png", ".jpg", ".jpeg", ".gif", ".bmp",
			//	".flv", ".swf", ".mkv", ".avi", ".rm", ".rmvb", ".mpeg", ".mpg",
			//	".ogg", ".ogv", ".mov", ".wmv", ".mp4", ".webm", ".mp3", ".wav", ".mid",
			//	".rar", ".zip", ".tar", ".gz", ".7z", ".bz2", ".cab", ".iso",
			//	".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx", ".pdf", ".txt", ".md", ".xml"},
			// //
			//ImageManagerActionName:  trans.Ptr("listImage"),
			//ImageManagerListPath:    trans.Ptr(""),
			//ImageManagerListSize:    trans.Ptr(int64(20)),
			//ImageManagerUrlPrefix:   trans.Ptr(""),
			//ImageManagerInsertAlign: trans.Ptr("none"),
			//ImageManagerAllowFiles:  []string{".png", ".jpg", ".jpeg", ".gif", ".bmp"},
			// //
			//FileManagerActionName: trans.Ptr("listFile"),
			//FileManagerListPath:   trans.Ptr(""),
			//FileManagerUrlPrefix:  trans.Ptr(""),
			//FileManagerListSize:   trans.Ptr(int64(20)),
			//FileManagerAllowFiles: []string{".png", ".jpg", ".jpeg", ".gif", ".bmp",
			//	".flv", ".swf", ".mkv", ".avi", ".rm", ".rmvb", ".mpeg", ".mpg",
			//	".ogg", ".ogv", ".mov", ".wmv", ".mp4", ".webm", ".mp3", ".wav", ".mid",
			//	".rar", ".zip", ".tar", ".gz", ".7z", ".bz2", ".cab", ".iso",
			//	".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx", ".pdf", ".txt", ".md", ".xml"},
			// UEditorService defines the data structure.

			// NewUEditorService creates a new instance.

			// UEditorAPI implements the UEditorAPI method.

		}, nil

	case storageV1.UEditorAction_listFile.String():
		return s.mc.ListFileForUEditor(ctx, "files", "")

	case storageV1.UEditorAction_listImage.String():
		return s.mc.ListFileForUEditor(ctx, "images", "")
	}
}
