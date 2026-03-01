package oss

import (
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/tx7do/go-utils/trans"
	"redhare-admin/pkg/applog"

	storageV1 "redhare-admin/api/gen/go/storage/service/v1"

	conf "redhare-admin/pkg/conf/v1"
)

func createTestClient() *MinIOClient {
	return NewMinIoClient(&conf.Bootstrap{
		Oss: &conf.OSS{
			Minio: &conf.OSS_MinIO{
				Endpoint:     "127.0.0.1:9000",
				UploadHost:   "127.0.0.1:9000",
				DownloadHost: "127.0.0.1:9000",
				AccessKey:    "root",
				SecretKey:    "*Abcd123456",
			},
		},
	}, log.DefaultLogger)
}

func minioAvailable() bool {
	conn, err := net.DialTimeout("tcp", "127.0.0.1:9000", 500*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// TestMinIoClient provides functionality for TestMinIoClient.
func TestMinIoClient(t *testing.T) {
	if !minioAvailable() {
		t.Skip("minio not available on 127.0.0.1:9000")
	}

	cli := createTestClient()
	assert.NotNil(t, cli)

	resp, err := cli.GetUploadPresignedUrl(t.Context(), &storageV1.GetUploadPresignedUrlRequest{
		Method:        storageV1.GetUploadPresignedUrlRequest_Put,
		ContentType:   trans.String("image/jpeg"),
		BucketName:    trans.String("images"),
		FileDirectory: trans.String("20221010"),
	})
	assert.Nil(t, err)
	assert.NotNil(t, resp)
}

// TestListFile provides functionality for TestListFile.
func TestListFile(t *testing.T) {
	if !minioAvailable() {
		t.Skip("minio not available on 127.0.0.1:9000")
	}

	cli := createTestClient()
	assert.NotNil(t, cli)

	req := &storageV1.ListOssFileRequest{
		BucketName: trans.Ptr("users"),
		Folder:     trans.Ptr("1"),
		Recursive:  trans.Ptr(true),
	}
	files, err := cli.ListFile(t.Context(), req)
	assert.Nil(t, err)
	fmt.Println(files)
}

// TestDownloadFile provides functionality for TestDownloadFile.
func TestDownloadFile(t *testing.T) {
	if !minioAvailable() {
		t.Skip("minio not available on 127.0.0.1:9000")
	}

	cli := createTestClient()
	assert.NotNil(t, cli)

	objectName := fmt.Sprintf("test-download-%d.txt", time.Now().UnixNano())
	content := []byte("redhare-admin-minio-download-test")

	_, _, err := cli.UploadFile(t.Context(), "images", objectName, content)
	assert.Nil(t, err)
	defer func() {
		_ = cli.DeleteFile(t.Context(), "images", objectName)
	}()

	resp, err := cli.DownloadFile(t.Context(), &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{
				BucketName: trans.Ptr("images"),
				ObjectName: trans.Ptr(objectName),
			},
		},
		PreferPresignedUrl: trans.Ptr(false),
	})
	assert.Nil(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, content, resp.GetFile())
	assert.Equal(t, int64(len(content)), resp.GetSize())
}
