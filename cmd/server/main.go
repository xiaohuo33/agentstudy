package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"agentstudy/internal/ai"
	"agentstudy/internal/chat"
	"agentstudy/internal/config"
	"agentstudy/internal/httpapi"
)

func main() {
	logger := log.New(os.Stdout, "agentstudy ", log.LstdFlags|log.Lshortfile)

	cfg := config.Load()
	provider := ai.NewProvider(cfg.AIProvider, logger)
	chatService := chat.NewService(provider)
	api := httpapi.NewServer(chatService, logger)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api.Router(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Printf("server started addr=%s env=%s ai_provider=%s", server.Addr, cfg.AppEnv, cfg.AIProvider)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Printf("server failed error=%v", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	logger.Print("server shutting down")
	if err := server.Shutdown(ctx); err != nil {
		logger.Printf("server shutdown failed error=%v", err)
		os.Exit(1)
	}
	logger.Print("server stopped")
}
