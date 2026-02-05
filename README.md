# AI Agent Demo

基于 Go + Gin 的 ReAct 模式 AI Agent 后端服务。

## 功能特性

- **ReAct 推理引擎**: 实现 Thought -> Action -> Observation 循环
- **工具系统**: 可扩展的工具注册表，内置计算器、日期时间、网络搜索工具
- **流式响应**: 支持 SSE 实时推送思考过程
- **对话管理**: 多轮对话历史记忆
- **RAG 检索**: 基于 pgvector 的向量相似度搜索
- **本地 LLM**: 集成 Ollama 本地模型

## 技术栈

- **Web 框架**: Gin
- **LLM**: Ollama
- **数据库**: PostgreSQL + pgvector
- **ORM**: GORM
- **配置**: Viper
- **日志**: Zap

## 快速开始

### 前置要求

1. Go 1.21+
2. PostgreSQL 15+ (with pgvector extension)
3. Ollama

### 安装 Ollama 并下载模型

```bash
# 安装 Ollama (macOS)
brew install ollama

# 启动 Ollama 服务
ollama serve

# 下载模型
ollama pull qwen2.5:7b
ollama pull nomic-embed-text
```

### 配置 PostgreSQL

```bash
# 创建数据库
createdb agent_demo

# 启用 pgvector 扩展
psql -d agent_demo -c "CREATE EXTENSION IF NOT EXISTS vector;"
```

### 运行服务

```bash
# 下载依赖
make deps

# 开发模式运行
make dev

# 或者构建后运行
make build
make run
```

## API 接口

### 健康检查

```bash
curl http://localhost:8080/health
```

### 聊天

```bash
# 普通聊天
curl -X POST http://localhost:8080/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "计算 (2 + 3) * 4 的结果"}'

# 流式聊天
curl -X POST http://localhost:8080/api/v1/chat/stream \
  -H "Content-Type: application/json" \
  -d '{"message": "今天是几号？"}'
```

### 对话管理

```bash
# 创建对话
curl -X POST http://localhost:8080/api/v1/conversations

# 获取对话消息
curl http://localhost:8080/api/v1/conversations/{id}/messages

# 删除对话
curl -X DELETE http://localhost:8080/api/v1/conversations/{id}
```

## 配置说明

配置文件 `config.yaml`:

```yaml
server:
  host: "0.0.0.0"
  port: 8080

llm:
  provider: "ollama"
  ollama:
    base_url: "http://localhost:11434"
    model: "qwen2.5:7b"
    embedding_model: "nomic-embed-text"

database:
  host: "localhost"
  port: 5432
  user: "postgres"
  password: "postgres"
  dbname: "agent_demo"

agent:
  max_iterations: 10
  max_history: 20
```

支持环境变量覆盖，格式: `AGENT_<SECTION>_<KEY>`

```bash
export AGENT_SERVER_PORT=9090
export AGENT_LLM_OLLAMA_MODEL=llama3:8b
```

## 项目结构

```
agent-demo/
├── cmd/server/           # 应用入口
├── internal/
│   ├── config/          # 配置管理
│   ├── api/             # HTTP API
│   │   ├── handler/     # 请求处理器
│   │   └── middleware/  # 中间件
│   ├── agent/           # ReAct 引擎
│   ├── llm/             # LLM 客户端
│   ├── tool/            # 工具系统
│   ├── memory/          # 记忆管理
│   └── store/           # 数据存储
├── config.yaml          # 配置文件
├── Makefile
└── README.md
```

## 添加自定义工具

实现 `Tool` 接口:

```go
type Tool interface {
    Name() string
    Description() string
    Parameters() map[string]ParameterSpec
    Execute(ctx context.Context, params map[string]any) (string, error)
}
```

然后在 `main.go` 中注册:

```go
toolRegistry.Register(NewMyCustomTool())
```

## License

MIT
