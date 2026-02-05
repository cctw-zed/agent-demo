package tool

import (
	"context"
)

// ParameterSpec 参数规格
type ParameterSpec struct {
	Type        string `json:"type"`        // string, number, boolean, array, object
	Description string `json:"description"` // 参数描述
	Required    bool   `json:"required"`    // 是否必需
}

// Tool 工具接口
type Tool interface {
	// Name 工具名称
	Name() string

	// Description 工具描述，用于 LLM 理解工具用途
	Description() string

	// Parameters 参数规格
	Parameters() map[string]ParameterSpec

	// Execute 执行工具
	Execute(ctx context.Context, params map[string]any) (string, error)
}
