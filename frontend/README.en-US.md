# Redhare Frontend

An enterprise-level admin page built on Vue 3 + Vben Admin + Ant Design Vue.

## 🚀 Quick Local Development

**Environment Requirements**: Node.js (>= 18), pnpm

```bash
# 1. If you are using corepack (Node.js's built-in package manager), enable it first:
# corepack enable

# 2. Install all frontend dependencies
pnpm install

# 3. Start local development server!
pnpm dev
```

After starting, the terminal will print the local access address (e.g., `http://localhost:5555`). Open it in your browser to preview.

## 📦 Build for Production

When development is complete and you are ready to publish to the server:

```bash
# Compile and package the project to the dist directory
pnpm build
```

## 🔧 Advanced Development Tools

- **Code Style Checking (ESLint)**

  ```bash
  npx eslint --inspect-config
  ```

- **IDE Productivity Tips (WebStorm/IntelliJ)** If you use WebStorm, we recommend binding your format shortcut (e.g., `Ctrl+Alt+L` / `Cmd+Option+L`) to the **ESlint fix** action to ensure consistent code styling across the team.

## 💡 API Environment Notes

During local frontend development (`pnpm dev`), a cross-origin proxy is generally configured to proxy network requests to the local backend service. Please ensure the [Backend Service](../backend/README.en-US.md) is already running.

- Backend auto-generated local docs: [http://localhost:7788/docs/](http://localhost:7788/docs/)
- Remote API design & Mock service: [Apifox Documentation Library](https://apifox.com/apidoc/shared-fd4db0fc-f515-4423-85e5-59ad9aaa6a1a)
