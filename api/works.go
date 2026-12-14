package api

import (
	"database/sql"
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
