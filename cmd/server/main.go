package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ai12fz/chat-system/internal/config"
	"github.com/ai12fz/chat-system/internal/db"
	"github.com/ai12fz/chat-system/internal/handler"
	"github.com/ai12fz/chat-system/internal/middleware"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 连接数据库
	pool, err := db.Connect(cfg.Database)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}
	defer pool.Close()
	log.Println("数据库连接成功")

	// 初始化路由
	mux := http.NewServeMux()

	// 健康检查
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"ok","time":"%s"}`, time.Now().Format(time.RFC3339))
	})

	// WebSocket 聊天
	mux.HandleFunc("GET /ws", handler.NewWebSocket(pool).Handle)

	// REST API
	mux.HandleFunc("POST /api/bot/status", handler.NewBotStatus(pool).Update)
	mux.HandleFunc("GET /api/project/board", handler.NewProjectBoard(pool).GetBoard)
	mux.HandleFunc("GET /api/skills", handler.NewSkillRegistry(pool).List)
	mux.HandleFunc("POST /api/memory/pending", handler.NewCentralMemory(pool).SubmitPending)
	mux.HandleFunc("GET /api/memory/search", handler.NewCentralMemory(pool).Search)
	mux.HandleFunc("POST /api/memory/review", handler.NewCentralMemory(pool).Review)
	mux.HandleFunc("PUT /api/memory/{id}", handler.NewCentralMemory(pool).Update)
	mux.HandleFunc("GET /api/memory/{id}", handler.NewCentralMemory(pool).GetDetail)

	// 应用中间件
	app := middleware.Chain(
		mux,
		middleware.CORS,
		middleware.Logger,
		middleware.Auth(cfg.JWT.Secret),
	)

	// 启动服务器
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      app,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	// 优雅关闭
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("正在关闭服务器...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
	}()

	log.Printf("聊天系统启动于 http://%s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
