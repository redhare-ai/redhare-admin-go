# Redhare 前端 (Frontend)

基于 Vue 3 + Vben Admin + Ant Design Vue 构建的企业级中后台页面。

## 🚀 快速本地开发

**环境要求**：Node.js (>= 18), pnpm

```bash
# 1. 如果你在使用 corepack (Node.js 自带的包管理工具管理器)，可先开启：
# corepack enable

# 2. 安装所有前端依赖
pnpm install

# 3. 启动本地开发服务！
pnpm dev
```

启动后终端会打印出本地访问地址（如 `http://localhost:5555`），打开浏览器即可预览。

## 📦 构建生产版本

当你开发完成准备发布到服务器时：

```bash
# 将项目打包编译至 dist 目录
pnpm build
```

## 🔧 进阶开发工具

- **代码规范检查 (ESLint)**

  ```bash
  npx eslint --inspect-config
  ```

- **IDE 生产力提示 (WebStorm/IntelliJ)** 如果你使用 WebStorm，建议将格式化快捷键（如 `Ctrl+Alt+L` / `Cmd+Option+L`）绑定到 **ESlint fix** 动作上，以保证团队代码风格统一。

## 💡 API 环境说明

前端在本地开发时 (`pnpm dev`)，一般配置了跨域代理，会将网络请求代理到本地的后端服务。请确保[后端服务](../backend/README.md)已经在运行。

- 后端自动生成的本地文档：[http://localhost:7788/docs/](http://localhost:7788/docs/)
- 远程 API设计与Mock 服务：[Apifox 文档库](https://apifox.com/apidoc/shared-fd4db0fc-f515-4423-85e5-59ad9aaa6a1a)
