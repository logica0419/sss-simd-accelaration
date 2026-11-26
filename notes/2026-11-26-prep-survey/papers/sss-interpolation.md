# Shamir 1979 原典と補間高速化

## How to share a secret (Shamir 1979)

- Authors: Adi Shamir, 1979, Communications of the ACM, 15964 citations
- URL: <https://consensus.app/papers/details/w:a7bf2cce-67e6-49b8-9123-71dfedf4a859/?utm_source=unknown>
- 要旨: (k,n) しきい値で D を n 分割、k 個で復元、k-1 では情報ゼロ。堅牢な鍵管理を可能にする。
- 関連: 全研究の前提。引用必須。

## Performance Evaluation of Interpolation Techniques in SSS (Ferreira et al. 2026)

- Venue: IEEE Access, 1 citation
- URL: <https://consensus.app/papers/details/w:e0d12ed5-a3c0-4961-8e27-e176f6906a04/?utm_source=unknown>
- 要旨: Lagrange, Newton, Neville, Aitken, Barycentric, Vandermonde, FFT/NTT の7手法を有限体対応で Python 実装比較。NTT が大規模再構成で最速、事前計算併用で最大92%削減。漸近計算量の良い手法が全実験で優位、クロスオーバーなし。メモリはキャッシュ効果で非単調。
- 引用点: 単一補間高速化の最強ベースライン。NTT vs Lagrange の比較表に使える。

## Game on (Voudouris et al. 2024)

- Venue: The Computer Journal, 9 citations
- URL: <https://consensus.app/papers/details/w:5baf1ee3-6eb1-40da-a0cd-0928c99ebf82/?utm_source=unknown>
- 要旨: SageMath で Newton, FFT, Lagrange 改良版を比較。FFT が速度・効率で最優位、ただし処理可能シェア数に制限。Newton 有効説への反証。
- 引用点: FFT 優位の独立証拠。制限事項の記述に有用。

## Towards Scalable Threshold Cryptosystems (Tomescu et al. 2020)

- Venue: IEEE S&P, 119 citations
- URL: <https://consensus.app/papers/details/w:216e1bc4-0079-4053-8fc9-484f216bcef9/?utm_source=unknown>
- 要旨: 多点評価で Lagrange 係数集約を高速化。13万/26万 BLS しきい値署名集約を30分→6秒。VSS/DKG を二次→準線形化 (8日→2.3時間)。しきい値255から効果、任意の Lagrange 系に一般化。
- 引用点: 大規模 k での算法改善の代表例。単一補間ではなく集約・多点評価の方向。

## その他

- Bezzateev et al. 2020 Newton MFA (17 cites): 係数再計算不要で追加容易。<https://consensus.app/papers/details/w:a8373ca5-fb63-4dca-bfb4-b100679beaca/?utm_source=unknown>
- Gupta 2022 FFT O(n log n): <https://consensus.app/papers/details/w:19c8cd9d-d915-481c-a701-d77e778f0e3f/?utm_source=unknown>
- Chabanne et al. 2018 Linear Repairing Codes (16 cites): d+1 より多く見る方が有利な場合。<https://consensus.app/papers/details/w:69c9b781-a249-43c2-83b8-6dd26228dfeb/?utm_source=unknown>
