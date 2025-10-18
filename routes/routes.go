package routes

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, db *sql.DB) {
	api := r.Group("/api")

	RegisterUserRoutes(api, db)
}
