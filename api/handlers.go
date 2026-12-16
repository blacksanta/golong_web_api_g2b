package api

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
)

// GET /api/v1/works 作品一覧・検索
func (s *Server) listWorks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	typ := query.Get("type")
	if typ != "" && !workTypes[typ] {
		writeError(w, http.StatusBadRequest, "invalid_type", "type must be movie, drama or anime")
		return
	}
	limit, err := intParam(query.Get("limit"), 20, 1, 100)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_parameter", "limit must be an integer between 1 and 100")
		return
	}
	offset, err := intParam(query.Get("offset"), 0, 0, math.MaxInt32)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_parameter", "offset must be a non-negative integer")
		return
	}
	q := likeEscaper.Replace(strings.TrimSpace(query.Get("q")))
	ctx := r.Context()

	var total int
	if err := s.db.QueryRowContext(ctx, worksCTE+` SELECT COUNT(*) FROM works w`+worksWhere, typ, q).Scan(&total); err != nil {
		writeInternalError(w, err)
		return
	}

	rows, err := s.db.QueryContext(ctx, worksCTE+`
SELECT w.type, w.id, w.title, w.year, w.directors, w.genre, w.synopsis, w.image, COUNT(c.id)
FROM works w
LEFT JOIN synopsises s ON s.work_type = w.type AND s.work_id = w.id
LEFT JOIN synopsis_contents c ON c.analysis_id = s.id`+worksWhere+`
GROUP BY w.type, w.id
ORDER BY w.year DESC, w.title ASC, w.type, w.id
LIMIT ?3 OFFSET ?4`, typ, q, limit, offset)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	defer rows.Close()

	items := []Work{}
	for rows.Next() {
		wk, err := scanWork(rows)
		if err != nil {
			writeInternalError(w, err)
			return
		}
		items = append(items, wk)
	}
	if err := rows.Err(); err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "limit": limit, "offset": offset})
}

// intParam は空なら def を返し、整数でない・[min, max] 外ならエラーを返す。
func intParam(v string, def, min, max int) (int, error) {
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, err
	}
	if n < min || n > max {
		return 0, fmt.Errorf("out of range: %d", n)
	}
	return n, nil
}

// GET /api/v1/works/ranking 考察が盛り上がっている作品
func (s *Server) listWorkRanking(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	typ := query.Get("type")
	if typ != "" && !workTypes[typ] {
		writeError(w, http.StatusBadRequest, "invalid_type", "type must be movie, drama or anime")
		return
	}
	q := likeEscaper.Replace(strings.TrimSpace(query.Get("q")))
	limit, err := intParam(query.Get("limit"), 20, 1, 100)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_parameter", "limit must be an integer between 1 and 100")
		return
	}
	offset, err := intParam(query.Get("offset"), 0, 0, math.MaxInt32)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_parameter", "offset must be a non-negative integer")
		return
	}

	ctx := r.Context()

	var total int
	if err := s.db.QueryRowContext(
		ctx,
		worksCTE+` SELECT COUNT(*) FROM works w`+worksWhere,
		typ, q,
	).Scan(&total); err != nil {
		writeInternalError(w, err)
		return
	}

	rows, err := s.db.QueryContext(ctx, worksCTE+`
SELECT w.type, w.id, w.title, w.year, w.directors, w.genre, w.synopsis, w.image, COUNT(c.id)
FROM works w
LEFT JOIN synopsises s ON s.work_type = w.type AND s.work_id = w.id
LEFT JOIN synopsis_contents c ON c.analysis_id = s.id`+worksWhere+`
GROUP BY w.type, w.id
ORDER BY COUNT(c.id) DESC, w.year DESC, w.title ASC, w.type, w.id
LIMIT ?3 OFFSET ?4`, typ, q, limit, offset)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	defer rows.Close()

	items := []Work{}
	for rows.Next() {
		wk, err := scanWork(rows)
		if err != nil {
			writeInternalError(w, err)
			return
		}
		items = append(items, wk)
	}
	if err := rows.Err(); err != nil {
		writeInternalError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items": items, "total": total, "limit": limit, "offset": offset,
	})
}

// GET /api/v1/works/{type}/{id} 作品詳細
func (s *Server) getWork(w http.ResponseWriter, r *http.Request) {
	// TODO: 実装
	http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
}

// GET /api/v1/works/{type}/{id}/analysis 作品の考察
func (s *Server) getWorkAnalysis(w http.ResponseWriter, r *http.Request) {
	// TODO: 実装
	http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
}

// GET /api/v1/works/{type}/{id}/analysis/contents 作品の考察コンテンツ一覧
func (s *Server) listWorkAnalysisContents(w http.ResponseWriter, r *http.Request) {
	// TODO: 実装
	http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
}

// GET /api/v1/analysis-contents/featured 注目の考察
func (s *Server) getFeaturedAnalysisContent(w http.ResponseWriter, r *http.Request) {
	// TODO: 実装
	http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
}

// GET /api/v1/analysis-contents/{id} 考察コンテンツ詳細
func (s *Server) getAnalysisContent(w http.ResponseWriter, r *http.Request) {
	// TODO: 実装
	http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
}
