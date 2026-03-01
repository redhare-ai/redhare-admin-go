# Redhare 后端 (Backend)

基于 Gin 微服务架构开发的高效 Go 后端模块。

## 🚀 快速启动

### 方案 A：Docker 沉浸开发模式（极度推荐 ⭐）

这是一种**不需要**你在本地电脑上配置复杂 Go 环境变量和数据库连接的最佳方式。

```bash
# 在 backend 目录下执行
make compose-dev-up
```

**为什么推荐它？**
1. **一键拉起**：自动启动 `PostgreSQL`, `Redis` 以及 `Go API Server`。
2. **源码热重载**：代码直接挂载进容器，当你修改任何 `.go` 文件时，服务会自动重新编译并刷新，无需手动重启容器。

*停止所有服务：* `make compose-dev-down`

---

### 方案 B：本地手动运行

如果你更喜欢原生的本地开发体验，请确保本地已配置好 `Golang 1.22+` 以及相关依赖库数据库。

```bash
# 1. 启动必须的底层中间件 (数据库, Redis 等)
./script/docker_compose_install_depends.sh

# 2. 安装并初始化依赖
make init

# 3. 运行 Go 服务
go run ./app/admin/service/cmd/server
```

## 📡 API 文档与调试

服务启动成功后，默认监听 `7788` 端口。你可以在浏览器直接查看自动生成的接口文档：

- **Swagger UI 调试**: [http://localhost:7788/docs/](http://localhost:7788/docs/)
- **OpenAPI 规范**: [http://localhost:7788/docs/openapi.yaml](http://localhost:7788/docs/openapi.yaml)

## 🏗 核心目录速览

```text
app/admin/service/
  ├── cmd/server/       # 应用主入口与 Wire 依赖注入
  └── internal/
      ├── module/       # HTTP 路由与 Handler (按业务模块划分，例如 auth, user, rbac)
      ├── transport/    # HTTP 底层装配、中间件拦截器
      ├── service/      # 核心业务逻辑实现层
      └── data/         # 数据库 ORM (Ent) 数据访问层
```
