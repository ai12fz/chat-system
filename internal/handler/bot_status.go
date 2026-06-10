package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type BotStatusRequest struct {
	BotName    string `json:"bot_name"`
	Status     string `json:"status"`     // 空闲/工作中/卡住/等人
	Task       string `json:"current_task"`
	Progress   string `json:"progress"`   // "80%"
	BlockedBy  string `json:"blocked_by"`
}

type BotStatusHandler struct {
	pool *pgxpool.Pool
}

func NewBotStatus(pool *pgxpool.Pool) *BotStatusHandler {
	return &BotStatusHandler{pool: pool}
}

func (h *BotStatusHandler) Update(w http.ResponseWriter, r *http.Request) {
	var req BotStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"请求格式错误"}`, http.StatusBadRequest)
		return
	}

	_, err := h.pool.Exec(r.Context(), `
		INSERT INTO bot_status (bot_name, status, current_task, progress, blocked_by, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (bot_name) DO UPDATE SET
			status = EXCLUDED.status,
			current_task = EXCLUDED.current_task,
			progress = EXCLUDED.progress,
			blocked_by = EXCLUDED.blocked_by,
			updated_at = NOW()
	`, req.BotName, req.Status, req.Task, req.Progress, req.BlockedBy)
	if err != nil {
		http.Error(w, `{"error":"写入失败"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"time":   time.Now().Format(time.RFC3339),
	})
}
