# 事前調査 (2026-11-26 prep-survey)

## 目的

- Go SIMDによるシャミア秘密分散高速化の先行研究と新規性を確かめる

## 手順

- request.mdを確認
- consensus-search skillに従い検索計画を立て承認取得 (2回)
- Consensusで文献検索 (7件成功)
- 通常検索でGo SIMD等を補完 (pkg.go.dev, go.dev, Wikipedia, ISA-L, etsecd)
- PDF/MD資料を `papers/` 子フォルダに保存 (5件)
- 環境情報を取得 (go version, uname, sysctl)

## 結果

- Consensusクエリ (page_size=10, フィルタなし):
- `Shamir secret sharing SIMD acceleration`
- `Shamir secret sharing optimization Lagrange interpolation performance` (2回実行)
- `Galois field arithmetic SIMD acceleration finite field`
- `Reed-Solomon erasure coding SIMD AVX512 GFNI optimization`
- `Shamir secret sharing Go implementation performance`
- `Go simd archsimd performance evaluation`
- 使用済み: 9試行 (7成功、2レート制限)。開始時残予算申告30件
- 保存資料 (`papers/`): `papers/sss-interpolation.md`, `papers/gf-simd.md`, `papers/rs-simd.md`, `papers/sss-go-parallel.md`, `papers/go-simd.md`
- 環境: `go version go1.27.4 darwin/arm64`, `Darwin 27.2.0 arm64`, `Apple M5`, `GOARCH arm64`
- Bench flags: 未実行

## 結論

- 新規性は認められる。7件の文献検索範囲では Go+SIMD+秘密分散の直接先行例は未検出。Go の新規 API による GF(2^8) 直接対応が差分になる。
- 程度は限定される。算法自体は既知の転用であり、測定・比較による実証型の新規性になる。
- バイト列 GF(2^8) 経路を主軸にすべき。単一 Lagrange 補間は NTT が大規模で優位であり、SIMD の効果はバイト列側で大きい。
- 科学的研究として成立する。条件は統制された計測と比較対象の明示である。
- 非 SIMD 高速化研究は baseline と設計判断に直接利用可能。SIMD×算法×並列の分解測定自体に新規性がある。
- 検証済み: `papers/` に5件保存、環境は `go version go1.27.4 darwin/arm64` / `Darwin 27.2.0 arm64` / `Apple M5` / `GOARCH arm64`。Go 1.26 は `GOEXPERIMENT=simd` で `simd/archsimd` を実験導入 (amd64 のみ)。Go 1.27 資料で `GaloisFieldMul` / `GaloisFieldAffineTransform` / `CarrylessMultiply` / `X86.AVX512GFNI` を確認。NTT は事前計算併用で最大92%削減、大規模集約で30分から6秒への短縮の報告あり。
- 推論: Go でやる新規性は時期的なもの。フォーカスは scalar 対 table 対 SIMD、Lagrange 対 NTT、SIMD 対 goroutine 対併用の ablation にすべき。goroutine 比較は有効で、OpenMP near-linear speedup や GPU appealing speedup が傍証になる。
- 引用候補: Shamir 1979 原典、Ferreira 2026 NTT 比較、Voudouris 2024 FFT 優位、Tomescu 2020 大規模化、Plank 2013 GF SIMD 定番、Drucker 2018 GFNI 予測 (1.4倍/1.83倍)、Günther 2014 SIMD 最大15倍、Greenan 2008 アーキ依存性、Hineman 2022 XOR 代替、Arbogast 2018 並列化、Shyu 2018 GPU 並列、Yu 2023 RS SIMD 類例。詳細は `papers/` の各 MD を参照。

## 次

- `experiments/` にBenchmarkTestを追加し計測
- `paper/main.tex` + `refs.bib` に引用反映

## 参考資料

- `papers/sss-interpolation.md`
- `papers/gf-simd.md`
- `papers/rs-simd.md`
- `papers/sss-go-parallel.md`
- `papers/go-simd.md`
