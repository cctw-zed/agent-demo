package store

import (
	"time"

	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
	"gorm.io/gorm"
)

// Conversation 对话
type Conversation struct {
	ID        string         `gorm:"type:uuid;primaryKey" json:"id"`
	Title     string         `gorm:"type:varchar(255)" json:"title"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Messages []Message `gorm:"foreignKey:ConversationID" json:"messages,omitempty"`
}

// BeforeCreate 创建前钩子
func (c *Conversation) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}

// Message 消息
type Message struct {
	ID             string    `gorm:"type:uuid;primaryKey" json:"id"`
	ConversationID string    `gorm:"type:uuid;index" json:"conversation_id"`
	Role           string    `gorm:"type:varchar(20)" json:"role"` // user, assistant, system
	Content        string    `gorm:"type:text" json:"content"`
	TokenCount     int       `json:"token_count"`
	CreatedAt      time.Time `json:"created_at"`
}

// BeforeCreate 创建前钩子
func (m *Message) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		m.ID = uuid.New().String()
	}
	return nil
}

// Document 文档（用于 RAG）
type Document struct {
	ID        string          `gorm:"type:uuid;primaryKey" json:"id"`
	Title     string          `gorm:"type:varchar(255)" json:"title"`
	Content   string          `gorm:"type:text" json:"content"`
	Embedding pgvector.Vector `gorm:"type:vector(768)" json:"-"` // 向量维度根据模型调整
	Metadata  string          `gorm:"type:jsonb" json:"metadata"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// BeforeCreate 创建前钩子
func (d *Document) BeforeCreate(tx *gorm.DB) error {
	if d.ID == "" {
		d.ID = uuid.New().String()
	}
	return nil
}

// DocumentChunk 文档块（用于长文档分块）
type DocumentChunk struct {
	ID         string          `gorm:"type:uuid;primaryKey" json:"id"`
	DocumentID string          `gorm:"type:uuid;index" json:"document_id"`
	Content    string          `gorm:"type:text" json:"content"`
	Embedding  pgvector.Vector `gorm:"type:vector(768)" json:"-"`
	ChunkIndex int             `json:"chunk_index"`
	CreatedAt  time.Time       `json:"created_at"`
}

// BeforeCreate 创建前钩子
func (dc *DocumentChunk) BeforeCreate(tx *gorm.DB) error {
	if dc.ID == "" {
		dc.ID = uuid.New().String()
	}
	return nil
}
