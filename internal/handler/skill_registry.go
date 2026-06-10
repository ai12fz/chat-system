package handler

import (
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SkillRegistryHandler struct {
	pool *pgxpool.Pool
}

func NewSkillRegistry(pool *pgxpool.Pool) *SkillRegistryHandler {
	return &SkillRegistryHandler{pool: pool}
}

func (h *SkillRegistryHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.pool.Query(r.Context(), `
		SELECT id, name, category, description, role, version, created_at
		FROM skills
		ORDER BY category, name
	`)
	if err != nil {
		http.Error(w, `{"error":"查询失败"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Skill struct {
		ID          int    `json:"id"`
		Name        string `json:"name"`
		Category    string `json:"category"`
		Description string `json:"description"`
		Role        string `json:"role"`
		Version     int    `json:"version"`
		CreatedAt   string `json:"created_at"`
	}

	var skills []Skill
	for rows.Next() {
		var s Skill
		rows.Scan(&s.ID, &s.Name, &s.Category, &s.Description, &s.Role, &s.Version, &s.CreatedAt)
		skills = append(skills, s)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(skills)
}
