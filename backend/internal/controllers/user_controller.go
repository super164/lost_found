package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"lost-found-server/internal/app"
	"lost-found-server/internal/models"
)

type UserController struct {
	App *app.App
}

func (h *UserController) GetPublic(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad_request"})
		return
	}
	var u models.User
	if err := h.App.DB.Select("id", "username").First(&u, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "not_found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": u.ID, "username": u.Username})
}

