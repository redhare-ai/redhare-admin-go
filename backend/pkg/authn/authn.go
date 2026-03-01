package authn

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	ClaimFieldSubject        = "sub"
	ClaimFieldIssuedAt       = "iat"
	ClaimFieldExpirationTime = "exp"
	ClaimFieldJwtID          = "jti"
)

// AuthClaims defines the data structure.
type AuthClaims map[string]any

// Authenticator defines the interface requirements.
type Authenticator interface {
	AuthenticateToken(token string) (*AuthClaims, error)
	CreateIdentity(claims AuthClaims) (string, error)
}

// JWTAuthenticator defines the data structure.
type JWTAuthenticator struct {
	key    []byte
	method jwt.SigningMethod
}

// NewJWTAuthenticator creates a new instance.
func NewJWTAuthenticator(key []byte, method string) (*JWTAuthenticator, error) {
	if len(key) == 0 {
		return nil, errors.New("jwt key is empty")
	}
	if strings.TrimSpace(method) == "" {
		method = jwt.SigningMethodHS256.Alg()
	}
	m := jwt.GetSigningMethod(method)
	if m == nil {
		return nil, fmt.Errorf("unsupported signing method: %s", method)
	}
	return &JWTAuthenticator{key: key, method: m}, nil
}

// AuthenticateToken implements the AuthenticateToken method.
func (a *JWTAuthenticator) AuthenticateToken(token string) (*AuthClaims, error) {
	if a == nil {
		return nil, errors.New("authenticator is nil")
	}
	claims := jwt.MapClaims{}
	t, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		if t.Method == nil || t.Method.Alg() != a.method.Alg() {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return a.key, nil
	}, jwt.WithLeeway(60*time.Second))
	if err != nil {
		return nil, err
	}
	if !t.Valid {
		return nil, errors.New("token is invalid")
	}

	result := AuthClaims{}
	for k, v := range claims {
		result[k] = v
	}
	return &result, nil
}

// CreateIdentity implements the CreateIdentity method.
func (a *JWTAuthenticator) CreateIdentity(claims AuthClaims) (string, error) {
	if a == nil {
		return "", errors.New("authenticator is nil")
	}
	m := jwt.MapClaims{}
	for k, v := range claims {
		m[k] = v
	}
	token := jwt.NewWithClaims(a.method, m)
	return token.SignedString(a.key)
}

func (c *AuthClaims) get(key string) (any, bool) {
	if c == nil {
		return nil, false
	}
	v, ok := (*c)[key]
	return v, ok
}

// GetSubject implements the GetSubject method.
func (c *AuthClaims) GetSubject() (string, error) {
	return c.GetString(ClaimFieldSubject)
}

// GetJwtID implements the GetJwtID method.
func (c *AuthClaims) GetJwtID() (string, error) {
	return c.GetString(ClaimFieldJwtID)
}

// GetString implements the GetString method.
func (c *AuthClaims) GetString(key string) (string, error) {
	v, ok := c.get(key)
	if !ok || v == nil {
		return "", nil
	}
	s, ok := v.(string)
	if ok {
		return s, nil
	}
	return fmt.Sprint(v), nil
}

// GetStrings implements the GetStrings method.
func (c *AuthClaims) GetStrings(key string) ([]string, error) {
	v, ok := c.get(key)
	if !ok || v == nil {
		return nil, nil
	}
	switch vv := v.(type) {
	case []string:
		return vv, nil
	case []any:
		result := make([]string, 0, len(vv))
		for _, item := range vv {
			result = append(result, fmt.Sprint(item))
		}
		return result, nil
	default:
		return nil, fmt.Errorf("invalid string list claim: %s", key)
	}
}

// GetUint32 implements the GetUint32 method.
func (c *AuthClaims) GetUint32(key string) (uint32, error) {
	v, ok := c.get(key)
	if !ok || v == nil {
		return 0, nil
	}
	switch vv := v.(type) {
	case uint32:
		return vv, nil
	case uint64:
		return uint32(vv), nil
	case int:
		return uint32(vv), nil
	case int64:
		return uint32(vv), nil
	case float64:
		return uint32(vv), nil
	case float32:
		return uint32(vv), nil
	case string:
		n, err := strconv.ParseUint(vv, 10, 32)
		if err != nil {
			return 0, err
		}
		return uint32(n), nil
	default:
		return 0, fmt.Errorf("invalid uint32 claim: %s", key)
	}
}

// GetExpirationTime implements the GetExpirationTime method.
func (c *AuthClaims) GetExpirationTime() (*jwt.NumericDate, error) {
	return c.getNumericDate(ClaimFieldExpirationTime)
}

// GetNotBefore implements the GetNotBefore method.
func (c *AuthClaims) GetNotBefore() (*jwt.NumericDate, error) {
	return c.getNumericDate("nbf")
}

func (c *AuthClaims) getNumericDate(key string) (*jwt.NumericDate, error) {
	v, ok := c.get(key)
	if !ok || v == nil {
		return nil, nil
	}
	switch vv := v.(type) {
	case *jwt.NumericDate:
		return vv, nil
	case jwt.NumericDate:
		return &vv, nil
	case int64:
		return jwt.NewNumericDate(time.Unix(vv, 0)), nil
	case uint64:
		return jwt.NewNumericDate(time.Unix(int64(vv), 0)), nil
	case int:
		return jwt.NewNumericDate(time.Unix(int64(vv), 0)), nil
	case float64:
		return jwt.NewNumericDate(time.Unix(int64(vv), 0)), nil
	case float32:
		return jwt.NewNumericDate(time.Unix(int64(vv), 0)), nil
	case string:
		n, err := strconv.ParseInt(vv, 10, 64)
		if err != nil {
			return nil, err
		}
		return jwt.NewNumericDate(time.Unix(n, 0)), nil
	default:
		return nil, fmt.Errorf("invalid numeric date claim: %s", key)
	}
}
