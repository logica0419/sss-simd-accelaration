# Shamir 1979 原典と補間高速化

## How to share a secret (Shamir 1979)

- Authors: Adi Shamir, 1979, Communications of the ACM, 15964 citations
- URL: <https://consensus.app/papers/details/w:a7bf2cce-67e6-49b8-9123-71dfedf4a859/?utm_source=unknown>
- 要旨: (k,n)しきい値でのDのn分割
  - k個での復元
  - k-1での情報ゼロ
  - 堅牢な鍵管理の実現
- 関連: 全研究の前提としての引用必須

## Performance Evaluation of Interpolation Techniques in SSS (Ferreira et al. 2026)

- Venue: IEEE Access, 1 citation
- URL: <https://consensus.app/papers/details/w:e0d12ed5-a3c0-4961-8e27-e176f6906a04/?utm_source=unknown>
- 要旨: 有限体対応での7手法のPython実装比較
  - Lagrange、Newton、Neville、Aitken、Barycentric、Vandermonde、FFT/NTTの対象化
  - 大規模再構成でのNTT最速化
  - 事前計算併用での最大92%削減
  - 漸近計算量優位手法の全実験優位
  - クロスオーバーの非観測
  - キャッシュ効果によるメモリ非単調性
- 引用点: 単一補間高速化の最強ベースライン
  - NTT対Lagrange比較表への利用

## Game on (Voudouris et al. 2024)

- Venue: The Computer Journal, 9 citations
- URL: <https://consensus.app/papers/details/w:5baf1ee3-6eb1-40da-a0cd-0928c99ebf82/?utm_source=unknown>
- 要旨: SageMathでのNewton、FFT、Lagrange改良版の比較
  - 速度・効率でのFFT最優位
  - 処理可能シェア数への制限
  - Newton有効説への反証
- 引用点: FFT優位の独立証拠
  - 制限事項記述への利用

## Towards Scalable Threshold Cryptosystems (Tomescu et al. 2020)

- Venue: IEEE S&P, 119 citations
- URL: <https://consensus.app/papers/details/w:216e1bc4-0079-4053-8fc9-484f216bcef9/?utm_source=unknown>
- 要旨: 多点評価でのLagrange係数集約の高速化
  - 13万/26万BLSしきい値署名集約の30分から6秒への短縮
  - VSS/DKGの二次から準線形への改善 (8日から2.3時間)
  - しきい値255からの効果発現
  - 任意Lagrange系への一般化
- 引用点: 大規模kでの算法改善の代表例
  - 集約・多点評価方向としての位置づけ

## その他

- Bezzateev et al. 2020 Newton MFA (17 cites)
  - 係数再計算不要での追加容易
  - <https://consensus.app/papers/details/w:a8373ca5-fb63-4dca-bfb4-b100679beaca/?utm_source=unknown>
- Gupta 2022 FFT O(n log n)
  - <https://consensus.app/papers/details/w:19c8cd9d-d915-481c-a701-d77e778f0e3f/?utm_source=unknown>
- Chabanne et al. 2018 Linear Repairing Codes (16 cites)
  - d+1より多数観測での有利性
  - <https://consensus.app/papers/details/w:69c9b781-a249-43c2-83b8-6dd26228dfeb/?utm_source=unknown>
