package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"wryxai/config"
	"wryxai/utils"
)

type AIResponse struct {
	Decision  string `json:"decision"`
	Reason    string `json:"reason"`
	RiskLevel string `json:"risk_level"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ================== 关键：兼容Doubao多种返回 ==================

type DoubaoResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		Text string `json:"text"` // 有些版本用这个
	} `json:"choices"`

	OutputText string `json:"output_text"` // 有些版本直接返回

	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

// ================== 主函数 ==================

func AnalyzeRefund(reason string) (*AIResponse, error) {

	cfg := config.GetConfig()
	modelConfig := cfg.AIModels["doubao"]

	apiKey := os.ExpandEnv(modelConfig.Key)
	apiURL := os.ExpandEnv(modelConfig.URL)
	modelName := modelConfig.Model

	// ✅ 强约束 Prompt（关键）
	prompt := fmt.Sprintf(`
你是退款审核系统。

退款原因：%s

必须返回JSON，不允许解释，不允许markdown。

示例：
{"decision":"approve","reason":"商品损坏","risk_level":"low"}
`, reason)

	reqBody := map[string]interface{}{
		"model": modelName,
		"messages": []Message{
			{Role: "user", Content: prompt},
		},
	}

	jsonData, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonData))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)

	// ❗ 网络错误兜底
	if err != nil {
		return fallback("请求失败: " + err.Error()), nil
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	// ✅ 打印完整返回（调试神器）
	utils.Info("【Doubao完整返回】%s", string(body))

	if resp.StatusCode != 200 {
		return fallback(fmt.Sprintf("HTTP错误: %d", resp.StatusCode)), nil
	}

	// ================== 解析 ==================

	var dbResp DoubaoResponse
	if err := json.Unmarshal(body, &dbResp); err != nil {
		return fallback("JSON解析失败"), nil
	}

	// ❗ API错误
	if dbResp.Error.Message != "" {
		return fallback("API错误: " + dbResp.Error.Message), nil
	}

	// ================== 提取 content（核心兼容） ==================

	content := extractContent(dbResp)

	if content == "" {
		return fallback("无返回内容"), nil
	}

	utils.Info("AI原始content: %s", content)

	// ================== 清洗JSON ==================

	cleaned := cleanJSON(content)
	utils.Info("清洗后JSON: %s", cleaned)

	var result AIResponse
	if err := json.Unmarshal([]byte(cleaned), &result); err != nil {
		return fallback("JSON解析失败: " + content), nil
	}

	// ================== 防御 ==================

	if result.Decision == "" {
		result.Decision = "manual"
	}
	if result.RiskLevel == "" {
		result.RiskLevel = "medium"
	}
	if result.Reason == "" {
		result.Reason = "AI未返回原因"
	}

	return &result, nil
}

// ================== 关键函数 ==================

// 多结构兼容提取
func extractContent(resp DoubaoResponse) string {

	// 优先 choices.message.content
	if len(resp.Choices) > 0 {
		if resp.Choices[0].Message.Content != "" {
			return resp.Choices[0].Message.Content
		}
		if resp.Choices[0].Text != "" {
			return resp.Choices[0].Text
		}
	}

	// fallback
	if resp.OutputText != "" {
		return resp.OutputText
	}

	return ""
}

// JSON清洗（超强版）
func cleanJSON(content string) string {

	content = strings.TrimSpace(content)

	// 去 markdown
	content = strings.ReplaceAll(content, "```json", "")
	content = strings.ReplaceAll(content, "```", "")

	// 提取JSON
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")

	if start >= 0 && end > start {
		return content[start : end+1]
	}

	return content
}

// 统一兜底（永不返回nil）
func fallback(msg string) *AIResponse {
	return &AIResponse{
		Decision:  "manual",
		Reason:    msg,
		RiskLevel: "medium",
	}
}