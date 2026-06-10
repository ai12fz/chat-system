package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type CentralMemoryHandler struct {
	pool *pgxpool.Pool
}

func NewCentralMemory(pool *pgxpool.Pool) *CentralMemoryHandler {
	return &CentralMemoryHandler{pool: pool}
}

func (h *CentralMemoryHandler) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	category := r.URL.Query().Get("category")

	query := "SELECT id, title, content, category, tags, version, updated_at FROM central_memory WHERE status = 'approved'"
	var args []interface{}
	argIdx := 1

	if q != "" {
		query += fmt.Sprintf(" AND to_tsvector('simple', content) @@ plainto_tsquery('simple', $%d)", argIdx)
		args = append(args, q)
		argIdx++
	}
	if category != "" {
		query += fmt.Sprintf(" AND category = $%d", argIdx)
		args = append(args, category)
	}
	query += fmt.Sprintf(" ORDER BY updated_at DESC LIMIT $%d", argIdx)
	args = append(args, 20)

	rows, err := h.pool.Query(r.Context(), query, args...)
	if err != nil {
		http.Error(w, `{"error":"查询失败"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type MemoryEntry struct {
		ID        int      `json:"id"`
		Title     string   `json:"title"`
		Content   string   `json:"content"`
		Category  string   `json:"category"`
		Tags      []string `json:"tags"`
		Version   int      `json:"version"`
		UpdatedAt string   `json:"updated_at"`
	}

	var results []MemoryEntry
	for rows.Next() {
		var e MemoryEntry
		var tags string
		var updatedAt time.Time
		rows.Scan(&e.ID, &e.Title, &e.Content, &e.Category, &tags, &e.Version, &updatedAt)
		e.Tags = []string{tags}
		e.UpdatedAt = updatedAt.Format(time.RFC3339)
		results = append(results, e)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"results": results, "total": len(results)})
}

func (h *CentralMemoryHandler) SubmitPending(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title    string   `json:"title"`
		Content  string   `json:"content"`
		Category string   `json:"category"`
		Tags     []string `json:"tags"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"请求格式错误"}`, http.StatusBadRequest)
		return
	}

	var id int
	err := h.pool.QueryRow(r.Context(), `
		INSERT INTO central_memory (title, content, category, tags, source_bot, status)
		VALUES ($1, $2, $3, $4, 'external', 'pending')
		RETURNING id
	`, req.Title, req.Content, req.Category, req.Tags).Scan(&id)

	if err != nil {
		http.Error(w, `{"error":"提交失败"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id": id, "status": "pending", "message": "提交成功，待chaogu-ai审核",
	})
}

func (h *CentralMemoryHandler) Review(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string `json:"action"`
		ID     int    `json:"id"`
		Note   string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"请求格式错误"}`, http.StatusBadRequest)
		return
	}

	status := "rejected"
	if req.Action == "approve" {
		status = "approved"
	}

	_, err := h.pool.Exec(r.Context(), `
		UPDATE central_memory SET status = $1, review_note = $2, reviewer = 'chaogu-ai', approved_at = NOW()
		WHERE id = $3
	`, status, req.Note, req.ID)
	if err != nil {
		http.Error(w, `{"error":"审核失败"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": status})
}

func (h *CentralMemoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.Atoi(idStr)

	var req struct {
		Title   string   `json:"title"`
		Content string   `json:"content"`
		Tags    []string `json:"tags"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"请求格式错误"}`, http.StatusBadRequest)
		return
	}

	var version int
	h.pool.QueryRow(r.Context(), `
		UPDATE central_memory SET title=$1, content=$2, tags=$3, version=version+1, updated_at=NOW()
		WHERE id=$4 RETURNING version
	`, req.Title, req.Content, req.Tags, id).Scan(&version)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "version": version})
}

func (h *CentralMemoryHandler) GetDetail(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"id": idStr})
}
