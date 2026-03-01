//go:build wireinject
// +build wireinject

//go:generate go run github.com/google/wire/cmd/wire

// 本文件包含 Wire 的 provider 组合，仅用于运行 Wire 代码生成器。
// 构建标签 `wireinject` 确保此文件不会被常规的 `go build` 包含到最终二进制中。
// Wire 运行后会生成不带该标签的文件（例如 `wire_gen.go`），生成文件会被包含到最终构建中。
//
// This file holds Wire provider setup used only by the Wire code generator.
// The build tag `wireinject` ensures this file is excluded from normal `go build`/final binaries.
// The generated file (e.g. `wire_gen.go`) does not have this tag and will be included in the final build.

package main

import (
	"github.com/google/wire"

	"redhare-admin/pkg/appkernel"
	"redhare-admin/pkg/bootstrap"

	dataProviders "redhare-admin/app/admin/service/internal/data/providers"
	serviceProviders "redhare-admin/app/admin/service/internal/service/providers"
	transportProviders "redhare-admin/app/admin/service/internal/transport/http/providers"
)

// initApp 初始化应用的 Wire provider 入口。
// initApp initializes the Wire provider entry for the application.
//
// 参数 / Parameters:
//   - *bootstrap.Context: 引导上下文 / *bootstrap.Context: bootstrap context
//
// 返回 / Returns:
//   - *appkernel.App: 已构建的应用实例 / *appkernel.App: constructed application instance
//   - func(): 应用关闭时的清理函数 / func(): cleanup function to run on shutdown
//   - error: 构建过程中可能发生的错误 / error: possible construction error
func initApp(*bootstrap.Context) (*appkernel.App, func(), error) {
	panic(
		wire.Build(
			transportProviders.ProviderSet,
			serviceProviders.ProviderSet,
			dataProviders.ProviderSet,
			newApp,
		),
	)
}
