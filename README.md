# Redhare Admin | 赤兔管理系统

> **追求如赤兔般迅捷，让开发如风般自由。**

Redhare Admin 是一款基于 Golang (Gin) 和 Vue 3 的全栈后台管理系统，提供了开箱即用的企业级中后台解决方案。

## 🚀 极速本地运行 (Quick Start)

只需要两步，即可在本地启动完整的全栈系统：

### 1. 启动后端集群 (推荐使用 Docker)

确保您本地已安装 [Docker](https://www.docker.com/)。

```bash
# 进入后端目录
cd backend

# 使用 docker-compose 一键拉起数据库、Redis 以及后端 API 服务
make compose-dev-up
```
*注：该命令会自动挂载源码目录，当您修改 `.go` 代码时，服务会自动热重载，无需手动重启。*

### 2. 启动前端页面

确保本地已安装 [Node.js](https://nodejs.org/) 和 [pnpm](https://pnpm.io/)。

```bash
# 新开一个终端，进入前端目录
cd frontend

# 安装前端依赖
pnpm install

# 启动本地开发服务器
pnpm dev
```
启动成功后，根据控制台输出的地址（通常为 `http://localhost:5555`）即可在浏览器中访问系统。

---

## 📚 详细文档

如果您想了解更多技术细节或手动启动各个组件，请查阅相关组件的说明：

- [👉 后端详细开发指南](./backend/README.md)
- [� 前端详细开发指南](./frontend/README.md)

## �🛠 技术栈概览

- **后端**: Golang 1.22+、Gin、Ent、Wire、PostgreSQL、Redis
- **前端**: Vue 3、TypeScript、Vben Admin、Ant Design Vue

## 🤝 致谢

本项目是在 [GoWind Admin](https://github.com/yanglinbo/go-wind-admin) 的优秀基础上进行的二次开发与重构，优化了核心架构并更新了品牌视觉，感谢原作者的无私开源。
