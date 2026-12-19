package api

import (
	"database/sql"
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
LEFT JOIN synopsis_contents c ON c.work_type = w.type AND c.work_id = w.id`+worksWhere+`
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
LEFT JOIN synopsis_contents c ON c.work_type = w.type AND c.work_id = w.id`+worksWhere+`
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
	genre := query.Get("genre") // 任意。完全一致で絞り込む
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

	// findWork の analysis_count は同じ JOIN で数えた件数なので、絞り込みなしならそのまま total に使う
	total := wk.AnalysisCount
	if genre != "" {
		if err := s.db.QueryRowContext(ctx, `
SELECT COUNT(*) FROM synopsis_contents c
WHERE c.work_type = ? AND c.work_id = ? AND c.genre = ?`, typ, id, genre).Scan(&total); err != nil {
			writeInternalError(w, err)
			return
		}
	}

	// タブ用: 絞り込みに関係なく、この作品の考察に出るジャンルを初出順で
	genres := []string{}
	grows, err := s.db.QueryContext(ctx, `
SELECT c.genre FROM synopsis_contents c
WHERE c.work_type = ? AND c.work_id = ? AND c.genre <> ''
GROUP BY c.genre ORDER BY MIN(c.id)`, typ, id)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	defer grows.Close()
	for grows.Next() {
		var g string
		if err := grows.Scan(&g); err != nil {
			writeInternalError(w, err)
			return
		}
		genres = append(genres, g)
	}
	if err := grows.Err(); err != nil {
		writeInternalError(w, err)
		return
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT c.id, c.title, c.genre FROM synopsis_contents c
WHERE c.work_type = ?1 AND c.work_id = ?2 AND (?3 = '' OR c.genre = ?3)
ORDER BY c.id LIMIT ?4 OFFSET ?5`, typ, id, genre, limit, offset)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	defer rows.Close()

	work := WorkCard{WorkRef: WorkRef{Type: wk.Type, ID: wk.ID, Title: wk.Title}, Image: wk.Image}
	items := []AnalysisContentSummary{}
	for rows.Next() {
		c := AnalysisContentSummary{Work: work}
		if err := rows.Scan(&c.ID, &c.Title, &c.Genre); err != nil {
			writeInternalError(w, err)
			return
		}
		items = append(items, c)
	}
	if err := rows.Err(); err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "genres": genres, "total": total, "limit": limit, "offset": offset})
}

// GET /api/v1/analysis-contents/featured 注目の考察
func (s *Server) getFeaturedAnalysisContent(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), worksCTE+`,
day AS (
  SELECT CAST(strftime('%s', 'now') AS INTEGER) / 86400 AS day_index
),
candidates AS (
  SELECT c.id, c.title, c.content, c.url, c.evidence, c.counterargument, c.genre,
         w.type AS work_type, w.id AS work_id, w.title AS work_title,
         w.year AS work_year, w.image AS work_image,
         ROW_NUMBER() OVER (PARTITION BY w.type, w.id ORDER BY c.id) AS content_index,
         COUNT(*) OVER (PARTITION BY w.type, w.id) AS content_count
  FROM synopsis_contents c
  JOIN works w ON w.type = c.work_type AND w.id = c.work_id
  WHERE trim(c.title) <> ''
    AND trim(c.content) <> ''
    AND trim(c.title) <> '全体まとめ'
    AND trim(c.title) <> trim(w.title)
),
daily_candidates AS (
  SELECT candidates.*, day.day_index,
         (day.day_index % content_count) + 1 AS selected_content_index
  FROM candidates CROSS JOIN day
),
one_per_work AS (
  SELECT *
  FROM daily_candidates
  WHERE content_index = selected_content_index
),
ranked AS (
  SELECT *,
         ROW_NUMBER() OVER (
           ORDER BY work_id, CASE work_type WHEN 'movie' THEN 0 WHEN 'drama' THEN 1 ELSE 2 END
         ) - 1 AS work_index,
         COUNT(*) OVER () AS work_count
  FROM one_per_work
)
SELECT id, title, content, url, evidence, counterargument, genre,
       work_type, work_id, work_title, work_year, work_image, day_index, work_index, work_count
FROM ranked
ORDER BY (work_index - ((day_index * 6) % work_count) + work_count) % work_count
LIMIT 6`)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	defer rows.Close()

	items := []map[string]any{}
	for rows.Next() {
		var id, workID int64
		var title, content, url, evidence, counterargument, genre string
		var workType, workTitle, workYear, workImage string
		var dayIndex, workIndex, workCount int64
		if err := rows.Scan(
			&id, &title, &content, &url, &evidence, &counterargument, &genre,
			&workType, &workID, &workTitle, &workYear, &workImage,
			&dayIndex, &workIndex, &workCount,
		); err != nil {
			writeInternalError(w, err)
			return
		}

		var year any
		if parsedYear, err := strconv.Atoi(workYear); err == nil {
			year = parsedYear
		}
		var image any
		if workImage != "" {
			image = workImage
		}
		items = append(items, map[string]any{
			"id": id, "title": title, "content": content, "url": url,
			"evidence": evidence, "counterargument": counterargument, "genre": genre,
			"work": map[string]any{
				"type": workType, "id": workID, "title": workTitle, "year": year, "image": image,
			},
		})
	}
	if err := rows.Err(); err != nil {
		writeInternalError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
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
SELECT c.id, w.type, w.id, w.title, w.image,
       c.title, c.genre, c.content, c.url, c.evidence, c.counterargument
FROM synopsis_contents c
JOIN works w ON w.type = c.work_type AND w.id = c.work_id
WHERE c.id = ?`, id).Scan(&c.ID, &c.Work.Type, &c.Work.ID, &c.Work.Title, &image,
		&c.Title, &c.Genre, &c.Content, &url, &c.Evidence, &c.Counterargument)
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
