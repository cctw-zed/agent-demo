package store

import (
	"context"
	"strings"

	"github.com/pgvector/pgvector-go"

	"github.com/zhaoshixun/agent-demo/internal/llm"
)

// EmbeddingService 嵌入服务
type EmbeddingService struct {
	llmClient llm.Client
	store     *Store
	chunkSize int
}

// NewEmbeddingService 创建嵌入服务
func NewEmbeddingService(llmClient llm.Client, store *Store, chunkSize int) *EmbeddingService {
	if chunkSize <= 0 {
		chunkSize = 500 // 默认 500 字符
	}
	return &EmbeddingService{
		llmClient: llmClient,
		store:     store,
		chunkSize: chunkSize,
	}
}

// IndexDocument 索引文档
func (s *EmbeddingService) IndexDocument(ctx context.Context, title, content, metadata string) (*Document, error) {
	// 生成文档嵌入
	embResp, err := s.llmClient.Embedding(ctx, &llm.EmbeddingRequest{
		Text: title + "\n" + content[:min(len(content), 1000)], // 使用标题和内容前1000字符
	})
	if err != nil {
		return nil, err
	}

	// 创建文档
	doc := &Document{
		Title:     title,
		Content:   content,
		Embedding: pgvector.NewVector(embResp.Embedding),
		Metadata:  metadata,
	}

	if err := s.store.CreateDocument(ctx, doc); err != nil {
		return nil, err
	}

	// 分块并创建文档块
	chunks := s.splitIntoChunks(content)
	for i, chunkContent := range chunks {
		chunkEmbResp, err := s.llmClient.Embedding(ctx, &llm.EmbeddingRequest{
			Text: chunkContent,
		})
		if err != nil {
			continue // 跳过失败的块
		}

		chunk := &DocumentChunk{
			DocumentID: doc.ID,
			Content:    chunkContent,
			Embedding:  pgvector.NewVector(chunkEmbResp.Embedding),
			ChunkIndex: i,
		}

		if err := s.store.CreateDocumentChunk(ctx, chunk); err != nil {
			continue
		}
	}

	return doc, nil
}

// splitIntoChunks 将内容分割成块
func (s *EmbeddingService) splitIntoChunks(content string) []string {
	// 简单的分块策略：按段落分割，然后按大小合并
	paragraphs := strings.Split(content, "\n\n")
	
	var chunks []string
	var currentChunk strings.Builder

	for _, para := range paragraphs {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}

		// 如果当前块加上新段落超过限制，保存当前块
		if currentChunk.Len()+len(para) > s.chunkSize && currentChunk.Len() > 0 {
			chunks = append(chunks, currentChunk.String())
			currentChunk.Reset()
		}

		// 如果单个段落超过限制，按句子分割
		if len(para) > s.chunkSize {
			sentences := splitBySentence(para)
			for _, sentence := range sentences {
				if currentChunk.Len()+len(sentence) > s.chunkSize && currentChunk.Len() > 0 {
					chunks = append(chunks, currentChunk.String())
					currentChunk.Reset()
				}
				if currentChunk.Len() > 0 {
					currentChunk.WriteString(" ")
				}
				currentChunk.WriteString(sentence)
			}
		} else {
			if currentChunk.Len() > 0 {
				currentChunk.WriteString("\n\n")
			}
			currentChunk.WriteString(para)
		}
	}

	// 保存最后一个块
	if currentChunk.Len() > 0 {
		chunks = append(chunks, currentChunk.String())
	}

	return chunks
}

// splitBySentence 按句子分割
func splitBySentence(text string) []string {
	var sentences []string
	var current strings.Builder

	for _, r := range text {
		current.WriteRune(r)
		// 简单的句子结束标记
		if r == '.' || r == '!' || r == '?' || r == '。' || r == '！' || r == '？' {
			sentences = append(sentences, strings.TrimSpace(current.String()))
			current.Reset()
		}
	}

	if current.Len() > 0 {
		sentences = append(sentences, strings.TrimSpace(current.String()))
	}

	return sentences
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
