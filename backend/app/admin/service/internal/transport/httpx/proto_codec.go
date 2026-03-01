package httpx

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"strings"

	errors "redhare-admin/pkg/apperrors"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

const (
	RequestIDHeader     = "X-Request-Id"
	RequestIDContextKey = "request_id"
)

var (
	protoJSONMarshal = protojson.MarshalOptions{
		// Keep proto field names (snake_case) to match generated frontend clients.
		UseProtoNames:   true,
		EmitUnpopulated: true,
	}
	protoJSONUnmarshal = protojson.UnmarshalOptions{
		DiscardUnknown: true,
	}
)

// BindProtoRequest provides functionality for BindProtoRequest.
func BindProtoRequest(c *gin.Context, msg proto.Message) error {
	if c == nil || msg == nil {
		return errors.BadRequest("BAD_REQUEST", "request is nil")
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return errors.BadRequest("BAD_REQUEST", err.Error())
	}

	trimmedBody := bytes.TrimSpace(body)
	// Treat JSON null as empty body for routes that only rely on path/query params.
	if len(trimmedBody) > 0 && !bytes.Equal(trimmedBody, []byte("null")) {
		if err = protoJSONUnmarshal.Unmarshal(trimmedBody, msg); err != nil {
			return errors.BadRequest("BAD_REQUEST", err.Error())
		}
	}

	// Normalize query params: add snake_case aliases for camelCase keys.
	// The protobuf-generated Go structs have JSON tags in snake_case (e.g. "page_size"),
	// but the generated frontend client sends camelCase query params (e.g. "pageSize").
	// MapFormWithTag uses the JSON tag to match, so we need to provide both forms.
	normalizedQuery := normalizeQueryParams(c.Request.URL.Query())
	if err = binding.MapFormWithTag(msg, normalizedQuery, "json"); err != nil {
		return errors.BadRequest("BAD_REQUEST", err.Error())
	}

	if shouldValidateOnBodyBind(c) {
		if err = ValidateProtoMessage(msg); err != nil {
			return err
		}
	}

	return nil
}

// normalizeQueryParams adds snake_case versions of camelCase query params
// so that MapFormWithTag can match against protobuf JSON tags which use snake_case.
func normalizeQueryParams(query url.Values) url.Values {
	normalized := make(url.Values, len(query)*2)
	for key, values := range query {
		normalized[key] = values
		snakeKey := camelToSnake(key)
		if snakeKey != key {
			// Only add snake_case alias if it doesn't already exist
			if _, exists := query[snakeKey]; !exists {
				normalized[snakeKey] = values
			}
		}
	}
	return normalized
}

// camelToSnake converts a camelCase string to snake_case.
func camelToSnake(s string) string {
	var result []byte
	for i, c := range s {
		if c >= 'A' && c <= 'Z' {
			if i > 0 {
				result = append(result, '_')
			}
			result = append(result, byte(c+'a'-'A'))
		} else {
			result = append(result, byte(c))
		}
	}
	return string(result)
}

// BindProtoVars provides functionality for BindProtoVars.
func BindProtoVars(c *gin.Context, msg proto.Message) error {
	if c == nil || msg == nil {
		return errors.BadRequest("BAD_REQUEST", "request is nil")
	}

	vars := make(url.Values, len(c.Params))
	for _, p := range c.Params {
		vars[p.Key] = []string{p.Value}
	}
	if err := binding.MapFormWithTag(msg, vars, "json"); err != nil {
		return errors.BadRequest("BAD_REQUEST", err.Error())
	}
	return ValidateProtoMessage(msg)
}

// WriteProtoResponse provides functionality for WriteProtoResponse.
func WriteProtoResponse(c *gin.Context, statusCode int, msg proto.Message) {
	if c == nil {
		return
	}
	if statusCode <= 0 {
		statusCode = http.StatusOK
	}
	if msg == nil {
		c.Status(statusCode)
		return
	}

	b, err := protoJSONMarshal.Marshal(msg)
	if err != nil {
		WriteProtoError(c, err)
		return
	}

	c.Data(statusCode, "application/json; charset=utf-8", b)
}

// WriteProtoError provides functionality for WriteProtoError.
func WriteProtoError(c *gin.Context, err error) {
	if c == nil {
		return
	}

	se := errors.FromError(err)
	if se == nil {
		se = errors.New(http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "internal server error")
	}

	statusCode := int(se.Code)
	if statusCode < 100 || statusCode > 599 {
		statusCode = http.StatusInternalServerError
	}

	metadata := cloneMetadata(se.Metadata)
	if requestID := strings.TrimSpace(c.GetString(RequestIDContextKey)); requestID != "" {
		if metadata == nil {
			metadata = map[string]string{}
		}
		metadata["request_id"] = requestID
		c.Header(RequestIDHeader, requestID)
	}

	c.JSON(statusCode, map[string]any{
		"code":     se.Code,
		"reason":   se.Reason,
		"message":  se.Message,
		"metadata": metadata,
	})
}

type protoValidateAll interface {
	ValidateAll() error
}

type protoValidate interface {
	Validate() error
}

// ValidateProtoMessage runs protoc-gen-validate checks when the message supports it.
// BindProtoRequest provides functionality for BindProtoRequest.

// BindProtoVars provides functionality for BindProtoVars.

// WriteProtoResponse provides functionality for WriteProtoResponse.

// WriteProtoError provides functionality for WriteProtoError.

func ValidateProtoMessage(msg proto.Message) error {
	if msg == nil {
		return errors.BadRequest("BAD_REQUEST", "request is nil")
	}

	if validator, ok := any(msg).(protoValidateAll); ok {
		if err := validator.ValidateAll(); err != nil {
			return errors.BadRequest("BAD_REQUEST", err.Error())
		}
		return nil
	}
	if validator, ok := any(msg).(protoValidate); ok {
		if err := validator.Validate(); err != nil {
			return errors.BadRequest("BAD_REQUEST", err.Error())
		}
	}
	return nil
}

func shouldValidateOnBodyBind(c *gin.Context) bool {
	if c == nil {
		return true
	}
	fullPath := strings.TrimSpace(c.FullPath())
	if fullPath == "" {
		return true
	}
	return !strings.Contains(fullPath, ":")
}

func cloneMetadata(src map[string]string) map[string]string {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}
