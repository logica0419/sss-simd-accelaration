# 事前調査 (2026-11-26 prep-survey)

## 目的

- Go SIMDによるシャミア秘密分散高速化の先行研究と新規性を確かめる

## 手順

- request.mdを確認
- consensus-search skillに従い検索計画を立て承認取得 (2回)
- Consensusで文献検索 (8件成功)
- 通常検索でGo SIMD等を補完 (pkg.go.dev, go.dev, Wikipedia, ISA-L, etsecd)
- PDF/MD資料を `papers/` 子フォルダに保存 (6件)
- 環境情報を取得 (go version, uname, sysctl)
- `consensus-search` skillに従い追加検索計画を立て承認取得 (1回)
- ConsensusでGo除外SSS直接SIMDを検索 (1件成功、2件レート制限)
- `papers/sss-simd-direct.md`を追加保存 (1件)

## 結果

- Consensusクエリ (page_size=10、フィルタなし)
  - `Shamir secret sharing SIMD acceleration`
  - `Shamir secret sharing optimization Lagrange interpolation performance` (2回実行)
  - `Galois field arithmetic SIMD acceleration finite field`
  - `Reed-Solomon erasure coding SIMD AVX512 GFNI optimization`
  - `Shamir secret sharing Go implementation performance`
  - `Go simd archsimd performance evaluation`
  - `Shamir secret sharing SIMD vectorized implementation` (レート制限)
  - `secret sharing Galois field SIMD optimization AVX` (成功)
  - `Shamir secret sharing finite field AVX NEON acceleration` (レート制限)
- 使用済み試行の内訳
  - 12試行 (8成功、4レート制限)
  - 開始時残予算申告30件
- 保存資料 (`papers/`)
  - `papers/sss-interpolation.md`
  - `papers/gf-simd.md`
  - `papers/rs-simd.md`
  - `papers/sss-go-parallel.md`
  - `papers/go-simd.md`
  - `papers/sss-simd-direct.md`
- 追加検索の観測事実
  - SSS名指しでのCPU SIMD直接検証の未検出
  - Cao et al. 2019での環上秘密分散へのFFT適用の確認
  - Fortin et al. 2021での多項式評価SIMD化の確認
  - AVX2最大約5倍化の報告
  - AVX-512最大約10倍化の報告
  - Plank et al. 2013等のGF系既存資料との重複確認
- 実行環境
  - `go version go1.27.4 darwin/arm64`
  - `Darwin 27.2.0 arm64`
  - `Apple M5`
  - `GOARCH arm64`
- Bench flagsの未実行

## 結論

- 新規性の認定
  - 8件文献検索範囲でのGo+SIMD+秘密分散直接先行例の未検出
  - Go除外でのSSS名指しCPU SIMD直接検証の未検出
  - Go新規APIによるGF(2^8)直接対応の差分化
- 新規性の限定性
  - 既知転用としての算法自体
  - 測定・比較による実証型としての位置づけ
- 主軸としてのバイト列GF(2^8)経路
  - 大規模単一Lagrange補間でのNTT優位
  - バイト列側でのSIMD効果の大きさ
- 科学的研究としての成立
  - 統制計測の条件化
  - 比較対象の明示
- 非SIMD高速化研究の活用
  - baseline・設計判断への直接利用
  - SIMD×算法×並列の分解測定自体の新規性
- Go除外SIMD×SSSの貢献見通し
  - 初回直接評価としての実証型への限定
  - 算法新規性としての主張の不可
  - 検索範囲限定による相対性の留保
- 並列化所在の整理
  - スレッド・GPU並列での論文存在
    - OpenMP near-linear speedupの報告
    - GPU appealing speedupの報告
  - SIMD命令直結SSS論文の未検出
  - 実装存在のRS・GF系への限定
- 検証済み事実
  - `papers/`への6件保存
  - `go version go1.27.4 darwin/arm64` / `Darwin 27.2.0 arm64` / `Apple M5` / `GOARCH arm64`の実行環境
  - Go 1.26での`GOEXPERIMENT=simd`による`simd/archsimd`実験導入 (amd64のみ)
  - Go 1.27資料での`GaloisFieldMul` / `GaloisFieldAffineTransform` / `CarrylessMultiply` / `X86.AVX512GFNI`確認
  - NTT事前計算併用による最大92%削減の報告
  - 大規模集約での30分から6秒への短縮報告
- 推論
  - Go実施新規性の時期依存性
  - scalar対table対SIMDでのablation
  - Lagrange対NTTでのablation
  - SIMD対goroutine対併用でのablation
  - goroutine比較の有効性
    - OpenMP near-linear speedupによる傍証
    - GPU appealing speedupによる傍証
- 引用候補
  - Shamir 1979原典
  - Ferreira 2026 NTT比較
  - Voudouris 2024 FFT優位
  - Tomescu 2020大規模化
  - Plank 2013 GF SIMD定番
  - Drucker 2018 GFNI予測 (1.4倍/1.83倍)
  - Günther 2014 SIMD最大15倍
  - Greenan 2008アーキ依存性
  - Hineman 2022 XOR代替
  - Arbogast 2018並列化
  - Shyu 2018 GPU並列
  - Yu 2023 RS SIMD類例
  - Cao 2019環上FFT高速化
  - Fortin 2021多項式評価SIMD化
  - 詳細の`papers/`各MDへの分離

## 次

- `experiments/`へのBenchmarkTest追加による計測
- `paper/main.tex` + `refs.bib`への引用反映

## 参考資料

- `papers/sss-interpolation.md`
- `papers/gf-simd.md`
- `papers/rs-simd.md`
- `papers/sss-go-parallel.md`
- `papers/go-simd.md`
- `papers/sss-simd-direct.md`
