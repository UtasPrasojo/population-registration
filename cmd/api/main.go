package main

import (
	_ "population-registration-be/docs"
	"population-registration-be/internal/database"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           Contoh API Golang
// @version         1.0
// @description     Ini adalah server dokumentasi API.
// @host            localhost:8080
// @BasePath        /api/v1
func main() {
	r := gin.Default()

	database.ConnectDB()
	database.MigrateDB() // Route untuk Swagger UI
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.Run(":8080")
}
