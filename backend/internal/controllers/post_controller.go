package controllers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"lost-found-server/internal/app"
	"lost-found-server/internal/middleware"
	"lost-found-server/internal/models"
)

type PostController struct {
	App *app.App
}

func (h *PostController) List(c *gin.Context) {
	u := middleware.CurrentUser(c)
	qType := strings.TrimSpace(c.Query("type"))
	q := strings.TrimSpace(c.Query("q"))
	mine := c.Query("mine") == "1" || c.Query("mine") == "true"

	tx := h.App.DB.Model(&models.Post{}).Preload("Author").Order("id desc")
	if qType != "" {
		tx = tx.Where("type = ?", qType)
	}
	if q != "" {
		like := "%" + q + "%"
		tx = tx.Where("title LIKE ? OR `desc` LIKE ?", like, like)
	}
	if mine && u != nil {
		tx = tx.Where("author_id = ?", u.ID)
	}

	var posts []models.Post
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

type createPostReq struct {
	Title   string `json:"title"`
	Type    string `json:"type"`
	Desc    string `json:"desc"`
	Contact string `json:"contact"`
}

func (h *PostController) Create(c *gin.Context) {
	u := middleware.CurrentUser(c)
	var req createPostReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad_request"})
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Type = strings.TrimSpace(req.Type)
	req.Desc = strings.TrimSpace(req.Desc)
	req.Contact = strings.TrimSpace(req.Contact)
	if req.Title == "" || req.Type == "" || req.Desc == "" || req.Contact == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "missing_fields"})
		return
	}
	now := time.Now().Format("2006-01-02")
	p := models.Post{
		Title:    req.Title,
		Type:     req.Type,
		Desc:     req.Desc,
		Contact:  req.Contact,
		Time:     now,
		AuthorID: u.ID,
	}
	if err := h.App.DB.Create(&p).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": p.ID})
}

func (h *PostController) Get(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad_request"})
		return
	}
	var p models.Post
	if err := h.App.DB.Preload("Author").First(&p, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "not_found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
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

type updatePostReq struct {
	Title   *string `json:"title"`
	Type    *string `json:"type"`
	Desc    *string `json:"desc"`
	Contact *string `json:"contact"`
}

func (h *PostController) Update(c *gin.Context) {
	u := middleware.CurrentUser(c)
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad_request"})
		return
	}
	var p models.Post
	if err := h.App.DB.First(&p, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "not_found"})
		return
	}
	if u.Role != "admin" && p.AuthorID != u.ID {
		c.JSON(http.StatusForbidden, gin.H{"message": "forbidden"})
		return
	}
	var req updatePostReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad_request"})
		return
	}
	updates := map[string]any{}
	if req.Title != nil {
		updates["title"] = strings.TrimSpace(*req.Title)
	}
	if req.Type != nil {
		updates["type"] = strings.TrimSpace(*req.Type)
	}
	if req.Desc != nil {
		updates["desc"] = strings.TrimSpace(*req.Desc)
	}
	if req.Contact != nil {
		updates["contact"] = strings.TrimSpace(*req.Contact)
	}
	if len(updates) == 0 {
		c.JSON(http.StatusOK, gin.H{"ok": true})
		return
	}
	if err := h.App.DB.Model(&p).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *PostController) Delete(c *gin.Context) {
	u := middleware.CurrentUser(c)
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad_request"})
		return
	}
	var p models.Post
	if err := h.App.DB.First(&p, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "not_found"})
		return
	}
	if u.Role != "admin" && p.AuthorID != u.ID {
		c.JSON(http.StatusForbidden, gin.H{"message": "forbidden"})
		return
	}
	if err := h.App.DB.Delete(&p).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

