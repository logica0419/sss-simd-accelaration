# Go実装のSSS高速化

## An efficient implementation of Shamir SSS (Hineman et al. 2021)

- Venue: arXiv, 1 citation
- URL: <https://consensus.app/papers/details/w:a9be32a7-31fc-4b1e-9384-9d17ec669c0a/?utm_source=unknown>
- 要旨: SSSでのMDS符号の必要性
  - 通常RS符号の利用
  - MDS条件除外と共有可能シンボル限定による符号化単純高速化
  - RS代替としてのXORベースarray codeによる更なる高速化
- 引用点: バイト列処理の算法代替案
  - XOR化の方向

## A Modified Shamir SSS With Efficient Encoding (Hineman et al. 2022)

- Venue: IEEE Communications Letters, 26 citations
- URL: <https://consensus.app/papers/details/w:33686a2f-053e-472c-bcd0-73573b6294fe/?utm_source=unknown>
- 要旨: 上記のジャーナル版
  - MDS除外の提案
- 引用点: 引用数最多版としての引用推奨

## GoSSamer (Xing et al. 2026)

- Venue: IEEE S&P, 5 citations
- URL: <https://consensus.app/papers/details/w:f7b504e2-9da5-4b1c-8eda-7eca56a14a4c/?utm_source=unknown>
- 要旨: 非同期完全秘密分散/動的プロアクティブ秘密分散の軽量線形通信プロトコル
  - hash+対称暗号のみの構成
  - 線形通信化
  - 最適耐性の実現
  - 耐量子性の付与
  - hbACSS比95.6%削減等
- 引用点: Go言語ではないGoSSamerの混同注意
  - プロトコル高速化例としての位置づけ

## High-Performance Secret Sharing Using LDPC (Wu et al. 2025)

- URL: <https://consensus.app/papers/details/w:039e6718-4ac3-4d60-99ae-6f68810524c0/?utm_source=unknown>
- 要旨: 従来ShamirでのO(n^2)補間のボトルネック化
  - LDPC疎行列・線形時間符号化/復号による生成・再構成高速化
  - スケーラビリティの確保
- 引用点: O(n^2)脱却の代替符号化例

## Parallelizing Shamir's SSS (Arbogast et al. 2018)

- Venue: J. Computing Sciences in Colleges, 5 citations
- URL: <https://consensus.app/papers/details/w:b8a296e5-1d95-45f2-8b92-c3cf6cc1aee7/?utm_source=unknown>
- 要旨: C実装+OpenMPでのシェア生成・再結合の並列化
  - near-linear speedupの確認
  - weak scalingの確認
- 引用点: goroutine並列との対比用ベースライン
  - スレッド並列代表例としての位置づけ

## Shamir's SSS in Parallel / Implementing SSS in Parallel (Shyu et al. 2018)

- URLs:
- <https://consensus.app/papers/details/w:0b9a85c7-1273-470b-bf50-2990791376f6/?utm_source=unknown>
- <https://consensus.app/papers/details/w:59c8ab90-aac8-4e53-92ea-2ec4b5fb13f7/?utm_source=unknown>
- 要旨: マルチメディア等大規模秘密向けのCPU逐次/GPU並列実装
  - GPUでのappealing speedup
- 引用点: データ並列有効性の証拠
  - SIMD対GPU/スレッド整理への利用

## 注意: Go言語×SSS直接先行例の未発見

- 今回6検索範囲でのGo言語実装SSS高速化論文のヒットなし
- Go言語ではないGoSSamer
