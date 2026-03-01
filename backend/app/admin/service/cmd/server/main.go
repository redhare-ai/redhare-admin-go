package main

import (
	"context"

	httptransport "redhare-admin/app/admin/service/internal/transport/http"
	"redhare-admin/pkg/appkernel"
	"redhare-admin/pkg/transport/asynq"
	"redhare-admin/pkg/transport/sse"

	"redhare-admin/pkg/bootstrap"
	conf "redhare-admin/pkg/conf/v1"

	appAuth "redhare-admin/pkg/middleware/auth"

	"redhare-admin/pkg/serviceid"
)

var version = "1.0.0"

// go build -ldflags "-X main.version=x.y.z"

func newApp(
	ctx *bootstrap.Context,
	accessTokenChecker appAuth.AccessTokenChecker,
	httpDeps *httptransport.ServerDeps,
	as *asynq.Server,
	ss *sse.Server,
) *appkernel.App {
	httpServer := httptransport.NewHTTPServer(
		ctx,
		accessTokenChecker,
		httpDeps,
	)
	if httpServer != nil {
		return bootstrap.NewApp(ctx, httpServer, as, ss)
	}

	return bootstrap.NewApp(ctx,
		as,
		ss,
	)
}

func runApp() error {
	ctx := bootstrap.NewContext(
		context.Background(),
		&conf.AppInfo{
			Project: serviceid.ProjectName,
			AppId:   serviceid.AdminService,
			Version: version,
		},
	)
	return bootstrap.RunApp(ctx, initApp)
}

func main() {
	if err := runApp(); err != nil {
		panic(err)
	}
}
