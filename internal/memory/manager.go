package memory

import (
	"sync"

	"go.uber.org/zap"

	"github.com/zhaoshixun/agent-demo/internal/config"
	"github.com/zhaoshixun/agent-demo/internal/llm"
	"github.com/zhaoshixun/agent-demo/internal/store"
)

// Manager 记忆管理器
type Manager struct {
	cfg    *config.AgentConfig
	store  *store.Store
	logger *zap.Logger

	// 内存缓存（后续可替换为数据库存储）
	mu            sync.RWMutex
	conversations map[string][]llm.Message
}

// NewManager 创建记忆管理器
func NewManager(cfg *config.AgentConfig, store *store.Store, logger *zap.Logger) *Manager {
	return &Manager{
		cfg:           cfg,
		store:         store,
		logger:        logger,
		conversations: make(map[string][]llm.Message),
	}
}

// GetHistory 获取对话历史
func (m *Manager) GetHistory(conversationID string) []llm.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	messages, ok := m.conversations[conversationID]
	if !ok {
		return nil
	}

	// 返回最近 N 轮对话
	maxHistory := m.cfg.MaxHistory * 2 // 每轮包含 user 和 assistant
	if len(messages) > maxHistory {
		return messages[len(messages)-maxHistory:]
	}
	return messages
}

// AddMessage 添加消息
func (m *Manager) AddMessage(conversationID, role, content string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.conversations[conversationID]; !ok {
		m.conversations[conversationID] = make([]llm.Message, 0)
	}

	m.conversations[conversationID] = append(m.conversations[conversationID], llm.Message{
		Role:    role,
		Content: content,
	})

	m.logger.Debug("Message added",
		zap.String("conversation_id", conversationID),
		zap.String("role", role),
	)
}

// ClearHistory 清除对话历史
func (m *Manager) ClearHistory(conversationID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.conversations, conversationID)
}

// GetAllConversations 获取所有对话 ID
func (m *Manager) GetAllConversations() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	ids := make([]string, 0, len(m.conversations))
	for id := range m.conversations {
		ids = append(ids, id)
	}
	return ids
}
