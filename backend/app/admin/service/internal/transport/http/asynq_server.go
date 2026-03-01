package httptransport

import (
	"time"

	"google.golang.org/protobuf/types/known/emptypb"
	"redhare-admin/pkg/applog"

	"redhare-admin/pkg/bootstrap"
	conf "redhare-admin/pkg/conf/v1"
	asynqServer "redhare-admin/pkg/transport/asynq"

	"redhare-admin/app/admin/service/internal/service"

	appViewer "redhare-admin/pkg/entgo/viewer"
	"redhare-admin/pkg/task"
)

// NewAsynqServer creates a new asynq server.
func NewAsynqServer(ctx *bootstrap.Context, taskService *service.TaskService) (*asynqServer.Server, error) {
	cfg := ctx.GetConfig()

	if cfg == nil || cfg.Server == nil || cfg.Server.Asynq == nil {
		return nil, nil
	}

	srv := buildAsynqServer(cfg.Server.Asynq)
	taskService.RegisterTaskScheduler(srv)

	var err error

	//
	if err = asynqServer.RegisterSubscriber(srv, task.BackupTaskType, taskService.AsyncBackup); err != nil {
		log.Error(err)
		return nil, err
	}

	//
	if _, err = taskService.StartAllTask(appViewer.NewSystemViewerContext(ctx.Context()), &emptypb.Empty{}); err != nil {
		log.Error(err)
		return nil, err
	}

	return srv, nil
}

func buildAsynqServer(cfg *conf.Server_Asynq) *asynqServer.Server {
	if cfg == nil {
		return asynqServer.NewServer()
	}

	opts := make([]asynqServer.ServerOption, 0, 16)
	if cfg.GetCodec() != "" {
		opts = append(opts, asynqServer.WithCodec(cfg.GetCodec()))
	}
	if cfg.GetUri() != "" {
		opts = append(opts, asynqServer.WithRedisURI(cfg.GetUri()))
	} else if cfg.GetEndpoint() != "" {
		opts = append(opts, asynqServer.WithRedisAddress(cfg.GetEndpoint()))
	}
	if cfg.GetPassword() != "" {
		opts = append(opts, asynqServer.WithRedisPassword(cfg.GetPassword()))
	}
	if cfg.GetDb() != 0 {
		opts = append(opts, asynqServer.WithRedisDB(int(cfg.GetDb())))
	}
	if cfg.GetPoolSize() != 0 {
		opts = append(opts, asynqServer.WithRedisPoolSize(int(cfg.GetPoolSize())))
	}
	if cfg.GetLocation() != "" {
		opts = append(opts, asynqServer.WithLocation(cfg.GetLocation()))
	}
	if cfg.GetConcurrency() != 0 {
		opts = append(opts, asynqServer.WithConcurrency(int(cfg.GetConcurrency())))
	}
	if cfg.GetGroupMaxSize() != 0 {
		opts = append(opts, asynqServer.WithGroupMaxSize(int(cfg.GetGroupMaxSize())))
	}
	if queues := cfg.GetQueues(); len(queues) > 0 {
		mapped := make(map[string]int, len(queues))
		for k, v := range queues {
			mapped[k] = int(v)
		}
		opts = append(opts, asynqServer.WithQueues(mapped))
	}

	if d := cfg.GetShutdownTimeout(); d != nil {
		opts = append(opts, asynqServer.WithShutdownTimeout(d.AsDuration()))
	}
	if d := cfg.GetDialTimeout(); d != nil {
		opts = append(opts, asynqServer.WithDialTimeout(d.AsDuration()))
	}
	if d := cfg.GetReadTimeout(); d != nil {
		opts = append(opts, asynqServer.WithReadTimeout(d.AsDuration()))
	}
	if d := cfg.GetWriteTimeout(); d != nil {
		opts = append(opts, asynqServer.WithWriteTimeout(d.AsDuration()))
	}
	if d := cfg.GetHealthCheckInterval(); d != nil {
		opts = append(opts, asynqServer.WithHealthCheckInterval(d.AsDuration()))
	}
	if d := cfg.GetDelayedTaskCheckInterval(); d != nil {
		opts = append(opts, asynqServer.WithDelayedTaskCheckInterval(d.AsDuration()))
	}
	if d := cfg.GetGroupMaxDelay(); d != nil {
		opts = append(opts, asynqServer.WithGroupMaxDelay(d.AsDuration()))
	}
	if d := cfg.GetGroupGracePeriod(); d != nil {
		opts = append(opts, asynqServer.WithGroupGracePeriod(d.AsDuration()))
	}

	opts = append(opts, asynqServer.WithGracefullyShutdown(cfg.GetEnableGracefullyShutdown()))

	// Prevent accidental zero timeout when config accidentally sets a negative value.
	opts = append(opts, asynqServer.WithShutdownTimeout(maxDuration(cfg.GetShutdownTimeout(), 10*time.Second)))

	return asynqServer.NewServer(opts...)
}

func maxDuration(d interface{ AsDuration() time.Duration }, fallback time.Duration) time.Duration {
	if d == nil {
		return fallback
	}
	v := d.AsDuration()
	if v <= 0 {
		return fallback
	}
	return v
}
