package store

import (
	"context"
	"fmt"

	"github.com/pgvector/pgvector-go"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/zhaoshixun/agent-demo/internal/config"
)

// Store 数据存储
type Store struct {
	db     *gorm.DB
	cfg    *config.DatabaseConfig
	logger *zap.Logger
}

// NewStore 创建数据存储
func NewStore(db *gorm.DB, cfg *config.DatabaseConfig, logger *zap.Logger) *Store {
	return &Store{
		db:     db,
		cfg:    cfg,
		logger: logger,
	}
}

// DB 获取数据库连接
func (s *Store) DB() *gorm.DB {
	return s.db
}

// ========== 对话相关操作 ==========

// CreateConversation 创建对话
func (s *Store) CreateConversation(ctx context.Context, conv *Conversation) error {
	return s.db.WithContext(ctx).Create(conv).Error
}

// GetConversation 获取对话
func (s *Store) GetConversation(ctx context.Context, id string) (*Conversation, error) {
	var conv Conversation
	if err := s.db.WithContext(ctx).First(&conv, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &conv, nil
}

// DeleteConversation 删除对话（软删除）
func (s *Store) DeleteConversation(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Delete(&Conversation{}, "id = ?", id).Error
}

// ListConversations 列出对话
func (s *Store) ListConversations(ctx context.Context, limit, offset int) ([]Conversation, error) {
	var convs []Conversation
	err := s.db.WithContext(ctx).
		Order("updated_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&convs).Error
	return convs, err
}

// ========== 消息相关操作 ==========

// CreateMessage 创建消息
func (s *Store) CreateMessage(ctx context.Context, msg *Message) error {
	return s.db.WithContext(ctx).Create(msg).Error
}

// GetMessages 获取对话消息
func (s *Store) GetMessages(ctx context.Context, conversationID string, limit int) ([]Message, error) {
	var messages []Message
	query := s.db.WithContext(ctx).
		Where("conversation_id = ?", conversationID).
		Order("created_at ASC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&messages).Error
	return messages, err
}

// GetRecentMessages 获取最近的消息
func (s *Store) GetRecentMessages(ctx context.Context, conversationID string, count int) ([]Message, error) {
	var messages []Message
	err := s.db.WithContext(ctx).
		Where("conversation_id = ?", conversationID).
		Order("created_at DESC").
		Limit(count).
		Find(&messages).Error

	// 反转顺序
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, err
}

// ========== 文档相关操作 ==========

// CreateDocument 创建文档
func (s *Store) CreateDocument(ctx context.Context, doc *Document) error {
	return s.db.WithContext(ctx).Create(doc).Error
}

// GetDocument 获取文档
func (s *Store) GetDocument(ctx context.Context, id string) (*Document, error) {
	var doc Document
	if err := s.db.WithContext(ctx).First(&doc, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &doc, nil
}

// SearchDocuments 向量相似度搜索
func (s *Store) SearchDocuments(ctx context.Context, embedding []float32, topK int) ([]Document, error) {
	var docs []Document

	// 使用 pgvector 的 L2 距离搜索
	query := fmt.Sprintf(
		"SELECT id, title, content, metadata, created_at, updated_at FROM documents ORDER BY embedding <-> $1 LIMIT %d",
		topK,
	)

	err := s.db.WithContext(ctx).Raw(query, pgvector.NewVector(embedding)).Scan(&docs).Error
	return docs, err
}

// ========== 文档块相关操作 ==========

// CreateDocumentChunk 创建文档块
func (s *Store) CreateDocumentChunk(ctx context.Context, chunk *DocumentChunk) error {
	return s.db.WithContext(ctx).Create(chunk).Error
}

// CreateDocumentChunks 批量创建文档块
func (s *Store) CreateDocumentChunks(ctx context.Context, chunks []DocumentChunk) error {
	return s.db.WithContext(ctx).Create(&chunks).Error
}

// SearchDocumentChunks 搜索文档块
func (s *Store) SearchDocumentChunks(ctx context.Context, embedding []float32, topK int) ([]DocumentChunk, error) {
	var chunks []DocumentChunk

	query := fmt.Sprintf(
		"SELECT id, document_id, content, chunk_index, created_at FROM document_chunks ORDER BY embedding <-> $1 LIMIT %d",
		topK,
	)

	err := s.db.WithContext(ctx).Raw(query, pgvector.NewVector(embedding)).Scan(&chunks).Error
	return chunks, err
}
