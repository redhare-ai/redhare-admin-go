# Redhare Backend

A highly efficient Go backend module developed based on the Gin microservice architecture.

## 🚀 Quick Start

### Plan A: Docker Immersive Development Mode (Highly Recommended ⭐)

This is the BEST way to run the service **without** configuring complex Go environments and database connections on your local machine.

```bash
# Run this in the backend directory
make compose-dev-up
```

**Why recommend this?**
1. **One-click startup**: Automatically starts `PostgreSQL`, `Redis`, and the `Go API Server`.
2. **Hot-reload source code**: Code is directly mounted into the container. When you modify any `.go` file, the service automatically recompiles and refreshes without manually restarting the container.

*To stop all services:* `make compose-dev-down`

---

### Plan B: Run Manually Locally

If you prefer a native local development experience, ensure you have `Golang 1.22+` and the relevant dependency libraries/databases configured locally.

```bash
# 1. Start necessary underlying middleware (Database, Redis, etc.)
./script/docker_compose_install_depends.sh

# 2. Install and initialize dependencies
make init

# 3. Run the Go service
go run ./app/admin/service/cmd/server
```

## 📡 API Documentation & Debugging

Once the service starts successfully, it listens on port `7788` by default. You can view the auto-generated API documentation directly in your browser:

- **Swagger UI Debugging**: [http://localhost:7788/docs/](http://localhost:7788/docs/)
- **OpenAPI Specification**: [http://localhost:7788/docs/openapi.yaml](http://localhost:7788/docs/openapi.yaml)

## 🏗 Core Directory Quick Look

```text
app/admin/service/
  ├── cmd/server/       # Main application entry and Wire dependency injection
  └── internal/
      ├── module/       # HTTP Routes and Handlers (divided by business modules, e.g., auth, user, rbac)
      ├── transport/    # HTTP core assembly, middleware, interactors
      ├── service/      # Core business logic implementation layer
      └── data/         # Database ORM (Ent) data access layer
```
