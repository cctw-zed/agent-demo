package handler

import (
	"go.uber.org/zap"

	"github.com/zhaoshixun/agent-demo/internal/agent"
	"github.com/zhaoshixun/agent-demo/internal/config"
	"github.com/zhaoshixun/agent-demo/internal/memory"
	"github.com/zhaoshixun/agent-demo/internal/store"
)

// Handler API 处理器
type Handler struct {
	cfg     *config.Config
	logger  *zap.Logger
	agent   *agent.ReactAgent
	memory  *memory.Manager
	store   *store.Store
}

// NewHandler 创建处理器
func NewHandler(
	cfg *config.Config,
	logger *zap.Logger,
	agent *agent.ReactAgent,
	mem *memory.Manager,
	store *store.Store,
) *Handler {
	return &Handler{
		cfg:    cfg,
		logger: logger,
		agent:  agent,
		memory: mem,
		store:  store,
	}
}
