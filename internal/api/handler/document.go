package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// UploadDocumentRequest 上传文档请求
type UploadDocumentRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}

// SearchDocumentsRequest 搜索文档请求
type SearchDocumentsRequest struct {
	Query string `json:"query" binding:"required"`
	TopK  int    `json:"top_k"`
}

// UploadDocument 上传文档
func (h *Handler) UploadDocument(c *gin.Context) {
	var req UploadDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: 实现文档上传和向量化逻辑
	c.JSON(http.StatusOK, gin.H{
		"id":      "doc_placeholder",
		"message": "Document uploaded",
	})
}

// SearchDocuments 搜索文档
func (h *Handler) SearchDocuments(c *gin.Context) {
	var req SearchDocumentsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: 实现向量搜索逻辑
	c.JSON(http.StatusOK, gin.H{
		"query":   req.Query,
		"results": []any{},
	})
}
