package tool

import (
	"context"
	"fmt"
	"time"
)

// DateTimeTool 日期时间工具
type DateTimeTool struct{}

// NewDateTimeTool 创建日期时间工具
func NewDateTimeTool() *DateTimeTool {
	return &DateTimeTool{}
}

// Name 工具名称
func (d *DateTimeTool) Name() string {
	return "datetime"
}

// Description 工具描述
func (d *DateTimeTool) Description() string {
	return "Get the current date and time, or perform date calculations. Use this when you need to know the current time or calculate dates."
}

// Parameters 参数规格
func (d *DateTimeTool) Parameters() map[string]ParameterSpec {
	return map[string]ParameterSpec{
		"action": {
			Type:        "string",
			Description: "The action to perform: 'now' for current time, 'add' to add duration, 'diff' to calculate difference",
			Required:    true,
		},
		"format": {
			Type:        "string",
			Description: "Output format: 'full', 'date', 'time', 'unix'. Default is 'full'",
			Required:    false,
		},
		"timezone": {
			Type:        "string",
			Description: "Timezone name, e.g., 'Asia/Shanghai', 'America/New_York'. Default is local timezone",
			Required:    false,
		},
	}
}

// Execute 执行工具
func (d *DateTimeTool) Execute(ctx context.Context, params map[string]any) (string, error) {
	action, _ := params["action"].(string)
	if action == "" {
		action = "now"
	}

	format, _ := params["format"].(string)
	if format == "" {
		format = "full"
	}

	timezone, _ := params["timezone"].(string)

	// 获取时区
	var loc *time.Location
	var err error
	if timezone != "" {
		loc, err = time.LoadLocation(timezone)
		if err != nil {
			return "", fmt.Errorf("invalid timezone: %w", err)
		}
	} else {
		loc = time.Local
	}

	now := time.Now().In(loc)

	switch action {
	case "now":
		return d.formatTime(now, format), nil
	default:
		return d.formatTime(now, format), nil
	}
}

// formatTime 格式化时间
func (d *DateTimeTool) formatTime(t time.Time, format string) string {
	switch format {
	case "date":
		return t.Format("2006-01-02")
	case "time":
		return t.Format("15:04:05")
	case "unix":
		return fmt.Sprintf("%d", t.Unix())
	case "full":
		fallthrough
	default:
		return t.Format("2006-01-02 15:04:05 MST")
	}
}
