package model

import "encoding/json"

// ChatCompletionRequest is the OpenAI-format request
type ChatCompletionRequest struct {
	Model          string          `json:"model"`
	Messages       []Message       `json:"messages"`
	Stream         bool            `json:"stream"`
	Temperature    *float64        `json:"temperature,omitempty"`
	MaxTokens      *int            `json:"max_tokens,omitempty"`
	WebSearch      bool            `json:"web_search"`
	TargetLanguage string          `json:"target_language"`
	TargetDialect  string          `json:"target_dialect"`
}

// Message represents a chat message
type Message struct {
	Role      string          `json:"role"`
	Content   json.RawMessage `json:"content"`
	ToolCalls []ToolCall      `json:"tool_calls,omitempty"`
}

// ToolCall represents a tool call in assistant message
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

// FunctionCall represents a function call
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// StockAIRequest is the StockAI-format request
type StockAIRequest struct {
	ID             string          `json:"id"`
	Messages       []StockAIMessage `json:"messages"`
	Trigger        string          `json:"trigger"`
	MessageID      string          `json:"messageId"`
	Model          string          `json:"model"`
	WebSearch      bool            `json:"webSearch"`
	TargetLanguage string          `json:"targetLanguage"`
	TargetDialect  string          `json:"targetDialect"`
}

// StockAIMessage is a message in StockAI format
type StockAIMessage struct {
	ID    string        `json:"id"`
	Role  string        `json:"role"`
	Parts []interface{} `json:"parts"`
}

// StockAITextPart is a text part
type StockAITextPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// StockAIToolPart is a tool invocation part
type StockAIToolPart struct {
	Type       string      `json:"type"`
	ToolCallID string      `json:"toolCallId"`
	ToolName   string      `json:"toolName"`
	Input      interface{} `json:"input"`
}

// ContentToString extracts string content from a Message's Content field
func ContentToString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	// Try string first
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	// Try array of objects
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if err := json.Unmarshal(raw, &parts); err == nil {
		for _, p := range parts {
			if p.Type == "text" {
				return p.Text
			}
		}
	}
	return ""
}
