package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CreateConversationRequest 创建对话请求
type CreateConversationRequest struct {
	Title string `json:"title"`
}

// CreateConversation 创建对话
func (h *Handler) CreateConversation(c *gin.Context) {
	var req CreateConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// 允许空请求体
		req.Title = "New Conversation"
	}

	if req.Title == "" {
		req.Title = "New Conversation"
	}

	conversationID := uuid.New().String()

	c.JSON(http.StatusOK, gin.H{
		"id":      conversationID,
		"title":   req.Title,
		"message": "Conversation created",
	})
}

// GetConversation 获取对话详情
func (h *Handler) GetConversation(c *gin.Context) {
	id := c.Param("id")

	// 获取对话历史
	history := h.memory.GetHistory(id)

	c.JSON(http.StatusOK, gin.H{
		"id":            id,
		"message_count": len(history),
	})
}

// GetMessages 获取对话消息列表
func (h *Handler) GetMessages(c *gin.Context) {
	id := c.Param("id")

	// 获取对话历史
	history := h.memory.GetHistory(id)

	// 转换为响应格式
	messages := make([]gin.H, len(history))
	for i, msg := range history {
		messages[i] = gin.H{
			"role":    msg.Role,
			"content": msg.Content,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"conversation_id": id,
		"messages":        messages,
	})
}

// DeleteConversation 删除对话
func (h *Handler) DeleteConversation(c *gin.Context) {
	id := c.Param("id")

	// 清除对话历史
	h.memory.ClearHistory(id)

	c.JSON(http.StatusOK, gin.H{
		"id":      id,
		"message": "Conversation deleted",
	})
}
