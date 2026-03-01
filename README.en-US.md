# Redhare Admin | Redhare Admin System

> **Pursue speed like the Red Hare, make development as free as the wind.**

Redhare Admin is a full-stack admin system based on Golang (Gin) and Vue 3, providing an out-of-the-box enterprise-level solution for backend management.

**English** | [中文](./README.md)

## 🚀 Quick Start

With just two steps, you can start the complete full-stack system locally:

### 1. Start the Backend Cluster (Docker recommended)

Ensure you have [Docker](https://www.docker.com/) installed locally.

```bash
# Enter backend directory
cd backend

# Use docker-compose to spin up Database, Redis, and Backend API service in one click
make compose-dev-up
```
*Note: This command automatically mounts the source code directory. When you modify `.go` code, the service will hot-reload automatically without needing a manual restart.*

### 2. Start the Frontend Application

Ensure you have [Node.js](https://nodejs.org/) and [pnpm](https://pnpm.io/) installed locally.

```bash
# Open a new terminal and enter the frontend directory
cd frontend

# Install frontend dependencies
pnpm install

# Start the local development server
pnpm dev
```
Once started successfully, you can access the system in your browser at the address printed in the console (usually `http://localhost:5555`).

---

## 📚 Detailed Documentation

If you want to learn more technical details or manually start individual components, please refer to their respective documentation:

- [👉 Backend Development Guide](./backend/README.en-US.md)
- [👉 Frontend Development Guide](./frontend/README.en-US.md)

## 🛠 Tech Stack Overview

- **Backend**: Golang 1.22+, Gin, Ent, Wire, PostgreSQL, Redis
- **Frontend**: Vue 3, TypeScript, Vben Admin, Ant Design Vue

## 🤝 Acknowledgements

This project is a secondary development and refactoring based on the excellent [GoWind Admin](https://github.com/yanglinbo/go-wind-admin), optimizing core architecture and updating brand visuals. Thanks to the original author for their selfless open-source contribution.
