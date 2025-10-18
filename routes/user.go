package routes

import (
	"database/sql"

	"github.com/ThePratikSah/goapi/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(rg *gin.RouterGroup, db *sql.DB) {
	userHandler := handlers.UserHandler{
		DB: db,
	}

	users := rg.Group("/users")
	users.GET("", userHandler.GetUsers)
	users.POST("", userHandler.CreateUser)
}
