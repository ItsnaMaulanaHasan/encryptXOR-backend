package routes

import (
	"ocbc-backend/internal/handlers"
	"ocbc-backend/internal/services"

	"github.com/gin-gonic/gin"
)

func SetUpRoutes(r *gin.Engine) {
	encryptService := services.NewEncryptService()

	encryptHandler := handlers.NewEncryptHandler(encryptService)

	api := r.Group("/api/v1")
	{
		api.POST("/encrypt", encryptHandler.Encrypt)
	}
}
