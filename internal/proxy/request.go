package proxy

import (
	"encoding/json"
	"fmt"
	"strings"

	cont "stockai2api/internal/const"
	"stockai2api/internal/model"

	"github.com/google/uuid"
)

// ConvertRequest converts OpenAI-format request to StockAI format
func ConvertRequest(req *model.ChatCompletionRequest) *model.StockAIRequest {
	chatID := uuid.New().String()
	var stockaiMessages []model.StockAIMessage

	// Collect system message content
	var systemParts []string
	for _, msg := range req.Messages {
		if msg.Role == "system" {
			text := model.ContentToString(msg.Content)
			if text != "" {
				systemParts = append(systemParts, text)
			}
		}
	}
	systemContent := strings.Join(systemParts, "\n")
	systemMerged := false

	for _, msg := range req.Messages {
		if msg.Role == "system" {
			continue
		}

		text := model.ContentToString(msg.Content)
		var parts []interface{}
		if text != "" {
			parts = append(parts, model.StockAITextPart{Type: "text", Text: text})
		}

		sm := model.StockAIMessage{
			ID:    uuid.New().String(),
			Role:  msg.Role,
			Parts: parts,
		}

		// Merge system content into first user message
		if msg.Role == "user" && systemContent != "" && !systemMerged {
			systemMerged = true
			existingText := ""
			var newParts []interface{}
			for _, p := range sm.Parts {
				if tp, ok := p.(model.StockAITextPart); ok && existingText == "" {
					existingText = tp.Text
				} else {
					newParts = append(newParts, p)
				}
			}
			mergedText := fmt.Sprintf("[System Instructions]\n%s\n\n%s", systemContent, existingText)
			sm.Parts = append([]interface{}{model.StockAITextPart{Type: "text", Text: mergedText}}, newParts...)
		}

		// Handle assistant tool_calls
		if msg.Role == "assistant" && len(msg.ToolCalls) > 0 {
			for _, tc := range msg.ToolCalls {
				var input interface{} = map[string]interface{}{}
				if tc.Function.Arguments != "" {
					var parsed interface{}
					if err := json.Unmarshal([]byte(tc.Function.Arguments), &parsed); err == nil {
						input = parsed
					}
				}
				sm.Parts = append(sm.Parts, model.StockAIToolPart{
					Type:       "tool-invocation",
					ToolCallID: tc.ID,
					ToolName:   tc.Function.Name,
					Input:      input,
				})
			}
		}

		if len(sm.Parts) > 0 {
			stockaiMessages = append(stockaiMessages, sm)
		}
	}

	// Find last user message ID
	var lastUserMsgID string
	for i := len(stockaiMessages) - 1; i >= 0; i-- {
		if stockaiMessages[i].Role == "user" {
			lastUserMsgID = stockaiMessages[i].ID
			break
		}
	}
	if lastUserMsgID == "" {
		lastUserMsgID = uuid.New().String()
	}

	// Model mapping
	stockaiModel, ok := cont.ModelMapping[req.Model]
	if !ok {
		stockaiModel = req.Model
	}

	return &model.StockAIRequest{
		ID:             chatID,
		Messages:       stockaiMessages,
		Trigger:        "submit-message",
		MessageID:      lastUserMsgID,
		Model:          stockaiModel,
		WebSearch:      req.WebSearch,
		TargetLanguage: req.TargetLanguage,
		TargetDialect:  req.TargetDialect,
	}
}
