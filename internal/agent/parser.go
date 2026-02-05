package agent

import (
	"encoding/json"
	"regexp"
	"strings"
)

// ParsedOutput 解析后的 LLM 输出
type ParsedOutput struct {
	Thought     string         // 思考内容
	Action      string         // 工具名称
	ActionInput map[string]any // 工具输入参数
	FinalAnswer string         // 最终答案
}

// HasAction 是否有工具调用
func (p *ParsedOutput) HasAction() bool {
	return p.Action != ""
}

// HasFinalAnswer 是否有最终答案
func (p *ParsedOutput) HasFinalAnswer() bool {
	return p.FinalAnswer != ""
}

var (
	thoughtPattern     = regexp.MustCompile(`(?i)Thought:\s*(.+?)(?:Action:|Final Answer:|$)`)
	actionPattern      = regexp.MustCompile(`(?i)Action:\s*(.+?)(?:Action Input:|$)`)
	actionInputPattern = regexp.MustCompile(`(?i)Action Input:\s*(.+?)(?:Thought:|Observation:|Final Answer:|$)`)
	finalAnswerPattern = regexp.MustCompile(`(?i)Final Answer:\s*(.+)`)
)

// ParseOutput 解析 LLM 输出
func ParseOutput(output string) (*ParsedOutput, error) {
	result := &ParsedOutput{}

	// 清理输出
	output = strings.TrimSpace(output)

	// 提取 Thought
	if matches := thoughtPattern.FindStringSubmatch(output); len(matches) > 1 {
		result.Thought = strings.TrimSpace(matches[1])
	}

	// 提取 Final Answer
	if matches := finalAnswerPattern.FindStringSubmatch(output); len(matches) > 1 {
		result.FinalAnswer = strings.TrimSpace(matches[1])
		return result, nil
	}

	// 提取 Action
	if matches := actionPattern.FindStringSubmatch(output); len(matches) > 1 {
		result.Action = strings.TrimSpace(matches[1])
	}

	// 提取 Action Input
	if matches := actionInputPattern.FindStringSubmatch(output); len(matches) > 1 {
		inputStr := strings.TrimSpace(matches[1])
		// 尝试解析为 JSON
		result.ActionInput = make(map[string]any)
		if err := json.Unmarshal([]byte(inputStr), &result.ActionInput); err != nil {
			// 如果不是有效 JSON，尝试提取 JSON 部分
			jsonStart := strings.Index(inputStr, "{")
			jsonEnd := strings.LastIndex(inputStr, "}")
			if jsonStart != -1 && jsonEnd != -1 && jsonEnd > jsonStart {
				jsonStr := inputStr[jsonStart : jsonEnd+1]
				if err := json.Unmarshal([]byte(jsonStr), &result.ActionInput); err != nil {
					// 如果还是失败，将整个输入作为单一参数
					result.ActionInput["input"] = inputStr
				}
			} else {
				result.ActionInput["input"] = inputStr
			}
		}
	}

	return result, nil
}
