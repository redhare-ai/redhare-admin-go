package httptransport

// health.go — Health check and readiness probe endpoints.

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// registerHealthRoutes adds /health and /ready endpoints for k8s probes.
// These are unauthenticated so load balancers and orchestrators can reach them.
func registerHealthRoutes(engine *gin.Engine) {
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	engine.GET("/ready", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ready",
		})
	})
}
