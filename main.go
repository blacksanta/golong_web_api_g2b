package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           newMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		slog.Info("server starting", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown error", "err", err)
		os.Exit(1)
	}
	slog.Info("server stopped")
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/works", listWorks)                                              // 作品一覧・検索
	mux.HandleFunc("GET /api/v1/works/ranking", listWorkRanking)                                // 考察が盛り上がっている作品
	mux.HandleFunc("GET /api/v1/works/{type}/{id}", getWork)                                    // 作品詳細
	mux.HandleFunc("GET /api/v1/works/{type}/{id}/analysis", getWorkAnalysis)                   // 作品の考察
	mux.HandleFunc("GET /api/v1/works/{type}/{id}/analysis/contents", listWorkAnalysisContents) // 作品の考察コンテンツ一覧
	mux.HandleFunc("GET /api/v1/analysis-contents/featured", getFeaturedAnalysisContent)        // 注目の考察
	mux.HandleFunc("GET /api/v1/analysis-contents/{id}", getAnalysisContent)                    // 考察コンテンツ詳細
	return mux
}
