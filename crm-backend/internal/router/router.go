package router

import (
	"github.com/gin-gonic/gin"

	"crm-backend/internal/handler"
)

func SetupRouter(h *handler.CustomerHandler) *gin.Engine {
	r := gin.Default()

	// CORS
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	api := r.Group("/api")
	{
		api.POST("/customers", h.Create)
		api.GET("/customers", h.List)
		api.GET("/customers/:id", h.Get)
		api.PUT("/customers/:id", h.Update)
		api.DELETE("/customers/:id", h.Delete)
	}

	return r
}
