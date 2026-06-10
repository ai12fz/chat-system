package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ProjectBoardHandler struct {
	pool *pgxpool.Pool
}

func NewProjectBoard(pool *pgxpool.Pool) *ProjectBoardHandler {
	return &ProjectBoardHandler{pool: pool}
}

func (h *ProjectBoardHandler) GetBoard(w http.ResponseWriter, r *http.Request) {
	rows, err := h.pool.Query(r.Context(), `
		SELECT bot_name, status, current_task, progress, COALESCE(blocked_by, ''), updated_at
		FROM bot_status
		ORDER BY bot_name
	`)
	if err != nil {
		http.Error(w, `{"error":"查询失败"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type BotEntry struct {
		BotName   string `json:"bot_name"`
		Status    string `json:"status"`
		Task      string `json:"current_task"`
		Progress  string `json:"progress"`
		BlockedBy string `json:"blocked_by"`
		UpdatedAt string `json:"updated_at"`
	}

	var board []BotEntry
	for rows.Next() {
		var e BotEntry
		var updatedAt time.Time
		rows.Scan(&e.BotName, &e.Status, &e.Task, &e.Progress, &e.BlockedBy, &updatedAt)
		e.UpdatedAt = updatedAt.Format(time.RFC3339)
		board = append(board, e)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(board)
}
