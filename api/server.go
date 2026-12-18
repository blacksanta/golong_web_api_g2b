package api

import (
	"database/sql"
	"net/http"
)

type Server struct {
	db *sql.DB
}

func NewServer(db *sql.DB) *Server {
	return &Server{db: db}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/works", s.listWorks)                                              // 作品一覧・検索
	mux.HandleFunc("GET /api/v1/works/ranking", s.listWorkRanking)                                // 考察が盛り上がっている作品
	mux.HandleFunc("GET /api/v1/works/{type}/{id}", s.getWork)                                    // 作品詳細
	mux.HandleFunc("GET /api/v1/works/{type}/{id}/analysis", s.getWorkAnalysis)                   // 作品の考察
	mux.HandleFunc("GET /api/v1/works/{type}/{id}/analysis/contents", s.listWorkAnalysisContents) // 作品の考察コンテンツ一覧
	mux.HandleFunc("GET /api/v1/analysis-contents/featured", s.getFeaturedAnalysisContent)        // 注目の考察
	mux.HandleFunc("GET /api/v1/analysis-contents/{id}", s.getAnalysisContent)                    // 考察コンテンツ詳細
	mux.Handle("GET /", http.FileServer(http.Dir("web")))
	// SPA の画面 URL は index.html を返し、描画はブラウザ側のルーターに任せる
	mux.HandleFunc("GET /works/{type}/{id}", serveIndex) // 作品詳細
	return mux
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/index.html")
}
