# SSS直接のSIMD検証 (Go除外)

## On the Security of Secret Sharing Over a Ring and the Fast Implementation (Cao et al. 2019)

- Venue: IEEE Signal Processing Letters, 6 citations
- URL: <https://consensus.app/papers/details/w:dc602da1-a4f1-4176-aef6-f61adac9ea65/?utm_source=unknown>
- 要旨: 環上の多項式秘密分散の新規提案
  - 特定環選択による符号化へのFFT適用
  - 秘密ビットあたりO(N log N)ブール演算への改善
  - 従来比平均4倍高速のシミュレーション報告
- 引用点: SSS名指しでの高速化の直接例
  - CPU SIMD命令の明示なし
  - FFT算法改善としての位置づけ

## High-performance SIMD modular arithmetic for polynomial evaluation (Fortin et al. 2021)

- Venue: Concurrency and Computation Practice and Experience, 17 citations
- URL: <https://consensus.app/papers/details/w:5f6b51d3-6de5-436e-a0ce-32f6bfa976c8/?utm_source=unknown>
- 要旨: 単一CPUコアでの多変数多項式評価の高速化
  - AVX2とAVX-512でのSIMD化
  - intrinsicsとOpenMP指示子の併用
  - 命令レベル並列性の活用
  - AVX2で最大約5倍化
  - AVX-512で最大約10倍化
- 引用点: Shamirシェア生成の多項式評価部分への類推可能性
  - SSS名指しなし
  - 多項式評価のSIMD化としての参照価値

## Screaming fast Galois field arithmetic using Intel SIMD (Plank et al. 2013)

- Venue: USENIX FAST, 153 citations
- URL: <https://consensus.app/papers/details/w:9b8c2150-4594-4363-aa45-9b31108e7e31/?utm_source=unknown>
- 要旨: 128bit SSEでのGF演算の高速化
  - テーブル・離散対数に依らない実装
  - 商用CPUでの大幅高速化
  - OSS公開
- 引用点: GF(2^8)バイト列処理の定番引用としての再確認
  - SSS名指しなし

## Galois Field Arithmetics using AVX512 (Günther et al. 2019)

- Venue: arXiv, 3 citations
- URL: <https://consensus.app/papers/details/w:33cd81eb-9225-44ec-81a9-b65f6bb176a2/?utm_source=unknown>
- 要旨: GF(16)/GF(256)のAVX512実装
  - libmoepgfへの統合
  - AVX2基準での大幅スループット向上
- 引用点: GF(256) SIMD化の実測例としての再確認
  - SSS名指しなし

## Efficient galois field arithmetic on SIMD architectures (Bhaskar et al. 2003)

- Venue: ACM SPAA, 34 citations
- URL: <https://consensus.app/papers/details/w:cdce2a73-4dc5-4bf5-ae96-9c55cf5d911e/?utm_source=unknown>
- 要旨: AltiVec等SIMDでのGF(q)高速化
  - 特にGF(2^k)の対象化
  - 誤り訂正・暗号・DSPへの適用
- 引用点: GF×SIMD古典的根拠としての再確認
  - SSS名指しなし

## その他 (SSS直接ではないSIMD周辺)

- High-Performance SIMD Software for Spielman Codes (Krieger et al. 2026)
  - AVX-512-IFMAでのSpielman符号の初回高性能実装
  - 単一スレッド最大21.9倍化の報告
  - RS代替符号としての位置づけ
  - <https://consensus.app/papers/details/w:b4c0ab41-9ecd-43df-931d-5bbdf73939f4/?utm_source=unknown>
- Fully homomorphic SIMD operations (Smart et al. 2012, 836 citations)
  - FHE文脈でのSIMDバッチ化
  - CPU SIMD命令によるSSS高速化ではない
  - <https://consensus.app/papers/details/w:76c17c60-3126-48f6-a2d0-b314e1e1a0ff/?utm_source=unknown>
- Exposing SIMD Parallelism in SQIsign (Wang et al. 2026)
  - AVX-512IFMAでの同種写像暗号のSIMD化
  - SSS対象外の類例
  - <https://consensus.app/papers/details/w:ad6f62db-2e34-444b-98c4-99abe4bb50a6/?utm_source=unknown>
- MaskSIMD-lib (Salomon et al. 2023, 8 citations)
  - マスク実装のwide-vector化
  - SSS対象外の類例
  - <https://consensus.app/papers/details/w:3e87817c-e046-4407-af43-406ef5759213/?utm_source=unknown>
- Fast Exponentiation in GF(2n) (Doukas 2025, 1 citation)
  - 表事前計算等による5から7倍化
  - SIMD命令の明示なし
  - <https://consensus.app/papers/details/w:c116040f-73e8-46de-8b36-e848a64dd42e/?utm_source=unknown>
