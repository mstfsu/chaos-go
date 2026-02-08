package chaos

import (
	"encoding/json"
	"log"
	"net/http"
)

type AdminHandlers struct {
	config *Config
}

func NewAdminHandlers(config *Config) *AdminHandlers {
	return &AdminHandlers{config: config}
}

func (h *AdminHandlers) HandleEnable(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	h.config.SetEnabled(true)
	log.Println("Chaos injection ENABLED")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "enabled",
		"message": "Chaos injection is now active",
	})
}

func (h *AdminHandlers) HandleDisable(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	h.config.SetEnabled(false)
	log.Println("Chaos injection DISABLED")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "disabled",
		"message": "Chaos injection is now inactive",
	})
}

type ConfigUpdateRequest struct {
	LatencyMinMs int     `json:"latency_min_ms"`
	LatencyMaxMs int     `json:"latency_max_ms"`
	ErrorRate    float64 `json:"error_rate"`
}

func (h *AdminHandlers) HandleConfigUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ConfigUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	h.config.Update(req.LatencyMinMs, req.LatencyMaxMs, req.ErrorRate)
	log.Printf("Config updated: latency=%d-%dms, error_rate=%.2f",
		req.LatencyMinMs, req.LatencyMaxMs, req.ErrorRate)

	snapshot := h.config.Snapshot()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":         "updated",
		"message":        "Chaos configuration updated successfully",
		"latency_min_ms": snapshot.LatencyMinMs,
		"latency_max_ms": snapshot.LatencyMaxMs,
		"error_rate":     snapshot.ErrorRate,
	})
}

func (h *AdminHandlers) HandleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	snapshot := h.config.Snapshot()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"enabled":        snapshot.Enabled,
		"latency_min_ms": snapshot.LatencyMinMs,
		"latency_max_ms": snapshot.LatencyMaxMs,
		"error_rate":     snapshot.ErrorRate,
	})
}

func (h *AdminHandlers) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/chaos/enable", h.HandleEnable)
	mux.HandleFunc("/chaos/disable", h.HandleDisable)
	mux.HandleFunc("/chaos/config", h.HandleConfigUpdate)
	mux.HandleFunc("/chaos/status", h.HandleStatus)
}
