package main

import (
	"go-crud/controller"
	"go-crud/database"
	"go-crud/middleware"

	"github.com/gin-gonic/gin"

	// "github.com/swaggo/gin-swagger"
	// "github.com/swaggo/files"
	// "go-crud/docs"
	"go-crud/config"
)

// func authCheck(next http.Handler){

// }


func main() {
	database.InitDB()

	router := gin.Default()

	v1 := router.Group("/api/v1")
	{
		users := v1.Group("")
		{
			users.POST("", controllers.CreateUser)
			users.POST("/login",controllers.LoginUser )
			users.GET(":id",middleware.AuthCheck(), controllers.GetUserByHashID)
			users.PATCH(":id",middleware.AuthCheck(), controllers.UpdateUser)
			users.DELETE(":id",middleware.AuthCheck(), controllers.DeleteUser)
		}
	}

	
	// docs.SwaggerInfo.Title = "Swagger Example API"
	// docs.SwaggerInfo.Description = "This is a sample server CRUD server."
	// docs.SwaggerInfo.Version = "1.0"
	// docs.SwaggerInfo.Host = "http://localhost:8080"
	// docs.SwaggerInfo.BasePath = "/users"
	// docs.SwaggerInfo.Schemes = []string{"http", "https"}

	// router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	config.LoadConfig()
	
    port := config.Config.String("server.port")

	router.Run(":"+port)
}
