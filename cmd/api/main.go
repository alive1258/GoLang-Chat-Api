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

	"real-time-chat-api/config"
	"real-time-chat-api/internal/ai"
	"real-time-chat-api/internal/auth"
	"real-time-chat-api/internal/database"
	"real-time-chat-api/internal/logger"
	"real-time-chat-api/internal/message"
	"real-time-chat-api/internal/middleware"
	"real-time-chat-api/internal/redis"
	"real-time-chat-api/internal/room"
	"real-time-chat-api/internal/websocket"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	pg, err := database.New(ctx, cfg.DBDSN())
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	defer pg.Close()

	rdb, err := redis.New(ctx, cfg.RedisAddr, cfg.RedisPass, cfg.RedisDB)
	if err != nil {
		log.Fatalf("redis: %v", err)
	}
	defer rdb.Close()

	// --- Ensure AI bot user exists ---
	botUserID, err := ensureBotUser(ctx, pg, cfg.AIBotUsername)
	if err != nil {
		log.Fatalf("ai bot: %v", err)
	}
	logger.Info("ai bot user id=%d username=%s", botUserID, cfg.AIBotUsername)

	// --- Auth ---
	authRepo := auth.NewRepository(pg.Pool)
	authSvc := auth.NewService(authRepo, cfg.JWTSecret, cfg.JWTExpiryHrs)
	authHandler := auth.NewHandler(authSvc)

	// --- Rooms / Messages ---
	roomRepo := room.NewRepository(pg.Pool)
	roomHandler := room.NewHandler(roomRepo)
	msgRepo := message.NewRepository(pg.Pool)
	msgHandler := message.NewHandler(msgRepo)

	// --- AI ---
	llmClient := ai.NewClient(cfg.LLMBaseURL, cfg.LLMAPIKey, cfg.LLMChatModel, cfg.LLMEmbedModel, cfg.LLMEmbedDim)
	aiRepo := ai.NewRepository(pg.Pool)
	aiSvc := ai.NewService(llmClient, aiRepo, botUserID, cfg.AIMaxContextTurns)
	aiHandler := ai.NewHandler(aiSvc)

	// --- WebSocket hub ---
	instanceID := fmt.Sprintf("instance-%d", time.Now().UnixNano())
	hub := websocket.NewHub(rdb, instanceID)
	go hub.Run(ctx)
	wsHandler := websocket.NewHandler(hub, msgRepo, aiSvc)

	// --- Router ---
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	authMW := middleware.Auth(authSvc)
	mux.Handle("POST /api/v1/rooms", authMW(http.HandlerFunc(roomHandler.Create)))
	mux.Handle("GET /api/v1/rooms", authMW(http.HandlerFunc(roomHandler.List)))
	mux.Handle("POST /api/v1/rooms/{id}/join", authMW(http.HandlerFunc(roomHandler.Join)))
	mux.Handle("GET /api/v1/messages", authMW(http.HandlerFunc(msgHandler.List)))

	// AI endpoints
	mux.Handle("GET /api/v1/rooms/{id}/ai", authMW(http.HandlerFunc(aiHandler.GetRoomConfig)))
	mux.Handle("PUT /api/v1/rooms/{id}/ai", authMW(http.HandlerFunc(aiHandler.SetRoomConfig)))
	mux.Handle("POST /api/v1/rooms/{id}/ai/ask", authMW(http.HandlerFunc(aiHandler.Ask)))

	// WebSocket
	mux.Handle("GET /api/v1/ws", authMW(http.HandlerFunc(wsHandler.Connect)))

	srv := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		logger.Info("shutting down...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	logger.Info("server listening on :%s", cfg.ServerPort)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}
}

// ensureBotUser creates the AI bot user if it doesn't exist and returns its ID.
func ensureBotUser(ctx context.Context, pg *database.Postgres, username string) (int64, error) {
	var id int64
	err := pg.Pool.QueryRow(ctx,
		`SELECT id FROM users WHERE username=$1`, username).Scan(&id)
	if err == nil {
		return id, nil
	}
	err = pg.Pool.QueryRow(ctx,
		`INSERT INTO users (username, email, password_hash)
		 VALUES ($1,$2,$3) RETURNING id`,
		username, username+"@ai.local", "!locked!").Scan(&id)
	return id, err
}