package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/zhaoshixun/agent-demo/internal/llm"
)

// ChatRequest 聊天请求
type ChatRequest struct {
	ConversationID string `json:"conversation_id"`
	Message        string `json:"message" binding:"required"`
}

// ChatResponse 聊天响应
type ChatResponse struct {
	ConversationID string        `json:"conversation_id"`
	Message        string        `json:"message"`
	ThoughtProcess []ThoughtStep `json:"thought_process,omitempty"`
}

// ThoughtStep 思考步骤
type ThoughtStep struct {
	Type    string `json:"type"`    // thought, action, observation
	Content string `json:"content"`
}

// Chat 处理聊天请求
func (h *Handler) Chat(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 生成或使用对话 ID
	conversationID := req.ConversationID
	if conversationID == "" {
		conversationID = uuid.New().String()
	}

	// 获取对话历史（简化版本，后续从数据库加载）
	var history []llm.Message
	if h.memory != nil {
		history = h.memory.GetHistory(conversationID)
	}

	// 调用 ReAct Agent
	result, err := h.agent.Run(c.Request.Context(), req.Message, history)
	if err != nil {
		h.logger.Error("Agent run failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}

	// 转换思考步骤
	thoughtProcess := make([]ThoughtStep, len(result.Steps))
	for i, step := range result.Steps {
		thoughtProcess[i] = ThoughtStep{
			Type:    step.Type,
			Content: step.Content,
		}
	}

	// 保存对话历史
	if h.memory != nil {
		h.memory.AddMessage(conversationID, "user", req.Message)
		h.memory.AddMessage(conversationID, "assistant", result.Output)
	}

	c.JSON(http.StatusOK, ChatResponse{
		ConversationID: conversationID,
		Message:        result.Output,
		ThoughtProcess: thoughtProcess,
	})
}

// ChatStream 处理流式聊天请求
func (h *Handler) ChatStream(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 生成或使用对话 ID
	conversationID := req.ConversationID
	if conversationID == "" {
		conversationID = uuid.New().String()
	}

	// 设置 SSE 响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	// 获取对话历史
	var history []llm.Message
	if h.memory != nil {
		history = h.memory.GetHistory(conversationID)
	}

	// 流式调用 Agent
	eventCh, err := h.agent.RunStream(c.Request.Context(), req.Message, history)
	if err != nil {
		c.SSEvent("error", gin.H{"error": err.Error()})
		return
	}

	// 发送初始事件
	c.SSEvent("start", gin.H{"conversation_id": conversationID})

	// 收集最终答案
	var finalAnswer string

	// 流式推送事件
	c.Stream(func(w io.Writer) bool {
		select {
		case event, ok := <-eventCh:
			if !ok {
				return false
			}

			// 记录最终答案
			if event.Type == "final_answer" {
				finalAnswer = event.Content
			}

			// 发送事件
			data, _ := json.Marshal(gin.H{
				"type":    event.Type,
				"content": event.Content,
			})
			c.SSEvent("message", string(data))

			// 如果是完成事件，保存对话并结束
			if event.Type == "done" {
				if h.memory != nil && finalAnswer != "" {
					h.memory.AddMessage(conversationID, "user", req.Message)
					h.memory.AddMessage(conversationID, "assistant", finalAnswer)
				}
				c.SSEvent("end", gin.H{"conversation_id": conversationID})
				return false
			}

			return true
		case <-c.Request.Context().Done():
			return false
		}
	})
}
