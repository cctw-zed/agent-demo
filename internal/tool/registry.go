package tool

import (
	"fmt"
	"strings"
	"sync"
)

// Registry 工具注册表
type Registry struct {
	mu    sync.RWMutex
	tools map[string]Tool
}

// NewRegistry 创建工具注册表
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

// Register 注册工具
func (r *Registry) Register(tool Tool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	name := tool.Name()
	if _, exists := r.tools[name]; exists {
		return fmt.Errorf("tool %s already registered", name)
	}

	r.tools[name] = tool
	return nil
}

// Get 获取工具
func (r *Registry) Get(name string) (Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tool, ok := r.tools[name]
	return tool, ok
}

// List 列出所有工具
func (r *Registry) List() []Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tools := make([]Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}
	return tools
}

// FormatForPrompt 格式化工具信息用于 Prompt
func (r *Registry) FormatForPrompt() string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var sb strings.Builder
	sb.WriteString("Available tools:\n\n")

	for _, tool := range r.tools {
		sb.WriteString(fmt.Sprintf("Tool: %s\n", tool.Name()))
		sb.WriteString(fmt.Sprintf("Description: %s\n", tool.Description()))
		sb.WriteString("Parameters:\n")

		for name, spec := range tool.Parameters() {
			required := ""
			if spec.Required {
				required = " (required)"
			}
			sb.WriteString(fmt.Sprintf("  - %s (%s)%s: %s\n", name, spec.Type, required, spec.Description))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}
