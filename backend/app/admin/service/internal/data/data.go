package data

import (
	"github.com/redis/go-redis/v9"
	"github.com/tx7do/go-utils/password"

	"redhare-admin/pkg/bootstrap"

	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"

	"redhare-admin/pkg/oss"
)

// NewClientType creates a new instance.
func NewClientType() authenticationV1.ClientType {
	return authenticationV1.ClientType_admin
}

// NewRedisClient CreateRedis
// NewClientType creates a new instance.

func NewRedisClient(ctx *bootstrap.Context) (*redis.Client, func(), error) {
	l := ctx.NewLoggerHelper("redis/data/admin-service")
	opts := &redis.Options{
		Network: "tcp",
		Addr:    "127.0.0.1:6379",
	}

	cfg := ctx.GetConfig()
	if cfg != nil && cfg.Data != nil && cfg.Data.Redis != nil {
		redisCfg := cfg.Data.Redis
		if redisCfg.GetNetwork() != "" {
			opts.Network = redisCfg.GetNetwork()
		}
		if redisCfg.GetAddr() != "" {
			opts.Addr = redisCfg.GetAddr()
		}
		opts.Password = redisCfg.GetPassword()
		opts.DB = int(redisCfg.GetDb())
		if redisCfg.GetDialTimeout() != nil {
			opts.DialTimeout = redisCfg.GetDialTimeout().AsDuration()
		}
		if redisCfg.GetReadTimeout() != nil {
			opts.ReadTimeout = redisCfg.GetReadTimeout().AsDuration()
		}
		if redisCfg.GetWriteTimeout() != nil {
			opts.WriteTimeout = redisCfg.GetWriteTimeout().AsDuration()
		}
	}

	cli := redis.NewClient(opts)

	return cli, func() {
		if err := cli.Close(); err != nil {
			l.Error(err)
		}
	}, nil
}

// NewMinIoClient creates a new instance.
func NewMinIoClient(ctx *bootstrap.Context) *oss.MinIOClient {
	return oss.NewMinIoClient(ctx.GetConfig(), ctx.GetLogger())
}

// NewPasswordCrypto creates a new instance.
func NewPasswordCrypto() password.Crypto {
	crypto, err := password.CreateCrypto("bcrypt")
	if err != nil {
		panic(err)
	}
	return crypto
}
