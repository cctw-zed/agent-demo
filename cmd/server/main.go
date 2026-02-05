package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/zhaoshixun/agent-demo/internal/agent"
	"github.com/zhaoshixun/agent-demo/internal/api"
	"github.com/zhaoshixun/agent-demo/internal/api/handler"
	"github.com/zhaoshixun/agent-demo/internal/config"
	"github.com/zhaoshixun/agent-demo/internal/llm"
	"github.com/zhaoshixun/agent-demo/internal/memory"
	"github.com/zhaoshixun/agent-demo/internal/tool"
)

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化日志
	logger, err := initLogger(cfg.Log.Level, cfg.Log.Format)
	if err != nil {
		log.Fatalf("Failed to init logger: %v", err)
	}
	defer logger.Sync()

	logger.Info("Starting AI Agent server",
		zap.String("host", cfg.Server.Host),
		zap.Int("port", cfg.Server.Port),
	)

	// 初始化 LLM 客户端
	llmClient := llm.NewOllamaClient(&cfg.LLM.Ollama)
	defer llmClient.Close()

	// 初始化工具注册表
	toolRegistry := tool.NewRegistry()
	
	// 注册内置工具
	if err := toolRegistry.Register(tool.NewCalculator()); err != nil {
		logger.Fatal("Failed to register calculator tool", zap.Error(err))
	}
	if err := toolRegistry.Register(tool.NewDateTimeTool()); err != nil {
		logger.Fatal("Failed to register datetime tool", zap.Error(err))
	}
	if err := toolRegistry.Register(tool.NewWebSearchTool()); err != nil {
		logger.Fatal("Failed to register web search tool", zap.Error(err))
	}

	// 初始化记忆管理器（暂时不使用数据库）
	memoryManager := memory.NewManager(&cfg.Agent, nil, logger)

	// 初始化 ReAct Agent
	reactAgent := agent.NewReactAgent(&cfg.Agent, llmClient, toolRegistry, logger)

	// 初始化 API 处理器
	h := handler.NewHandler(cfg, logger, reactAgent, memoryManager, nil)

	// 初始化 HTTP 服务器
	server := api.NewServer(cfg, logger, h)

	// 启动服务器
	go func() {
		if err := server.Run(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Server failed", zap.Error(err))
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// 给予 5 秒时间完成正在处理的请求
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	<-ctx.Done()
	logger.Info("Server stopped")
}

// initLogger 初始化日志
func initLogger(level, format string) (*zap.Logger, error) {
	var cfg zap.Config

	if format == "json" {
		cfg = zap.NewProductionConfig()
	} else {
		cfg = zap.NewDevelopmentConfig()
	}

	// 设置日志级别
	switch level {
	case "debug":
		cfg.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	case "info":
		cfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	case "warn":
		cfg.Level = zap.NewAtomicLevelAt(zap.WarnLevel)
	case "error":
		cfg.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		cfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	return cfg.Build()
}
