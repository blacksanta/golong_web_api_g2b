# 映画・ドラマ・アニメの「考察」を閲覧できる Web アプリ。

## エンドポイント

ベースパス: `/api/v1`（MVP は読み取り専用、全て `GET`）

| メソッド | パス | 用途 | 画面 |
| --- | --- | --- | --- |
| GET | `/works` | 作品一覧・検索 | 作品検索 / ホーム検索 |
| GET | `/works/ranking` | 考察が盛り上がっている作品 | ホーム |
| GET | `/works/{type}/{id}` | 作品詳細 | 作品詳細 |
| GET | `/works/{type}/{id}/analysis` | 作品の考察 | 作品詳細 |
| GET | `/works/{type}/{id}/analysis/contents` | 作品の考察コンテンツ一覧 | 作品詳細 |
| GET | `/analysis-contents/featured` | 注目の考察 | ホーム |
| GET | `/analysis-contents/{id}` | 考察コンテンツ詳細 | 考察詳細 |

## 画面

`go run .`（リポジトリ直下で起動）後、ブラウザで開く。画面は `web/index.html` 1 枚の SPA（React 不使用、History API でルーティング）。

| パス | 画面 |
| --- | --- |
| `/` | 作品一覧・検索 |
| `/works/{type}/{id}` | 作品詳細 |

画面パスを足すときは `api/server.go` にも `serveIndex` のルートを足す（リロード・直開きで index.html を返すため）。

## 設定（.env）

設定は `.env` に書く（起動時に読み込む）。OS の環境変数が設定済みなら、そちらが優先される。

```sh
cp .env.example .env
```

| 変数 | 既定値 | 説明 |
| --- | --- | --- |
| `PORT` | `8080` | HTTP サーバーの待ち受けポート |
| `DB_PATH` | `data/consideration.db` | SQLite ファイルのパス |

### DB

SQLite（ドライバー: `modernc.org/sqlite`、cgo 不要）を読み取り専用（`mode=ro`）で開く。

- `data/` は `.gitignore` 対象のため、DB ファイルは別途配置する
- DB ファイルが無い・開けない場合はサーバーが起動時にエラー終了する
