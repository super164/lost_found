package controllers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"lost-found-server/internal/app"
	"lost-found-server/internal/middleware"
	"lost-found-server/internal/models"
)

type AuthController struct {
	App *app.App
}

type registerReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
	SID      string `json:"sid"`
}

func (h *AuthController) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad_request"})
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.SID = strings.TrimSpace(req.SID)
	if req.Username == "" || req.Password == "" || req.SID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "missing_fields"})
		return
	}

	var count int64
	if err := h.App.DB.Model(&models.User{}).Where("username = ?", req.Username).Count(&count).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
		return
	}
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{"message": "username_exists"})
		return
	}

	hash, err := app.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
		return
	}

	u := models.User{
		Username:     req.Username,
		PasswordHash: hash,
		Role:         "user",
		SID:          req.SID,
		Disabled:     false,
		TokenVersion: 0,
	}
	if err := h.App.DB.Create(&u).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

type loginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthController) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad_request"})
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" || req.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "missing_fields"})
		return
	}

	var u models.User
	if err := h.App.DB.Where("username = ?", req.Username).First(&u).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "invalid_credentials"})
		return
	}
	if u.Disabled {
		c.JSON(http.StatusForbidden, gin.H{"message": "account_disabled", "reason": "disabled"})
		return
	}
	if !app.CheckPassword(u.PasswordHash, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "invalid_credentials"})
		return
	}

	token, err := h.App.SignToken(&u)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user":  gin.H{"id": u.ID, "username": u.Username, "role": u.Role, "sid": u.SID},
	})
}

func (h *AuthController) Me(c *gin.Context) {
	u := middleware.CurrentUser(c)
	if u == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": u.ID, "username": u.Username, "role": u.Role, "sid": u.SID})
}

