package main

import (
	"net/http"
	"ocbc-backend/internal/middlewares"
	"ocbc-backend/internal/routes"
	standard "ocbc-backend/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	r := gin.Default()
	r.Use(middlewares.CorsMiddleware())

	r.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, standard.Response{
			Success: true,
			Message: "Backend is running well",
		})
	})

	routes.SetUpRoutes(r)

	r.Run(":8000")
}
