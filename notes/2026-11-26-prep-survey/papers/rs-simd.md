# RS・GFNI系のSIMD高速化 (SSSバイト列の最類似分野)

## Reed-Solomon Coding Based on Reed-Muller Transform (Yu et al. 2023)

- Venue: IEEE Trans. Computers, 30 citations
- URL: <https://consensus.app/papers/details/w:ae0282ad-80e8-4e30-9fce-959d1cfeeb65/?utm_source=unknown>
- 要旨: RM変換ベースのRS符号化/消失復号の任意パリティ数への一般化
  - SIMD実装付きでの評価
- 引用点: GF(2^8)バイト列処理のSIMD化の直接類例

## The Comeback of Reed Solomon Codes (Drucker et al. 2018)

- Venue: IEEE ARITH, 8 citations
- URL: <https://consensus.app/papers/details/w:a3ed5b2f-ddf0-4944-8fbb-d621d0a30e1d/?utm_source=unknown>
- 要旨: Intel GF-NI (Ice Lake、AVX512)の機能説明
  - ISA-Lによる予測
  - ベクトル乗算約1.4倍化
  - 符号化1.83倍化
- 引用点: GFNIによる定量予測値
  - Go archsimdのGF系命令の効果予測の根拠

## Software optimization for fast RS codes (Skorokhod et al. 2022)

- URL: <https://consensus.app/papers/details/w:93b75e03-9288-4e22-ad06-6bc4ce86aa2f/?utm_source=unknown>
- 要旨: スカラ/SSSE3/AVX2の3種CODEC
  - OpenJPEG比でのスカラ4.1倍化
  - ベクトル化19.6倍化
  - 動的選択の提案
- 引用点: SIMD化の大幅改善例

## Two Fast Erasure Decoding Algorithms Based on LCH-FFT (Chen et al. 2026)

- Venue: IEEE Trans. Information Theory, 2 citations
- URL: <https://consensus.app/papers/details/w:05a9d9cf-f186-4ef0-b810-0e8aaec9edda/?utm_source=unknown>
- 要旨: LCH-FFTベースの高速消失復号2種
  - O(N log K)/O(N log(N-K))での最良計算量化
  - SIMDシミュレーションでの大幅改善
  - 新補間公式の提示
- 引用点: FFT×SIMDの組み合わせ例

## その他

- Jerasure 2.0マルチスレッド (Arslan 2016)
  - <https://consensus.app/papers/details/w:52a0bc59-5698-47d8-99b9-55ea1d7ceafb/?utm_source=unknown>
- TurboRS FPGA (Ma et al. 2026、ISA-L比52.3%削減)
  - <https://consensus.app/papers/details/w:df5e0ba3-432d-4be2-b800-7b178228cab1/?utm_source=unknown>
- HQC AVX-512+GFNI (Jang et al. 2026)
  - <https://consensus.app/papers/details/w:eb6418c5-8094-4b09-80d3-b0dd4abd1f95/?utm_source=unknown>
