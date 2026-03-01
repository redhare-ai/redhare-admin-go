package httpx_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/types/known/emptypb"

	"redhare-admin/app/admin/service/internal/transport/httpx"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// TestProtoHandler_BasicCall provides functionality for TestProtoHandler_BasicCall.
func TestProtoHandler_BasicCall(t *testing.T) {
	called := false
	handler := httpx.ProtoHandler(
		func() *emptypb.Empty { return &emptypb.Empty{} },
		func(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error) {
			called = true
			return &emptypb.Empty{}, nil
		},
	)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test", nil)

	handler(c)

	assert.True(t, called, "service func should be called")
	assert.Equal(t, http.StatusOK, w.Code)
}

// TestProtoHandler_ServiceError provides functionality for TestProtoHandler_ServiceError.
func TestProtoHandler_ServiceError(t *testing.T) {
	handler := httpx.ProtoHandler(
		func() *emptypb.Empty { return &emptypb.Empty{} },
		func(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error) {
			return nil, assert.AnError
		},
	)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test", nil)

	handler(c)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// TestProtoHandler_InvalidBody provides functionality for TestProtoHandler_InvalidBody.
func TestProtoHandler_InvalidBody(t *testing.T) {
	handler := httpx.ProtoHandler(
		func() *emptypb.Empty { return &emptypb.Empty{} },
		func(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error) {
			t.Fatal("should not be called on bind error")
			return nil, nil
		},
	)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/test", strings.NewReader("{invalid"))

	handler(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// TestProtoHandler_WithStatusCode provides functionality for TestProtoHandler_WithStatusCode.
func TestProtoHandler_WithStatusCode(t *testing.T) {
	handler := httpx.ProtoHandler(
		func() *emptypb.Empty { return &emptypb.Empty{} },
		func(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error) {
			return &emptypb.Empty{}, nil
		},
		httpx.WithStatusCode(http.StatusCreated),
	)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/test", nil)

	handler(c)

	assert.Equal(t, http.StatusCreated, w.Code)
}
