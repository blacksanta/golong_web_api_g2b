package main

import "net/http"

// GET /api/v1/works 作品一覧・検索
func listWorks(w http.ResponseWriter, r *http.Request) {
	// TODO: 実装
	http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
}

// GET /api/v1/works/ranking 考察が盛り上がっている作品
func listWorkRanking(w http.ResponseWriter, r *http.Request) {
	// TODO: 実装
	http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
}

// GET /api/v1/works/{type}/{id} 作品詳細
func getWork(w http.ResponseWriter, r *http.Request) {
	// TODO: 実装
	http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
}

// GET /api/v1/works/{type}/{id}/analysis 作品の考察
func getWorkAnalysis(w http.ResponseWriter, r *http.Request) {
	// TODO: 実装
	http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
}

// GET /api/v1/works/{type}/{id}/analysis/contents 作品の考察コンテンツ一覧
func listWorkAnalysisContents(w http.ResponseWriter, r *http.Request) {
	// TODO: 実装
	http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
}

// GET /api/v1/analysis-contents/featured 注目の考察
func getFeaturedAnalysisContent(w http.ResponseWriter, r *http.Request) {
	// TODO: 実装
	http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
}

// GET /api/v1/analysis-contents/{id} 考察コンテンツ詳細
func getAnalysisContent(w http.ResponseWriter, r *http.Request) {
	// TODO: 実装
	http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
}
