package api

import (
	"database/sql"
	"encoding/json"
	"errors"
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
	// TODO: 実装
	http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
}

// GET /api/v1/works/{type}/{id} 作品詳細
func (s *Server) getWork(w http.ResponseWriter, r *http.Request) {
	typ, id, ok := workPathParams(w, r)
	if !ok {
		return
	}
	wk, err := s.findWork(r.Context(), typ, id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found", "work not found")
		return
	}
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, wk)
}

// GET /api/v1/works/{type}/{id}/analysis 作品の考察
func (s *Server) getWorkAnalysis(w http.ResponseWriter, r *http.Request) {
	typ, id, ok := workPathParams(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	// synopsises は作品テーブルへの外部キーを持たないため、作品の存在はここで確かめる
	wk, err := s.findWork(ctx, typ, id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found", "work not found")
		return
	}
	if err != nil {
		writeInternalError(w, err)
		return
	}

	a := Analysis{Work: WorkRef{Type: wk.Type, ID: wk.ID, Title: wk.Title}}
	var foreshadowing, statements, references string
	err = s.db.QueryRowContext(ctx, `
SELECT id, theme, last_interpretation, foreshadowing, statements, summary, reference
FROM synopsises WHERE work_type = ? AND work_id = ?`, typ, id).
		Scan(&a.ID, &a.Theme, &a.LastInterpretation, &foreshadowing, &statements, &a.Summary, &references)
	// theme が空の行は考察が未作成（実 DB のドラマ）なので、行が無いのと同じ扱い
	if errors.Is(err, sql.ErrNoRows) || (err == nil && a.Theme == "") {
		writeError(w, http.StatusNotFound, "not_found", "analysis not found")
		return
	}
	if err != nil {
		writeInternalError(w, err)
		return
	}
	a.Foreshadowing = json.RawMessage(foreshadowing)
	a.Statements = json.RawMessage(statements)
	a.References = json.RawMessage(references)
	writeJSON(w, http.StatusOK, a)
}

// workPathParams は {type} と {id} を検証する。不正なら 400 を書いて ok=false を返す。
func workPathParams(w http.ResponseWriter, r *http.Request) (typ string, id int64, ok bool) {
	typ = r.PathValue("type")
	if !workTypes[typ] {
		writeError(w, http.StatusBadRequest, "invalid_type", "type must be movie, drama or anime")
		return "", 0, false
	}
	id, ok = pathID(w, r)
	return typ, id, ok
}

// pathID は {id} が 1 以上の整数か検証する。不正なら 400 を書いて ok=false を返す。
func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid_parameter", "id must be a positive integer")
		return 0, false
	}
	return id, true
}

// GET /api/v1/works/{type}/{id}/analysis/contents 作品の考察コンテンツ一覧
func (s *Server) listWorkAnalysisContents(w http.ResponseWriter, r *http.Request) {
	typ, id, ok := workPathParams(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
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
	wk, err := s.findWork(ctx, typ, id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found", "work not found")
		return
	}
	if err != nil {
		writeInternalError(w, err)
		return
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT c.id, c.title FROM synopsis_contents c
JOIN synopsises s ON s.id = c.analysis_id
WHERE s.work_type = ? AND s.work_id = ?
ORDER BY c.id LIMIT ? OFFSET ?`, typ, id, limit, offset)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	defer rows.Close()

	work := WorkCard{WorkRef: WorkRef{Type: wk.Type, ID: wk.ID, Title: wk.Title}, Image: wk.Image}
	items := []AnalysisContentSummary{}
	for rows.Next() {
		c := AnalysisContentSummary{Work: work}
		if err := rows.Scan(&c.ID, &c.Title); err != nil {
			writeInternalError(w, err)
			return
		}
		items = append(items, c)
	}
	if err := rows.Err(); err != nil {
		writeInternalError(w, err)
		return
	}
	// findWork の analysis_count は同じ JOIN で数えた件数なので total に使う
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": wk.AnalysisCount, "limit": limit, "offset": offset})
}

// GET /api/v1/analysis-contents/featured 注目の考察
func (s *Server) getFeaturedAnalysisContent(w http.ResponseWriter, r *http.Request) {
	// TODO: 実装
	http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
}

// GET /api/v1/analysis-contents/{id} 考察コンテンツ詳細
func (s *Server) getAnalysisContent(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var c AnalysisContent
	var image, url string
	err := s.db.QueryRowContext(r.Context(), worksCTE+`
SELECT c.id, c.analysis_id, w.type, w.id, w.title, w.image,
       c.title, c.content, c.url, c.evidence, c.counterargument
FROM synopsis_contents c
JOIN synopsises s ON s.id = c.analysis_id
JOIN works w ON w.type = s.work_type AND w.id = s.work_id
WHERE c.id = ?`, id).Scan(&c.ID, &c.AnalysisID, &c.Work.Type, &c.Work.ID, &c.Work.Title, &image,
		&c.Title, &c.Content, &url, &c.Evidence, &c.Counterargument)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found", "analysis content not found")
		return
	}
	if err != nil {
		writeInternalError(w, err)
		return
	}
	if image != "" {
		c.Work.Image = &image
	}
	if url != "" {
		c.URL = &url
	}
	writeJSON(w, http.StatusOK, c)
}
