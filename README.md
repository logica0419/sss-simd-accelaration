# シャミアの秘密分散におけるSIMDを用いた最適化の検証

SCIS2027 査読なし国内学会向け予稿ワークスペース  
Go BenchmarkTest で SIMD 加速を検証し、LaTeX で予稿を書く

## Layout

- `notes/YYYY-MM-DD-slug/NOTE.md`
  - 実験ノート
  - `notes/template.md` をコピーして作る
  - 1作業 = 1フォルダ
- `experiments/<method>/`
  - 比較対象ごとのパッケージ
  - 実装 `*.go` と計測 `*_test.go`
- `experiments/results/`
  - 生ログ
  - append-only、直接編集・上書き禁止
- `paper/`
  - LaTeX 予稿

## Repro

```bash
task bench LOG_NAME=YYYY-MM-DD-slug.txt
# or: go test -bench . -benchmem -count 5 ./experiments/... | tee experiments/results/YYYY-MM-DD-slug.txt
```

```bash
task test
task lint
```

Paper build (TeX Live):

```bash
cd paper
latexmk -pdf main.tex
```

## Rules

- 詳細は `.github/copilot-instructions.md` に従うこと
- Consensus MCPは Free プラン (月30コール) のため `consensus-search` skill なしに呼ばないこと
