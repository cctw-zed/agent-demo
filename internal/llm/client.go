package llm

import (
	"context"
)

// Message 聊天消息
type Message struct {
	Role    string `json:"role"`    // system, user, assistant
	Content string `json:"content"` // 消息内容
}

// ChatRequest 聊天请求
type ChatRequest struct {
	Messages  []Message `json:"messages"`
	MaxTokens int       `json:"max_tokens,omitempty"`
	Stream    bool      `json:"stream,omitempty"`
}

// ChatResponse 聊天响应
type ChatResponse struct {
	Content      string `json:"content"`       // 响应内容
	FinishReason string `json:"finish_reason"` // 完成原因
	TokensUsed   int    `json:"tokens_used"`   // 使用的 token 数
}

// StreamChunk 流式响应块
type StreamChunk struct {
	Content string `json:"content"` // 内容片段
	Done    bool   `json:"done"`    // 是否完成
	Error   error  `json:"error"`   // 错误信息
}

// EmbeddingRequest 嵌入请求
type EmbeddingRequest struct {
	Text string `json:"text"`
}

// EmbeddingResponse 嵌入响应
type EmbeddingResponse struct {
	Embedding []float32 `json:"embedding"`
	Dimension int       `json:"dimension"`
}

// Client LLM 客户端接口
type Client interface {
	// Chat 普通聊天，返回完整响应
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)

	// ChatStream 流式聊天，通过 channel 返回响应
	ChatStream(ctx context.Context, req *ChatRequest) (<-chan StreamChunk, error)

	// Embedding 生成文本嵌入向量
	Embedding(ctx context.Context, req *EmbeddingRequest) (*EmbeddingResponse, error)

	// Close 关闭客户端
	Close() error
}
