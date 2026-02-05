package tool

import (
	"context"
	"fmt"
	"strings"

	"github.com/zhaoshixun/agent-demo/internal/llm"
	"github.com/zhaoshixun/agent-demo/internal/store"
)

// RAGTool RAG 检索工具
type RAGTool struct {
	llmClient llm.Client
	store     *store.Store
	topK      int
}

// NewRAGTool 创建 RAG 工具
func NewRAGTool(llmClient llm.Client, store *store.Store, topK int) *RAGTool {
	return &RAGTool{
		llmClient: llmClient,
		store:     store,
		topK:      topK,
	}
}

// Name 工具名称
func (r *RAGTool) Name() string {
	return "knowledge_search"
}

// Description 工具描述
func (r *RAGTool) Description() string {
	return "Search the knowledge base for relevant information. Use this when you need to find specific information from stored documents."
}

// Parameters 参数规格
func (r *RAGTool) Parameters() map[string]ParameterSpec {
	return map[string]ParameterSpec{
		"query": {
			Type:        "string",
			Description: "The search query to find relevant information",
			Required:    true,
		},
	}
}

// Execute 执行搜索
func (r *RAGTool) Execute(ctx context.Context, params map[string]any) (string, error) {
	query, ok := params["query"].(string)
	if !ok || query == "" {
		return "", fmt.Errorf("query is required")
	}

	// 生成查询向量
	embResp, err := r.llmClient.Embedding(ctx, &llm.EmbeddingRequest{
		Text: query,
	})
	if err != nil {
		return "", fmt.Errorf("failed to generate embedding: %w", err)
	}

	// 搜索文档块
	chunks, err := r.store.SearchDocumentChunks(ctx, embResp.Embedding, r.topK)
	if err != nil {
		return "", fmt.Errorf("failed to search documents: %w", err)
	}

	if len(chunks) == 0 {
		return "No relevant documents found.", nil
	}

	// 格式化结果
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Found %d relevant documents:\n\n", len(chunks)))

	for i, chunk := range chunks {
		sb.WriteString(fmt.Sprintf("--- Document %d ---\n", i+1))
		sb.WriteString(chunk.Content)
		sb.WriteString("\n\n")
	}

	return sb.String(), nil
}
