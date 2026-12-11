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
