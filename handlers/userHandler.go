package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	helper "github.com/ThePratikSah/goapi/helpers"
	"github.com/ThePratikSah/goapi/models"
	"github.com/ThePratikSah/goapi/utils"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	DB *sql.DB
}

func (h *UserHandler) GetUsers(c *gin.Context) {
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil || limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	users, err := helper.GetUsers(h.DB, limit)
	if err != nil {
		utils.RespondError(c, http.StatusInternalServerError, err.Error())
		return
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
