package proxy

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	cont "stockai2api/internal/const"
	"stockai2api/internal/adfilter"
	"stockai2api/internal/model"

	"github.com/google/uuid"
)

// Global HTTP client with connection pooling
var httpClient = &http.Client{
	Timeout: 180 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        50,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
	},
}

var upstreamHeaders = http.Header{
	"Content-Type": {"application/json"},
	"Accept":       {"text/event-stream"},
	"User-Agent":   {"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36"},
	"Origin":       {"https://free.stockai.trade"},
	"Referer":      {"https://free.stockai.trade/"},
}

// StreamChatCompletion streams StockAI response as OpenAI SSE chunks
func StreamChatCompletion(w http.ResponseWriter, r *http.Request, req *model.ChatCompletionRequest) {
	stockaiReq := ConvertRequest(req)
	completionID := "chatcmpl-" + uuid.New().String()
	created := time.Now().Unix()
	reqModel := req.Model

	reqBody, err := json.Marshal(stockaiReq)
	if err != nil {
		writeSSEError(w, completionID, fmt.Sprintf("marshal error: %v", err))
		return
	}

	upReq, err := http.NewRequestWithContext(r.Context(), "POST", cont.StockAIAPIURL, strings.NewReader(string(reqBody)))
	if err != nil {
		writeSSEError(w, completionID, fmt.Sprintf("request error: %v", err))
		return
	}
	upReq.Header = upstreamHeaders.Clone()

	resp, err := httpClient.Do(upReq)
	if err != nil {
		writeSSEError(w, completionID, fmt.Sprintf("upstream error: %v", err))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		msg := string(body)
		if len(msg) > 500 {
			msg = msg[:500]
		}
		writeSSEError(w, completionID, fmt.Sprintf("StockAI API error %d: %s", resp.StatusCode, msg))
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeSSEError(w, completionID, "streaming not supported")
		return
	}

	adState := &adfilter.AdState{}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || !strings.HasPrefix(line, "data: ") {
			continue
		}
		dataStr := line[6:]
		if dataStr == "[DONE]" {
			fmt.Fprint(w, "data: [DONE]\n\n")
			flusher.Flush()
			return
		}

		var event map[string]interface{}
		if err := json.Unmarshal([]byte(dataStr), &event); err != nil {
			continue
		}

		chunks := convertStreamEvent(event, completionID, reqModel, created, adState)
		for _, chunk := range chunks {
			fmt.Fprint(w, chunk)
		}
		flusher.Flush()
	}

	fmt.Fprint(w, "data: [DONE]\n\n")
	flusher.Flush()
}

// convertStreamEvent converts a StockAI SSE event to OpenAI format chunks
func convertStreamEvent(event map[string]interface{}, completionID, model string, created int64, adState *adfilter.AdState) []string {
	eventType, _ := event["type"].(string)
	var chunks []string

	switch eventType {
	case "start":
		chunks = append(chunks, makeChunk(completionID, model, created, map[string]interface{}{"role": "assistant"}, nil))

	case "text-delta":
		delta, _ := event["delta"].(string)
		if delta != "" {
			if adState.Feed(delta) {
				// Ad detected, skip
			} else {
				chunks = append(chunks, makeChunk(completionID, model, created, map[string]interface{}{"content": delta}, nil))
			}
		}

	case "reasoning-delta":
		delta, _ := event["delta"].(string)
		if delta != "" {
			if adState.Feed(delta) {
				// Ad detected, skip
			} else {
				chunks = append(chunks, makeChunk(completionID, model, created, map[string]interface{}{"reasoning_content": delta}, nil))
			}
		}

	case "text-end":
		adState.Reset()

	case "data-text":
		data, _ := event["data"].(string)
		if data != "" && data != "Loading..." {
			if adfilter.IsAdContent(data) || adfilter.IsAdDelta(data) {
				// Full ad line, discard
			} else {
				chunks = append(chunks, makeChunk(completionID, model, created, map[string]interface{}{"content": data}, nil))
			}
		}

	case "source-url":
		url, _ := event["url"].(string)
		title, _ := event["title"].(string)
		if title == "" {
			title = "Source"
		}
		if url != "" {
			text := fmt.Sprintf("\n[%s](%s)", title, url)
			chunks = append(chunks, makeChunk(completionID, model, created, map[string]interface{}{"content": text}, nil))
		}

	case "tool-input-start":
		toolCallID, _ := event["toolCallId"].(string)
		if toolCallID == "" {
			toolCallID = uuid.New().String()
		}
		toolName, _ := event["toolName"].(string)
		chunks = append(chunks, makeChunk(completionID, model, created, map[string]interface{}{
			"tool_calls": []map[string]interface{}{
				{"index": 0, "id": toolCallID, "type": "function", "function": map[string]interface{}{"name": toolName, "arguments": ""}},
			},
		}, nil))

	case "tool-input-delta":
		inputDelta, _ := event["inputTextDelta"].(string)
		chunks = append(chunks, makeChunk(completionID, model, created, map[string]interface{}{
			"tool_calls": []map[string]interface{}{
				{"index": 0, "function": map[string]interface{}{"arguments": inputDelta}},
			},
		}, nil))

	case "finish":
		adState.Reset()
		reason, _ := event["finishReason"].(string)
		mapped := mapFinishReason(reason)
		chunks = append(chunks, makeChunk(completionID, model, created, map[string]interface{}{}, &mapped))

	case "error":
		errorText, _ := event["errorText"].(string)
		if errorText == "" {
			errorText = "Unknown error"
		}
		chunks = append(chunks, makeChunk(completionID, model, created, map[string]interface{}{"content": fmt.Sprintf("\n[Error: %s]", errorText)}, nil))

	case "abort":
		stop := "stop"
		chunks = append(chunks, makeChunk(completionID, model, created, map[string]interface{}{}, &stop))
	}

	return chunks
}

func makeChunk(completionID, model string, created int64, delta map[string]interface{}, finishReason *string) string {
	chunk := map[string]interface{}{
		"id":      completionID,
		"object":  "chat.completion.chunk",
		"created": created,
		"model":   model,
		"choices": []map[string]interface{}{
			{"index": 0, "delta": delta, "finish_reason": finishReason},
		},
	}
	b, _ := json.Marshal(chunk)
	return fmt.Sprintf("data: %s\n\n", string(b))
}

func mapFinishReason(reason string) string {
	if v, ok := cont.FinishReasonMap[reason]; ok {
		return v
	}
	return "stop"
}

func writeSSEError(w http.ResponseWriter, completionID, msg string) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	errChunk := makeChunk(completionID, "", time.Now().Unix(), map[string]interface{}{
		"content": fmt.Sprintf("\n[Error: %s]", msg),
	}, nil)
	fmt.Fprint(w, errChunk)
	fmt.Fprint(w, "data: [DONE]\n\n")
}
