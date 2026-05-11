package controllers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"lost-found-server/internal/app"
	"lost-found-server/internal/models"
	"gorm.io/gorm"
)

type AdminController struct {
	App *app.App
}

func (h *AdminController) ListUsers(c *gin.Context) {
	var users []models.User
	if err := h.App.DB.Order("id asc").Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
		return
	}
	out := make([]gin.H, 0, len(users))
	for _, u := range users {
		out = append(out, gin.H{
			"id":       u.ID,
			"username": u.Username,
			"sid":      u.SID,
			"role":     u.Role,
			"disabled": u.Disabled,
		})
	}
	c.JSON(http.StatusOK, out)
}

type adminCreateUserReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
	SID      string `json:"sid"`
	Role     string `json:"role"`
}

func (h *AdminController) CreateUser(c *gin.Context) {
	var req adminCreateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad_request"})
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Password = strings.TrimSpace(req.Password)
	req.SID = strings.TrimSpace(req.SID)
	req.Role = strings.TrimSpace(req.Role)
	if req.Username == "" || req.Password == "" || req.SID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "missing_fields"})
		return
	}
	if req.Role == "" {
		req.Role = "user"
	}
	if req.Role != "user" && req.Role != "admin" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad_role"})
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
		Role:         req.Role,
		SID:          req.SID,
		Disabled:     false,
		TokenVersion: 0,
	}
	if err := h.App.DB.Create(&u).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": u.ID})
}

type adminUpdateUserReq struct {
	Disabled      *bool   `json:"disabled"`
	Role          *string `json:"role"`
	ResetPassword *bool   `json:"resetPassword"`
	NewPassword   *string `json:"newPassword"`
}

func (h *AdminController) UpdateUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad_request"})
		return
	}
	var u models.User
	if err := h.App.DB.First(&u, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "not_found"})
		return
	}
	var req adminUpdateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad_request"})
		return
	}

	updates := map[string]any{}
	tokenBump := false

	if req.Disabled != nil {
		if u.Username == "admin" && *req.Disabled {
			c.JSON(http.StatusBadRequest, gin.H{"message": "cannot_disable_admin"})
			return
		}
		updates["disabled"] = *req.Disabled
		if *req.Disabled {
			tokenBump = true
		}
	}
	if req.Role != nil {
		r := strings.TrimSpace(*req.Role)
		if r != "user" && r != "admin" {
			c.JSON(http.StatusBadRequest, gin.H{"message": "bad_role"})
			return
		}
		if u.Username == "admin" && r != "admin" {
			c.JSON(http.StatusBadRequest, gin.H{"message": "cannot_change_admin_role"})
			return
		}
		updates["role"] = r
		tokenBump = true
	}
	if req.ResetPassword != nil && *req.ResetPassword {
		hh, err := app.HashPassword("123456")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
			return
		}
		updates["password_hash"] = hh
		tokenBump = true
	}
	if req.NewPassword != nil {
		pw := strings.TrimSpace(*req.NewPassword)
		if pw == "" {
			c.JSON(http.StatusBadRequest, gin.H{"message": "bad_password"})
			return
		}
		hh, err := app.HashPassword(pw)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
			return
		}
		updates["password_hash"] = hh
		tokenBump = true
	}

	if tokenBump {
		updates["token_version"] = u.TokenVersion + 1
	}

	if len(updates) == 0 {
		c.JSON(http.StatusOK, gin.H{"ok": true})
		return
	}
	if err := h.App.DB.Model(&u).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AdminController) DeleteUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad_request"})
		return
	}
	var u models.User
	if err := h.App.DB.First(&u, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "not_found"})
		return
	}
	if u.Username == "admin" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "cannot_delete_admin"})
		return
	}

	if err := h.App.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("author_id = ?", u.ID).Delete(&models.Post{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&u).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AdminController) ListPosts(c *gin.Context) {
	var posts []models.Post
	tx := h.App.DB.Model(&models.Post{}).Preload("Author").Order("id desc")
	if err := tx.Find(&posts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
		return
	}
	out := make([]gin.H, 0, len(posts))
	for _, p := range posts {
		out = append(out, gin.H{
			"id":       p.ID,
			"title":    p.Title,
			"type":     p.Type,
			"desc":     p.Desc,
			"contact":  p.Contact,
			"time":     p.Time,
			"author":   p.Author.Username,
			"authorId": p.AuthorID,
		})
	}
	c.JSON(http.StatusOK, out)
}

