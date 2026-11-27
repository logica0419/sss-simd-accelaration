# sss-simd-accelaration

査読なし国内学会向け予稿ワークスペース。Go BenchmarkTest で SIMD 加速を検証し、LaTeX で予稿を書く。

## Layout

- `notes/YYYY-MM-DD-slug/NOTE.md` — `notes/template.md` をコピーして作る。1作業=1フォルダ、日付 prefix 必須。既存 NOTE.md は追記せず新規フォルダを切る
- `experiments/<method>/` — 比較対象ごとのパッケージ。実装 `*.go` と計測 `*_test.go` のみ。新手法は新パッケージで追加
- `experiments/results/*.txt` — 生ログ。append-only、直接編集・上書き禁止。notes と同名 slug で紐付け
- `paper/` — `main.tex` + `refs.bib` + `fig/`。生成物 PDF はコミットしない

## Rules

- メモ・報告は Markdown、予稿は LaTeX。slides は Google Slides のため本リポジトリでは扱わない
- 実験条件 (Go version、CPU、OS、`-count`) を NOTE.md と results ログに残す
- Consensus MCP は Free プラン (月30コール) のため、検索は `consensus-search` skill 経由でのみ行う
- このリポジトリは実験リポジトリのため、作業ブランチを切らず `main` で直接作業する
- コミットとプッシュはユーザーの明示的な許可が降りてから行う
