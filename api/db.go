package api

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// OpenDB は SQLite を読み取り専用で開き、接続できることを確認して返す。
func OpenDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	// sql.Open は接続しないため、ファイル不在や破損はここで検出する
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping db %s: %w", path, err)
	}
	return db, nil
}
