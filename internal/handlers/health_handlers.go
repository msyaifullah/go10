package handlers

import (
	"database/sql"

	"loan-service/pkg/config"
	"loan-service/pkg/redis"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	db     *sql.DB
	redis  *redis.RedisClient
	config *config.Config
}

func NewHealthHandler(db *sql.DB, redis *redis.RedisClient, cfg *config.Config) *HealthHandler {
	return &HealthHandler{
		db:     db,
		redis:  redis,
		config: cfg,
	}
}

func (h *HealthHandler) Liveness(ctx *gin.Context) {
	ctx.JSON(200, gin.H{
		"status": "up",
	})
}

func (h *HealthHandler) Readiness(ctx *gin.Context) {
	overallStatus := "UP"
	components := make(map[string]interface{})

	// Basic DB readiness check
	if h.db != nil {
		if err := h.db.Ping(); err != nil {
			overallStatus = "DOWN"
			components["database"] = gin.H{"status": "DOWN", "details": gin.H{"error": err.Error()}}
		} else {
			components["database"] = gin.H{"status": "UP"}
		}
	}

	// Basic Redis readiness check
	if h.redis != nil {
		if err := h.redis.GetClient().Ping(ctx).Err(); err != nil {
			overallStatus = "DOWN"
			components["redis"] = gin.H{"status": "DOWN", "details": gin.H{"error": err.Error()}}
		} else {
			components["redis"] = gin.H{"status": "UP"}
		}
	}

	components["readinessState"] = gin.H{"status": "UP"}

	statusCode := 200
	if overallStatus == "DOWN" {
		statusCode = 503
	}

	ctx.JSON(statusCode, gin.H{
		"status":     overallStatus,
		"components": components,
	})
}

func (h *HealthHandler) Health(ctx *gin.Context) {
	ctx.JSON(200, gin.H{
		"status":      "healthy",
		"service":     h.config.App.Name,
		"environment": h.config.App.Environment,
	})
}
