package agent

import (
	"fmt"
	"strings"

	"github.com/zhaoshixun/agent-demo/internal/llm"
)

// SystemPromptTemplate ReAct 系统提示模板
const SystemPromptTemplate = `You are a helpful AI assistant that can use tools to help answer questions and complete tasks.

You have access to the following tools:

%s

To use a tool, you MUST use the following format:

Thought: [your reasoning about what to do next]
Action: [the tool name to use]
Action Input: [the input to the tool, as a JSON object]

After receiving the tool result, you will see:

Observation: [the result from the tool]

Then you can continue with more thoughts/actions, or provide a final answer.

When you have enough information to answer the question, respond with:

Thought: [your final reasoning]
Final Answer: [your complete response to the user]

Important rules:
1. Always start with a Thought
2. Only use one tool at a time
3. Wait for the Observation before continuing
4. If a tool fails, try a different approach
5. Be concise but thorough in your final answer

Begin!`

// FormatSystemPrompt 格式化系统提示
func FormatSystemPrompt(toolsDescription string) string {
	return fmt.Sprintf(SystemPromptTemplate, toolsDescription)
}

// FormatUserPrompt 格式化用户提示
func FormatUserPrompt(input string) string {
	return fmt.Sprintf("User question: %s", input)
}

// FormatHistory 格式化对话历史
func FormatHistory(history []llm.Message) string {
	if len(history) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("Previous conversation:\n")
	for _, msg := range history {
		switch msg.Role {
		case "user":
			sb.WriteString(fmt.Sprintf("User: %s\n", msg.Content))
		case "assistant":
			sb.WriteString(fmt.Sprintf("Assistant: %s\n", msg.Content))
		}
	}
	sb.WriteString("\n")
	return sb.String()
}

// FormatObservation 格式化观察结果
func FormatObservation(result string) string {
	return fmt.Sprintf("Observation: %s", result)
}
