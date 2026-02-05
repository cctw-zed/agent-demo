package agent

import (
	"context"
	"fmt"
	"strings"

	"go.uber.org/zap"

	"github.com/zhaoshixun/agent-demo/internal/config"
	"github.com/zhaoshixun/agent-demo/internal/llm"
	"github.com/zhaoshixun/agent-demo/internal/tool"
)

// ReactAgent ReAct 模式 Agent
type ReactAgent struct {
	cfg    *config.AgentConfig
	llm    llm.Client
	tools  *tool.Registry
	logger *zap.Logger
}

// NewReactAgent 创建 ReAct Agent
func NewReactAgent(cfg *config.AgentConfig, llmClient llm.Client, tools *tool.Registry, logger *zap.Logger) *ReactAgent {
	return &ReactAgent{
		cfg:    cfg,
		llm:    llmClient,
		tools:  tools,
		logger: logger,
	}
}

// AgentResult Agent 执行结果
type AgentResult struct {
	Output string `json:"output"`
	Steps  []Step `json:"steps"`
}

// Step Agent 执行步骤
type Step struct {
	Type    string `json:"type"`    // thought, action, observation
	Content string `json:"content"`
}

// Run 执行 Agent
func (a *ReactAgent) Run(ctx context.Context, input string, history []llm.Message) (*AgentResult, error) {
	result := &AgentResult{
		Steps: make([]Step, 0),
	}

	// 构建系统提示
	systemPrompt := FormatSystemPrompt(a.tools.FormatForPrompt())

	// 构建初始消息
	messages := []llm.Message{
		{Role: "system", Content: systemPrompt},
	}

	// 添加对话历史
	if len(history) > 0 {
		historyText := FormatHistory(history)
		messages = append(messages, llm.Message{
			Role:    "user",
			Content: historyText,
		})
	}

	// 添加用户输入
	messages = append(messages, llm.Message{
		Role:    "user",
		Content: FormatUserPrompt(input),
	})

	// 用于累积中间过程
	var scratchpad strings.Builder

	// ReAct 循环
	for i := 0; i < a.cfg.MaxIterations; i++ {
		a.logger.Debug("ReAct iteration", zap.Int("iteration", i+1))

		// 如果有中间过程，添加到消息中
		if scratchpad.Len() > 0 {
			messages = append(messages, llm.Message{
				Role:    "assistant",
				Content: scratchpad.String(),
			})
			scratchpad.Reset()
		}

		// 调用 LLM
		resp, err := a.llm.Chat(ctx, &llm.ChatRequest{
			Messages: messages,
		})
		if err != nil {
			return nil, fmt.Errorf("LLM call failed: %w", err)
		}

		a.logger.Debug("LLM response", zap.String("content", resp.Content))

		// 解析输出
		parsed, err := ParseOutput(resp.Content)
		if err != nil {
			return nil, fmt.Errorf("failed to parse output: %w", err)
		}

		// 记录思考步骤
		if parsed.Thought != "" {
			result.Steps = append(result.Steps, Step{
				Type:    "thought",
				Content: parsed.Thought,
			})
			scratchpad.WriteString(fmt.Sprintf("Thought: %s\n", parsed.Thought))
		}

		// 检查是否有最终答案
		if parsed.HasFinalAnswer() {
			result.Output = parsed.FinalAnswer
			result.Steps = append(result.Steps, Step{
				Type:    "final_answer",
				Content: parsed.FinalAnswer,
			})
			return result, nil
		}

		// 执行工具调用
		if parsed.HasAction() {
			result.Steps = append(result.Steps, Step{
				Type:    "action",
				Content: fmt.Sprintf("%s: %v", parsed.Action, parsed.ActionInput),
			})
			scratchpad.WriteString(fmt.Sprintf("Action: %s\nAction Input: %v\n", parsed.Action, parsed.ActionInput))

			// 获取工具
			t, ok := a.tools.Get(parsed.Action)
			if !ok {
				observation := fmt.Sprintf("Error: Tool '%s' not found. Available tools: %s",
					parsed.Action, a.getToolNames())
				result.Steps = append(result.Steps, Step{
					Type:    "observation",
					Content: observation,
				})
				scratchpad.WriteString(FormatObservation(observation) + "\n")
				continue
			}

			// 执行工具
			toolResult, err := t.Execute(ctx, parsed.ActionInput)
			if err != nil {
				observation := fmt.Sprintf("Error: Tool execution failed: %v", err)
				result.Steps = append(result.Steps, Step{
					Type:    "observation",
					Content: observation,
				})
				scratchpad.WriteString(FormatObservation(observation) + "\n")
				continue
			}

			// 记录观察结果
			result.Steps = append(result.Steps, Step{
				Type:    "observation",
				Content: toolResult,
			})
			scratchpad.WriteString(FormatObservation(toolResult) + "\n")

			// 更新消息，继续循环
			messages = append(messages, llm.Message{
				Role:    "assistant",
				Content: scratchpad.String(),
			})
			scratchpad.Reset()
		}
	}

	// 达到最大迭代次数
	result.Output = "I apologize, but I was unable to complete the task within the allowed number of steps. Here's what I found so far based on my analysis."
	return result, nil
}

// RunStream 流式执行 Agent
func (a *ReactAgent) RunStream(ctx context.Context, input string, history []llm.Message) (<-chan StreamEvent, error) {
	ch := make(chan StreamEvent, 100)

	go func() {
		defer close(ch)

		// 构建系统提示
		systemPrompt := FormatSystemPrompt(a.tools.FormatForPrompt())

		// 构建初始消息
		messages := []llm.Message{
			{Role: "system", Content: systemPrompt},
		}

		// 添加对话历史
		if len(history) > 0 {
			historyText := FormatHistory(history)
			messages = append(messages, llm.Message{
				Role:    "user",
				Content: historyText,
			})
		}

		// 添加用户输入
		messages = append(messages, llm.Message{
			Role:    "user",
			Content: FormatUserPrompt(input),
		})

		var scratchpad strings.Builder

		for i := 0; i < a.cfg.MaxIterations; i++ {
			select {
			case <-ctx.Done():
				ch <- StreamEvent{Type: "error", Content: ctx.Err().Error()}
				return
			default:
			}

			// 添加中间过程
			if scratchpad.Len() > 0 {
				messages = append(messages, llm.Message{
					Role:    "assistant",
					Content: scratchpad.String(),
				})
				scratchpad.Reset()
			}

			// 流式调用 LLM
			streamCh, err := a.llm.ChatStream(ctx, &llm.ChatRequest{
				Messages: messages,
			})
			if err != nil {
				ch <- StreamEvent{Type: "error", Content: err.Error()}
				return
			}

			// 收集完整响应
			var fullResponse strings.Builder
			for chunk := range streamCh {
				if chunk.Error != nil {
					ch <- StreamEvent{Type: "error", Content: chunk.Error.Error()}
					return
				}
				fullResponse.WriteString(chunk.Content)
				// 推送 token
				ch <- StreamEvent{Type: "token", Content: chunk.Content}
			}

			// 解析完整响应
			parsed, err := ParseOutput(fullResponse.String())
			if err != nil {
				ch <- StreamEvent{Type: "error", Content: err.Error()}
				return
			}

			// 推送思考步骤
			if parsed.Thought != "" {
				ch <- StreamEvent{Type: "thought", Content: parsed.Thought}
				scratchpad.WriteString(fmt.Sprintf("Thought: %s\n", parsed.Thought))
			}

			// 检查最终答案
			if parsed.HasFinalAnswer() {
				ch <- StreamEvent{Type: "final_answer", Content: parsed.FinalAnswer}
				ch <- StreamEvent{Type: "done", Content: ""}
				return
			}

			// 执行工具
			if parsed.HasAction() {
				ch <- StreamEvent{Type: "action", Content: fmt.Sprintf("%s: %v", parsed.Action, parsed.ActionInput)}
				scratchpad.WriteString(fmt.Sprintf("Action: %s\nAction Input: %v\n", parsed.Action, parsed.ActionInput))

				t, ok := a.tools.Get(parsed.Action)
				if !ok {
					observation := fmt.Sprintf("Error: Tool '%s' not found", parsed.Action)
					ch <- StreamEvent{Type: "observation", Content: observation}
					scratchpad.WriteString(FormatObservation(observation) + "\n")
					continue
				}

				toolResult, err := t.Execute(ctx, parsed.ActionInput)
				if err != nil {
					observation := fmt.Sprintf("Error: %v", err)
					ch <- StreamEvent{Type: "observation", Content: observation}
					scratchpad.WriteString(FormatObservation(observation) + "\n")
					continue
				}

				ch <- StreamEvent{Type: "observation", Content: toolResult}
				scratchpad.WriteString(FormatObservation(toolResult) + "\n")

				messages = append(messages, llm.Message{
					Role:    "assistant",
					Content: scratchpad.String(),
				})
				scratchpad.Reset()
			}
		}

		ch <- StreamEvent{Type: "done", Content: "Max iterations reached"}
	}()

	return ch, nil
}

// StreamEvent 流式事件
type StreamEvent struct {
	Type    string `json:"type"`    // token, thought, action, observation, final_answer, error, done
	Content string `json:"content"`
}

// getToolNames 获取工具名称列表
func (a *ReactAgent) getToolNames() string {
	tools := a.tools.List()
	names := make([]string, len(tools))
	for i, t := range tools {
		names[i] = t.Name()
	}
	return strings.Join(names, ", ")
}
