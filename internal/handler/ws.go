package handler

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type WebSocket struct {
	pool *pgxpool.Pool
}

func NewWebSocket(pool *pgxpool.Pool) *WebSocket {
	return &WebSocket{pool: pool}
}

func (h *WebSocket) Handle(w http.ResponseWriter, r *http.Request) {
	// TODO: WebSocket upgrade + 消息收发
	w.WriteHeader(http.StatusNotImplemented)
}
