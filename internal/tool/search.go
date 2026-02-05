package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// WebSearchTool 网络搜索工具
type WebSearchTool struct {
	httpClient *http.Client
	// 可以配置不同的搜索 API
	// SerpAPI, DuckDuckGo, Google Custom Search 等
}

// NewWebSearchTool 创建网络搜索工具
func NewWebSearchTool() *WebSearchTool {
	return &WebSearchTool{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Name 工具名称
func (w *WebSearchTool) Name() string {
	return "web_search"
}

// Description 工具描述
func (w *WebSearchTool) Description() string {
	return "Search the web for current information. Use this when you need up-to-date information that might not be in your knowledge base."
}

// Parameters 参数规格
func (w *WebSearchTool) Parameters() map[string]ParameterSpec {
	return map[string]ParameterSpec{
		"query": {
			Type:        "string",
			Description: "The search query",
			Required:    true,
		},
		"num_results": {
			Type:        "number",
			Description: "Number of results to return (default: 5, max: 10)",
			Required:    false,
		},
	}
}

// Execute 执行搜索
func (w *WebSearchTool) Execute(ctx context.Context, params map[string]any) (string, error) {
	query, ok := params["query"].(string)
	if !ok || query == "" {
		return "", fmt.Errorf("query is required")
	}

	numResults := 5
	if n, ok := params["num_results"].(float64); ok && n > 0 {
		numResults = int(n)
		if numResults > 10 {
			numResults = 10
		}
	}

	// 使用 DuckDuckGo Instant Answer API（免费，无需 API Key）
	results, err := w.searchDuckDuckGo(ctx, query, numResults)
	if err != nil {
		return "", fmt.Errorf("search failed: %w", err)
	}

	if results == "" {
		return "No results found for the query.", nil
	}

	return results, nil
}

// searchDuckDuckGo 使用 DuckDuckGo 搜索
func (w *WebSearchTool) searchDuckDuckGo(ctx context.Context, query string, _ int) (string, error) {
	// DuckDuckGo Instant Answer API
	apiURL := fmt.Sprintf("https://api.duckduckgo.com/?q=%s&format=json&no_html=1", url.QueryEscape(query))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return "", err
	}

	resp, err := w.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result duckDuckGoResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	// 格式化结果
	var output string

	// 如果有摘要答案
	if result.Abstract != "" {
		output += fmt.Sprintf("Summary: %s\n", result.Abstract)
		if result.AbstractSource != "" {
			output += fmt.Sprintf("Source: %s (%s)\n\n", result.AbstractSource, result.AbstractURL)
		}
	}

	// 如果有即时答案
	if result.Answer != "" {
		output += fmt.Sprintf("Answer: %s\n\n", result.Answer)
	}

	// 如果有相关主题
	if len(result.RelatedTopics) > 0 {
		output += "Related information:\n"
		for i, topic := range result.RelatedTopics {
			if i >= 5 {
				break
			}
			if topic.Text != "" {
				output += fmt.Sprintf("- %s\n", topic.Text)
			}
		}
	}

	if output == "" {
		return "No direct answer found. Try rephrasing your query or use more specific terms.", nil
	}

	return output, nil
}

// duckDuckGoResponse DuckDuckGo API 响应
type duckDuckGoResponse struct {
	Abstract       string         `json:"Abstract"`
	AbstractSource string         `json:"AbstractSource"`
	AbstractURL    string         `json:"AbstractURL"`
	Answer         string         `json:"Answer"`
	RelatedTopics  []relatedTopic `json:"RelatedTopics"`
}

type relatedTopic struct {
	Text string `json:"Text"`
	Icon icon   `json:"Icon"`
}

type icon struct {
	URL string `json:"URL"`
}
