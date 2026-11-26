# Go SIMD (1.26-27) と etsecd 実装メモ

## Go 1.26 archsimd (verified via fetch)

- Source: <https://go.dev/doc/go1.26> (New experimental simd/archsimd package)
- `GOEXPERIMENT=simd` で有効化。amd64のみ。128/256/512bit型 (例 Int8x16, Float64x8)。APIは不安定。
- 将来他アーキ + portable SIMD予定。詳細は proposal <https://github.com/golang/go/issues/73787。>
- 引用点: GoでSIMDをやる新規性の技術的根拠。実験的APIである制約も明記すべき。

## Go 1.27 archsimd (verified via fetch)

- Source: <https://pkg.go.dev/simd/archsimd> (go1.27.4)
- `Uint8x16/32/64.GaloisFieldMul` (`VGF2P8MULB`, CPU Feature AVX512GFNI)
- `GaloisFieldAffineTransform/Inverse` (`VGF2P8AFFINEQB/INVQB`, AVX512GFNI)
- `Uint64x2/4/8.CarrylessMultiply*` (`VPCLMULQDQ`, AVX/AVX2/AVX512VPCLMULQDQ)
- `X86.AVX512GFNI()` 等のCPU feature checkあり。
- ARM64 `PMULL` (go1.27.0追加)。
- 関連性: GF(2^8)バイト列処理に直接対応。string/バイト列パスのSIMD化に使える。
- 注意: amd64中心。arm64 (Apple M5等) ではGFNI相当の有無を実機確認が必要。

## etsecd pkg/ss/shamir (verified via github_repo fetch)

- Source: <https://github.com/logica0419/etsecd/tree/main/pkg/ss/shamir>
- 既存最適化ありの改造ロジック (request.mdより)。
- 本研究はこの上のSIMD化 + goroutine並列との比較を狙う。

## 環境 (verified via run_in_terminal)

- `go version go1.27.4 darwin/arm64`
- `Darwin 27.2.0 arm64`
- `Apple M5`
- `GOARCH arm64`
