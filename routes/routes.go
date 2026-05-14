package routes

import (
    "go-rubezhka-2/handlers"
    "go-rubezhka-2/middleware"

    "github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
    r.Use(middleware.Logger())

    r.GET("/ping", handlers.GetPing)
    r.GET("/users", handlers.GetUsers)
}