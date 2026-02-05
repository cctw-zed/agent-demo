package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/zhaoshixun/agent-demo/internal/api/handler"
	"github.com/zhaoshixun/agent-demo/internal/api/middleware"
	"github.com/zhaoshixun/agent-demo/internal/config"
)

// Server API 服务器
type Server struct {
	engine  *gin.Engine
	cfg     *config.Config
	logger  *zap.Logger
	handler *handler.Handler
}

// NewServer 创建 API 服务器
func NewServer(cfg *config.Config, logger *zap.Logger, h *handler.Handler) *Server {
	// 设置 Gin 模式
	gin.SetMode(cfg.Server.Mode)

	engine := gin.New()

	s := &Server{
		engine:  engine,
		cfg:     cfg,
		logger:  logger,
		handler: h,
	}

	s.setupMiddleware()
	s.setupRoutes()

	return s
}

// setupMiddleware 设置中间件
func (s *Server) setupMiddleware() {
	s.engine.Use(middleware.Recovery(s.logger))
	s.engine.Use(middleware.Logger(s.logger))
	s.engine.Use(middleware.CORS())
}

// setupRoutes 设置路由
func (s *Server) setupRoutes() {
	// 健康检查
	s.engine.GET("/health", s.healthCheck)

	// API v1
	v1 := s.engine.Group("/api/v1")
	{
		// 聊天接口
		v1.POST("/chat", s.handler.Chat)
		// 流式聊天接口
		v1.POST("/chat/stream", s.handler.ChatStream)

		// 对话管理
		v1.POST("/conversations", s.handler.CreateConversation)
		v1.GET("/conversations/:id", s.handler.GetConversation)
		v1.GET("/conversations/:id/messages", s.handler.GetMessages)
		v1.DELETE("/conversations/:id", s.handler.DeleteConversation)

		// RAG 相关
		v1.POST("/documents", s.handler.UploadDocument)
		v1.POST("/documents/search", s.handler.SearchDocuments)
	}
}

// healthCheck 健康检查
func (s *Server) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "agent-demo",
	})
}

// Run 运行服务器
func (s *Server) Run() error {
	addr := s.cfg.Server.Host + ":" + itoa(s.cfg.Server.Port)
	s.logger.Info("Starting HTTP server", zap.String("addr", addr))
	return s.engine.Run(addr)
}

// itoa 简单的整数转字符串
func itoa(i int) string {
	return fmt.Sprintf("%d", i)
}
