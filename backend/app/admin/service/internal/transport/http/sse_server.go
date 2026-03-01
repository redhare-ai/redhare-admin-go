package httptransport

import (
	"redhare-admin/pkg/bootstrap"
	conf "redhare-admin/pkg/conf/v1"
	sseServer "redhare-admin/pkg/transport/sse"
)

// NewSseServer creates a new SSE server.
func NewSseServer(ctx *bootstrap.Context) *sseServer.Server {
	cfg := ctx.GetConfig()

	if cfg == nil || cfg.Server == nil || cfg.Server.Sse == nil {
		return nil
	}

	l := ctx.NewLoggerHelper("sse-server/admin-service")
	srv := buildSseServer(cfg.Server.Sse,
		sseServer.WithSubscriberFunction(func(streamID sseServer.StreamID, _ *sseServer.Subscriber) {
			l.Infof("subscriber [%s] connected", streamID)
		}),
	)

	return srv
}

func buildSseServer(cfg *conf.Server_SSE, extras ...sseServer.ServerOption) *sseServer.Server {
	opts := make([]sseServer.ServerOption, 0, 10)
	if cfg == nil {
		return sseServer.NewServer(extras...)
	}

	if cfg.GetNetwork() != "" {
		opts = append(opts, sseServer.WithNetwork(cfg.GetNetwork()))
	}
	if cfg.GetAddr() != "" {
		opts = append(opts, sseServer.WithAddress(cfg.GetAddr()))
	}
	if cfg.GetPath() != "" {
		opts = append(opts, sseServer.WithPath(cfg.GetPath()))
	}
	if cfg.GetCodec() != "" {
		opts = append(opts, sseServer.WithCodec(cfg.GetCodec()))
	}
	if cfg.GetTimeout() != nil {
		opts = append(opts, sseServer.WithTimeout(cfg.GetTimeout().AsDuration()))
	}
	if cfg.GetEventTtl() != nil {
		opts = append(opts, sseServer.WithEventTTL(cfg.GetEventTtl().AsDuration()))
	}
	opts = append(opts,
		sseServer.WithAutoStream(cfg.GetAutoStream()),
		sseServer.WithAutoReply(cfg.GetAutoReply()),
		sseServer.WithSplitData(cfg.GetSplitData()),
		sseServer.WithEncodeBase64(cfg.GetEncodeBase64()),
	)
	if len(extras) > 0 {
		opts = append(opts, extras...)
	}
	return sseServer.NewServer(opts...)
}
