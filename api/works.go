package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"
)

// Work は docs/api.md の Work オブジェクト。
type Work struct {
	Type          string   `json:"type"`
	ID            int64    `json:"id"`
	Title         string   `json:"title"`
	Year          *int     `json:"year"`
	Directors     []string `json:"directors"`
	Genre         []string `json:"genre"`
	Synopsis      string   `json:"synopsis"`
	Image         *string  `json:"image"`
	AnalysisCount int      `json:"analysis_count"`
}

// Analysis は作品の考察。JSON 列は DB の値をそのまま埋め込む。
type Analysis struct {
	ID                 int64           `json:"id"`
	Work               WorkRef         `json:"work"`
	Theme              string          `json:"theme"`
	LastInterpretation string          `json:"last_interpretation"`
	Foreshadowing      json.RawMessage `json:"foreshadowing"`
	Statements         json.RawMessage `json:"statements"`
	Summary            string          `json:"summary"`
	References         json.RawMessage `json:"references"` // DB 列は reference
}

type WorkRef struct {
	Type  string `json:"type"`
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

// AnalysisContentSummary は考察コンテンツ一覧・注目の考察の要素。
type AnalysisContentSummary struct {
	ID    int64    `json:"id"`
	Title string   `json:"title"`
	Work  WorkCard `json:"work"`
}

// AnalysisContent は考察コンテンツ（説）の詳細。
type AnalysisContent struct {
	ID              int64    `json:"id"`
	AnalysisID      int64    `json:"analysis_id"`
	Work            WorkCard `json:"work"`
	Title           string   `json:"title"`
	Content         string   `json:"content"`
	URL             *string  `json:"url"`
	Evidence        string   `json:"evidence"`
	Counterargument string   `json:"counterargument"`
}

// WorkCard は WorkRef に image を足したもの（埋め込みで JSON は平ら）。
type WorkCard struct {
	WorkRef
	Image *string `json:"image"`
}

var workTypes = map[string]bool{"movie": true, "drama": true, "anime": true}

// 3 種別の作品テーブルを 1 つにまとめる CTE。
const worksCTE = `WITH works AS (
  SELECT 'movie' AS type, id, title, year, directors, genre, synopsis, image FROM movies
  UNION ALL SELECT 'drama', id, title, year, directors, genre, synopsis, image FROM dramas
  UNION ALL SELECT 'anime', id, title, year, directors, genre, synopsis, image FROM animes
)`

// ?1 = type（空なら全種別）、?2 = LIKE エスケープ済みの検索語（空なら無条件）
const worksWhere = ` WHERE (?1 = '' OR w.type = ?1) AND (?2 = '' OR w.title LIKE '%' || ?2 || '%' ESCAPE '\')`

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// scanWork は type, id, title, year, directors, genre, synopsis, image, analysis_count の順の行を読む。
// 実 DB は SQLite のため year は TEXT、directors は「、」、genre は「・」区切りの TEXT。
func scanWork(rows *sql.Rows) (Work, error) {
	var wk Work
	var year, directors, genre, image string
	if err := rows.Scan(&wk.Type, &wk.ID, &wk.Title, &year, &directors, &genre, &wk.Synopsis, &image, &wk.AnalysisCount); err != nil {
		return wk, err
	}
	if y, err := strconv.Atoi(year); err == nil {
		wk.Year = &y
	}
	wk.Directors = splitList(directors, "、")
	wk.Genre = splitList(genre, "・")
	if image != "" {
		wk.Image = &image
	}
	return wk, nil
}

func splitList(s, sep string) []string {
	if s == "" {
		return []string{}
	}
	return strings.Split(s, sep)
}

// findWork は (type, id) の作品を返す。無ければ sql.ErrNoRows。
func (s *Server) findWork(ctx context.Context, typ string, id int64) (Work, error) {
	rows, err := s.db.QueryContext(ctx, worksCTE+`
SELECT w.type, w.id, w.title, w.year, w.directors, w.genre, w.synopsis, w.image, COUNT(c.id)
FROM works w
LEFT JOIN synopsises s ON s.work_type = w.type AND s.work_id = w.id
LEFT JOIN synopsis_contents c ON c.analysis_id = s.id
WHERE w.type = ?1 AND w.id = ?2
GROUP BY w.type, w.id`, typ, id)
	if err != nil {
		return Work{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return Work{}, err
		}
		return Work{}, sql.ErrNoRows
	}
	return scanWork(rows)
}
