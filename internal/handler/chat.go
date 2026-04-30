package handler

import (
	"encoding/json"
	"net/http"

	"stockai2api/internal/config"
	"stockai2api/internal/model"
	"stockai2api/internal/proxy"
)

// ChatCompletions handles POST /v1/chat/completions
func ChatCompletions(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req model.ChatCompletionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":{"message":"Invalid request body","type":"invalid_request_error"}}`, http.StatusBadRequest)
			return
		}

		if req.Stream {
			proxy.StreamChatCompletion(w, r, &req)
		} else {
			// Non-stream: wrap stream output and collect (simple approach)
			// For now, force stream mode as StockAI primarily uses SSE
			proxy.StreamChatCompletion(w, r, &req)
		}
	}
}
