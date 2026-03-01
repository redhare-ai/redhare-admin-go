package httptransport

import (
	"bytes"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/encoding/protojson"

	storageV1 "redhare-admin/api/gen/go/storage/service/v1"
	"redhare-admin/app/admin/service/internal/service"
	"redhare-admin/app/admin/service/internal/transport/httpx"
)

func registerNativeTransferRoutes(
	engine *gin.Engine,
	fileTransferService *service.FileTransferService,
	middlewares ...gin.HandlerFunc,
) {
	if engine == nil || fileTransferService == nil || len(middlewares) == 0 {
		return
	}

	api := engine.Group("/admin/v1")
	api.Use(middlewares...)

	api.POST("/file/upload", func(c *gin.Context) {
		handleUploadFile(c, fileTransferService)
	})
	api.PUT("/file/upload", func(c *gin.Context) {
		handleUploadFile(c, fileTransferService)
	})

	api.GET("/file/download", func(c *gin.Context) {
		handleDownloadFile(c, fileTransferService)
	})

	api.POST("/ueditor", func(c *gin.Context) {
		handleUEditorUpload(c, fileTransferService)
	})
	api.PUT("/ueditor", func(c *gin.Context) {
		handleUEditorUpload(c, fileTransferService)
	})
}

func handleUploadFile(c *gin.Context, svc *service.FileTransferService) {
	if c == nil || svc == nil {
		return
	}

	req := &storageV1.UploadFileRequest{}

	file, header, err := c.Request.FormFile("file")
	if err == nil {
		defer file.Close()

		fileData, readErr := io.ReadAll(file)
		if readErr != nil {
			httpx.WriteProtoError(c, readErr)
			return
		}
		req.Source = &storageV1.UploadFileRequest_File{File: fileData}

		sourceFileName := c.Request.FormValue("sourceFileName")
		if sourceFileName != "" {
			req.SourceFileName = trans.Ptr(sourceFileName)
		} else {
			req.SourceFileName = trans.Ptr(header.Filename)
		}

		mime := c.Request.FormValue("mime")
		if mime != "" {
			req.Mime = trans.Ptr(mime)
		} else {
			req.Mime = trans.Ptr(header.Header.Get("Content-Type"))
		}

		size := c.Request.FormValue("size")
		if size != "" {
			n, parseErr := strconv.ParseInt(size, 10, 64)
			if parseErr == nil {
				req.Size = trans.Ptr(n)
			}
		} else {
			req.Size = trans.Ptr(header.Size)
		}

		storageObject := c.Request.FormValue("storageObject")
		if storageObject != "" {
			req.StorageObject = &storageV1.StorageObject{}
			if unmarshalErr := protojson.Unmarshal([]byte(storageObject), req.StorageObject); unmarshalErr != nil {
				httpx.WriteProtoError(c, unmarshalErr)
				return
			}
		}
	} else {
		if bindErr := httpx.BindProtoRequest(c, req); bindErr != nil {
			httpx.WriteProtoError(c, bindErr)
			return
		}
	}

	resp, callErr := svc.UploadFile(c.Request.Context(), req)
	if callErr != nil {
		httpx.WriteProtoError(c, callErr)
		return
	}

	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}

func handleDownloadFile(c *gin.Context, svc *service.FileTransferService) {
	if c == nil || svc == nil {
		return
	}

	req := &storageV1.DownloadFileRequest{}
	if err := httpx.BindProtoRequest(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}

	resp, err := svc.DownloadFile(c.Request.Context(), req)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}

	data := resp.GetFile()
	if len(data) == 0 {
		httpx.WriteProtoResponse(c, http.StatusOK, resp)
		return
	}

	mime := resp.GetMime()
	if mime == "" {
		mime = "application/octet-stream"
	}
	c.Header("Content-Type", mime)

	filename := resp.GetSourceFileName()
	if filename == "" {
		filename = "file"
	}

	disposition := req.GetDisposition()
	if disposition == "" {
		disposition = "attachment; filename=\"" + filename + "\""
	}
	c.Header("Content-Disposition", disposition)
	c.Header("Accept-Ranges", "bytes")

	reader := bytes.NewReader(data)
	total := int64(len(data))

	rangeHeader := c.GetHeader("Range")
	if strings.HasPrefix(rangeHeader, "bytes=") {
		r := strings.TrimPrefix(rangeHeader, "bytes=")
		parts := strings.SplitN(r, "-", 2)
		if len(parts) != 2 {
			c.String(http.StatusBadRequest, "invalid Range header")
			return
		}

		start, errStart := strconv.ParseInt(parts[0], 10, 64)
		if errStart != nil || start < 0 {
			c.String(http.StatusBadRequest, "invalid Range start")
			return
		}

		var end int64
		if parts[1] == "" {
			end = total - 1
		} else {
			end, errStart = strconv.ParseInt(parts[1], 10, 64)
			if errStart != nil || end < start {
				c.String(http.StatusBadRequest, "invalid Range end")
				return
			}
		}

		if start >= total {
			c.String(http.StatusRequestedRangeNotSatisfiable, "requested range not satisfiable")
			return
		}
		if end >= total {
			end = total - 1
		}

		length := end - start + 1
		c.Header("Content-Range", "bytes "+strconv.FormatInt(start, 10)+"-"+strconv.FormatInt(end, 10)+"/"+strconv.FormatInt(total, 10))
		c.Header("Content-Length", strconv.FormatInt(length, 10))
		c.Status(http.StatusPartialContent)

		if _, err = reader.Seek(start, io.SeekStart); err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		if _, err = io.CopyN(c.Writer, reader, length); err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		return
	}

	c.Header("Content-Length", strconv.FormatInt(total, 10))
	c.Status(http.StatusOK)
	if _, err = io.Copy(c.Writer, reader); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
}

func handleUEditorUpload(c *gin.Context, svc *service.FileTransferService) {
	if c == nil || svc == nil {
		return
	}

	req := &storageV1.UEditorUploadRequest{}

	file, header, err := c.Request.FormFile("file")
	if err == nil {
		defer file.Close()

		fileData, readErr := io.ReadAll(file)
		if readErr != nil {
			httpx.WriteProtoError(c, readErr)
			return
		}
		req.SourceFileName = trans.Ptr(header.Filename)
		req.Mime = trans.Ptr(header.Header.Get("Content-Type"))
		req.File = fileData
	}

	if err = httpx.BindProtoRequest(c, req); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}

	resp, err := svc.UEditorUploadFile(c.Request.Context(), req)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}

	httpx.WriteProtoResponse(c, http.StatusOK, resp)
}
