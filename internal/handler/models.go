package handler

import (
	"encoding/json"
	"net/http"

	cont "stockai2api/internal/const"
)

// ModelObject represents a model in the list response
type ModelObject struct {
	ID            string `json:"id"`
	Object        string `json:"object"`
	OwnedBy       string `json:"owned_by"`
	ContextLength int    `json:"context_length"`
}

// ModelListResponse is the response for /v1/models
type ModelListResponse struct {
	Object string        `json:"object"`
	Data   []ModelObject `json:"data"`
}

// Models handles GET /v1/models
func Models(w http.ResponseWriter, r *http.Request) {
	models := make([]ModelObject, 0, len(cont.ModelMapping))
	for alias := range cont.ModelMapping {
		ctxLen := 131072
		if v, ok := cont.ModelContextLengths[alias]; ok {
			ctxLen = v
		}
		models = append(models, ModelObject{
			ID:            alias,
			Object:        "model",
			OwnedBy:       "stockai",
			ContextLength: ctxLen,
		})
	}

	resp := ModelListResponse{
		Object: "list",
		Data:   models,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
