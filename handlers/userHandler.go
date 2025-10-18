package handlers

import (
	"database/sql"
	"net/http"

	"github.com/ThePratikSah/goapi/models"
	"github.com/ThePratikSah/goapi/utils"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	DB *sql.DB
}

func (h *UserHandler) GetUsers(c *gin.Context) {
	// TODO: we'll focus on skip and limit later
	rows, err := h.DB.Query("SELECT * FROM users")
	if err != nil {
		utils.RespondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var users []models.User

	for rows.Next() {
		var u models.User

		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			utils.RespondError(c, http.StatusInternalServerError, err.Error())
			return
		}
		users = append(users, u)
	}

	utils.RespondJSON(c, http.StatusOK, users)
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var u models.User
	if err := c.ShouldBindJSON(&u); err != nil {
		utils.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	res, err := h.DB.Exec("INSERT INTO users (name, email) VALUES (?, ?)", u.Name, u.Email)
	if err != nil {
		utils.RespondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	id, _ := res.LastInsertId()
	u.ID = id
	utils.RespondJSON(c, http.StatusCreated, u)
}
