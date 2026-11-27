# Go SIMD (1.26-27) と etsecd 実装メモ

## Go 1.26 archsimd (verified via fetch)

- Source: <https://go.dev/doc/go1.26> (New experimental simd/archsimd package)
- `GOEXPERIMENT=simd`での有効化
  - amd64のみの対象
  - 128/256/512bit型 (例 Int8x16、Float64x8)の提供
  - APIの不安定性
- 将来他アーキ+portable SIMDの予定
  - 詳細のproposalへの分離 <https://github.com/golang/go/issues/73787>
- 引用点: GoでのSIMD実施新規性の技術的根拠
  - 実験的API制約の明記必要性

## Go 1.27 archsimd (verified via fetch)

- Source: <https://pkg.go.dev/simd/archsimd> (go1.27.4)
- `Uint8x16/32/64.GaloisFieldMul` (`VGF2P8MULB`、CPU Feature AVX512GFNI)
- `GaloisFieldAffineTransform/Inverse` (`VGF2P8AFFINEQB/INVQB`、AVX512GFNI)
- `Uint64x2/4/8.CarrylessMultiply*` (`VPCLMULQDQ`、AVX/AVX2/AVX512VPCLMULQDQ)
- `X86.AVX512GFNI()`等のCPU feature checkの存在
- ARM64 `PMULL` (go1.27.0追加)
- 関連性: GF(2^8)バイト列処理への直接対応
  - string/バイト列パスSIMD化への利用可能性
- 注意: amd64中心の対応範囲
  - arm64 (Apple M5等)でのGFNI相当有無の実機確認必要性

## etsecd pkg/ss/shamir (verified via github_repo fetch)

- Source: <https://github.com/logica0419/etsecd/tree/main/pkg/ss/shamir>
- 既存最適化ありの改造ロジック (request.md由来)
- 本研究の狙い
  - この上へのSIMD化
  - goroutine並列との比較

## 環境 (verified via run_in_terminal)

- `go version go1.27.4 darwin/arm64`の確認
- `Darwin 27.2.0 arm64`の確認
- `Apple M5`の確認
- `GOARCH arm64`の確認
