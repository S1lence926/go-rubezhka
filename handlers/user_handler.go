package handlers

import (
    "net/http"

    "go-rubezhka-2/database"
    "go-rubezhka-2/models"

    "github.com/gin-gonic/gin"
)

func GetPing(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "message": "server is working",
    })
}

func GetUsers(c *gin.Context) {
    rows, err := database.DB.Query("SELECT id, name, email FROM users ORDER BY id")
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка запроса к БД"})
        return
    }
    defer rows.Close()

    var users []models.User

    for rows.Next() {
        var u models.User
        if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка чтения данных"})
            return
        }
        users = append(users, u)
    }

    c.JSON(http.StatusOK, users)
}