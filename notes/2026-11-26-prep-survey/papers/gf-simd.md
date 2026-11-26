# GF演算のSIMD高速化

## Efficient galois field arithmetic on SIMD architectures (Bhaskar et al. 2003)

- Venue: ACM SPAA, 34 citations
- URL: <https://consensus.app/papers/details/w:cdce2a73-4dc5-4bf5-ae96-9c55cf5d911e/?utm_source=unknown>
- 要旨: AltiVec 等 SIMD での GF(q)、特に GF(2^k) の高速化。誤り訂正・暗号・DSP が対象。
- 引用点: GF×SIMD の古典的根拠。

## Screaming fast Galois field arithmetic using Intel SIMD (Plank et al. 2013)

- Venue: USENIX FAST, 153 citations
- URL: <https://consensus.app/papers/details/w:9b8c2150-4594-4363-aa45-9b31108e7e31/?utm_source=unknown>
- 別版: <https://consensus.app/papers/details/w:991d273a-7591-40b2-84c4-a6fd78fb5831/?utm_source=unknown> (79 cites, eScholarship)
- 要旨: テーブル/離散対数ではなく128bit SSE で GF 演算。商用CPUで大幅高速化、OSS公開。
- 引用点: バイト列 GF(2^8) 高速化の定番引用。テーブル参照 vs SIMD の対比に使える。

## Galois Field Arithmetics for Linear Network Coding using AVX512 (Günther et al. 2019)

- URL: <https://consensus.app/papers/details/w:33cd81eb-9225-44ec-81a9-b65f6bb176a2/?utm_source=unknown>
- 要旨: GF(16)/GF(256) を AVX512 で実装し libmoepgf に統合。AVX2 基準で大幅スループット向上。GF(2) は XOR のみで速いが線形従属が多い。
- 引用点: AVX512 での GF(256) 実測例。

## Efficient GF arithmetic for linear network coding using hardware SIMD (Günther et al. 2014)

- Venue: NetCod, 12 citations
- URL: <https://consensus.app/papers/details/w:faa81253-86e2-4d23-994b-bf78512b47dc/?utm_source=unknown>
- 要旨: GF(2), GF(4), GF(16), GF(256) を x86/ARM SIMD で実装。スカラ比で x86 最大15倍、ARM 5倍。libmoepgf GPLv2 公開。
- 引用点: SIMD 効果の定量値 (15x/5x) として引用可能。

## Accelerating Galois Field Arithmetic for RS in Storage (Kalcher et al. 2011)

- Venue: IEEE CLUSTER, 20 citations
- URL: <https://consensus.app/papers/details/w:fb2e8241-50b1-4369-97d5-9bdfe7f33bd6/?utm_source=unknown>
- 要旨: 参照テーブルを使わず多項式乗算+剰余で GF(2^16) を SIMD 化。メモリボトルネック回避、CPU/GPGPU で評価。
- 引用点: テーブル回避の設計判断の根拠。

## Optimizing Galois Field Arithmetic for Diverse Architectures (Greenan et al. 2008)

- Venue: MASCOTS, 74 citations
- URL: <https://consensus.app/papers/details/w:f587229d-53c9-4a5b-b724-97e78255647f/?utm_source=unknown>
- 要旨: テーブル法の分析と composite field (GF((2^l)^m)) 提案。キャッシュ追い出し回避、任意大フィールド可。5アーキで相対性能は変動、CPU・メモリ・ field size を考慮せよ。
- 引用点: アーキ依存性の注意点、composite field の代替案。

## その他

- Sandblaster 2.0 GF命令 (Moudgill 2009, 11.5x): <https://consensus.app/papers/details/w:58320d7f-f7b9-4099-8b1e-fde386736c3a/?utm_source=unknown>
- Xtensa SIMD+FLIX で GF(2^8/2^16) RLNC 約400倍 (Acevedo 2018): <https://consensus.app/papers/details/w:4ac6ce46-023f-4150-93b4-673f09b2437d/?utm_source=unknown>
- Fast Exponentiation GF(2^n) 5-7倍 (Doukas 2025): <https://consensus.app/papers/details/w:c116040f-73e8-46de-8b36-e848a64dd42e/?utm_source=unknown>
