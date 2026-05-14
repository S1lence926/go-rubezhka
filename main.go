package main

import (
    "fmt"

    "go-rubezhka-2/database"
    "go-rubezhka-2/routes"

    "github.com/gin-gonic/gin"
)

func main() {
    database.Connect()
    database.CreateTables()
    database.SeedUsers()

    r := gin.Default()

    routes.SetupRoutes(r)

    fmt.Println("🚀 Сервер запущен на http://localhost:8080")
    r.Run(":8080")
}