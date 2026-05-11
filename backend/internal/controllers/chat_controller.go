package controllers

import (
	"net/http"
	"strings"

	"lost-found-server/internal/app"
	"lost-found-server/internal/middleware"
	"lost-found-server/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ChatController struct {
	App *app.App
}

func (h *ChatController) ListRooms(c *gin.Context) {
	u := middleware.CurrentUser(c)
	var rooms []models.ChatRoom
	if err := h.App.DB.Where("user_a_id = ? OR user_b_id = ?", u.ID, u.ID).Order("id desc").Find(&rooms).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
		return
	}
	out := make([]gin.H, 0, len(rooms))
	for _, r := range rooms {
		peerID := r.UserAID
		if peerID == u.ID {
			peerID = r.UserBID
		}
		var peer models.User
		if err := h.App.DB.Select("id", "username").First(&peer, peerID).Error; err != nil {
			continue
		}
		var post models.Post
		_ = h.App.DB.Select("id", "title").First(&post, r.PostID).Error
		var last models.ChatMessage
		_ = h.App.DB.Where("room_id = ?", r.ID).Order("id desc").First(&last).Error

		out = append(out, gin.H{
			"roomId":        r.ID,
			"postId":        r.PostID,
			"postTitle":     post.Title,
			"peerId":        peer.ID,
			"peerUsername":  peer.Username,
			"lastText":      last.Text,
			"lastCreatedAt": last.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, out)
}

func (h *ChatController) getOrCreateRoom(postID uint, aID uint, bID uint) (*models.ChatRoom, error) {
	userA, userB := aID, bID
	if userA > userB {
		userA, userB = userB, userA
	}
	var room models.ChatRoom
	err := h.App.DB.Where("post_id = ? AND user_a_id = ? AND user_b_id = ?", postID, userA, userB).First(&room).Error
	if err == nil {
		return &room, nil
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	room = models.ChatRoom{PostID: postID, UserAID: userA, UserBID: userB}
	if err := h.App.DB.Create(&room).Error; err != nil {
		return nil, err
	}
	return &room, nil
}

func (h *ChatController) ListMessages(c *gin.Context) {
	u := middleware.CurrentUser(c)
	postID, ok := parseUint(c.Query("post_id"))
	if !ok || postID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad_request"})
		return
	}
	peerID, ok := parseUint(c.Query("peer_id"))
	if !ok || peerID == 0 || peerID == u.ID {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad_request"})
		return
	}

	room, err := h.getOrCreateRoom(postID, u.ID, peerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
		return
	}
	var msgs []models.ChatMessage
	if err := h.App.DB.Where("room_id = ?", room.ID).Order("id asc").Find(&msgs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"roomId": room.ID, "messages": msgs})
}

type sendMsgReq struct {
	PostID uint   `json:"postId"`
	PeerID uint   `json:"peerId"`
	Text   string `json:"text"`
}

func (h *ChatController) SendMessage(c *gin.Context) {
	u := middleware.CurrentUser(c)
	var req sendMsgReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad_request"})
		return
	}
	if req.PostID == 0 || req.PeerID == 0 || req.PeerID == u.ID {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad_request"})
		return
	}
	text := strings.TrimSpace(req.Text)
	if text == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad_request"})
		return
	}

	var post models.Post
	if err := h.App.DB.First(&post, req.PostID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "not_found"})
		return
	}
	if post.AuthorID != u.ID && post.AuthorID != req.PeerID {
		c.JSON(http.StatusForbidden, gin.H{"message": "forbidden"})
		return
	}

	room, err := h.getOrCreateRoom(req.PostID, u.ID, req.PeerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
		return
	}

	msg := models.ChatMessage{RoomID: room.ID, FromUserID: u.ID, Text: text}
	if err := h.App.DB.Create(&msg).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "server_error"})
		return
	}
	c.JSON(http.StatusOK, msg)
}
