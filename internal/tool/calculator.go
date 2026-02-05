package tool

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
)

// Calculator 计算器工具
type Calculator struct{}

// NewCalculator 创建计算器工具
func NewCalculator() *Calculator {
	return &Calculator{}
}

// Name 工具名称
func (c *Calculator) Name() string {
	return "calculator"
}

// Description 工具描述
func (c *Calculator) Description() string {
	return "Performs mathematical calculations. Supports basic arithmetic operations: +, -, *, /, and parentheses for grouping."
}

// Parameters 参数规格
func (c *Calculator) Parameters() map[string]ParameterSpec {
	return map[string]ParameterSpec{
		"expression": {
			Type:        "string",
			Description: "The mathematical expression to evaluate, e.g., '(2 + 3) * 4'",
			Required:    true,
		},
	}
}

// Execute 执行计算
func (c *Calculator) Execute(ctx context.Context, params map[string]any) (string, error) {
	expr, ok := params["expression"].(string)
	if !ok || expr == "" {
		return "", fmt.Errorf("expression is required")
	}

	result, err := evaluate(expr)
	if err != nil {
		return "", fmt.Errorf("failed to evaluate expression: %w", err)
	}

	return fmt.Sprintf("%g", result), nil
}

// evaluate 计算表达式
func evaluate(expr string) (float64, error) {
	// 解析表达式为 AST
	node, err := parser.ParseExpr(expr)
	if err != nil {
		return 0, fmt.Errorf("invalid expression: %w", err)
	}

	return evalNode(node)
}

// evalNode 递归计算 AST 节点
func evalNode(node ast.Node) (float64, error) {
	switch n := node.(type) {
	case *ast.BasicLit:
		if n.Kind == token.INT || n.Kind == token.FLOAT {
			return strconv.ParseFloat(n.Value, 64)
		}
		return 0, fmt.Errorf("unsupported literal: %s", n.Value)

	case *ast.BinaryExpr:
		left, err := evalNode(n.X)
		if err != nil {
			return 0, err
		}

		right, err := evalNode(n.Y)
		if err != nil {
			return 0, err
		}

		switch n.Op {
		case token.ADD:
			return left + right, nil
		case token.SUB:
			return left - right, nil
		case token.MUL:
			return left * right, nil
		case token.QUO:
			if right == 0 {
				return 0, fmt.Errorf("division by zero")
			}
			return left / right, nil
		default:
			return 0, fmt.Errorf("unsupported operator: %s", n.Op)
		}

	case *ast.ParenExpr:
		return evalNode(n.X)

	case *ast.UnaryExpr:
		val, err := evalNode(n.X)
		if err != nil {
			return 0, err
		}
		if n.Op == token.SUB {
			return -val, nil
		}
		return val, nil

	default:
		return 0, fmt.Errorf("unsupported expression type: %T", node)
	}
}
