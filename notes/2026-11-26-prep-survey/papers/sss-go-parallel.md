# Go実装のSSS高速化

## An efficient implementation of Shamir SSS (Hineman et al. 2021)

- Venue: arXiv, 1 citation
- URL: <https://consensus.app/papers/details/w:a9be32a7-31fc-4b1e-9384-9d17ec669c0a/?utm_source=unknown>
- 要旨: SSSはMDS符号を要するが、通常RS符号を使う。MDS条件を外し共有可能なシンボルを限定すれば符号化を単純高速化できる。特にRSの代わりにXORベースのarray codeでさらに高速化。
- 引用点: バイト列処理の算法代替案。XOR化の方向。

## A Modified Shamir SSS With Efficient Encoding (Hineman et al. 2022)

- Venue: IEEE Communications Letters, 26 citations
- URL: <https://consensus.app/papers/details/w:33686a2f-053e-472c-bcd0-73573b6294fe/?utm_source=unknown>
- 要旨: 上記のジャーナル版。MDSを外す提案。
- 引用点: 引用数の多い版としてこちらを引用推奨。

## GoSSamer (Xing et al. 2026)

- Venue: IEEE S&P, 5 citations
- URL: <https://consensus.app/papers/details/w:f7b504e2-9da5-4b1c-8eda-7eca56a14a4c/?utm_source=unknown>
- 要旨: 非同期完全秘密分散/動的プロアクティブ秘密分散の軽量線形通信プロトコル。hash+対称暗号のみ、線形通信、最適耐性、耐量子。hbACSS比95.6%削減等。
- 引用点: Goという名前だがGo言語ではない。混同注意。プロトコル高速化の例としてのみ位置づけ。

## High-Performance Secret Sharing Using LDPC (Wu et al. 2025)

- URL: <https://consensus.app/papers/details/w:039e6718-4ac3-4d60-99ae-6f68810524c0/?utm_source=unknown>
- 要旨: 従来ShamirはO(n^2)補間がボトルネック。LDPCの疎行列・線形時間符号化/復号で生成・再構成とも高速、スケーラブル。
- 引用点: O(n^2)脱却の代替符号化例。

## Parallelizing Shamir's SSS (Arbogast et al. 2018)

- Venue: J. Computing Sciences in Colleges, 5 citations
- URL: <https://consensus.app/papers/details/w:b8a296e5-1d95-45f2-8b92-c3cf6cc1aee7/?utm_source=unknown>
- 要旨: C実装+OpenMPでシェア生成・再結合を並列化。near-linear speedup、weak scaling確認。
- 引用点: goroutine並列との対比用ベースライン。SIMDではなくスレッド並列の代表例。

## Shamir's SSS in Parallel / Implementing SSS in Parallel (Shyu et al. 2018)

- URLs:
- <https://consensus.app/papers/details/w:0b9a85c7-1273-470b-bf50-2990791376f6/?utm_source=unknown>
- <https://consensus.app/papers/details/w:59c8ab90-aac8-4e53-92ea-2ec4b5fb13f7/?utm_source=unknown>
- 要旨: マルチメディア等の大規模秘密向けにCPU逐次/GPU並列実装。GPUがappealing speedup。
- 引用点: データ並列が効くことの証拠。SIMD vs GPU/スレッドの整理に有用。

## 注意: Go言語×SSSの直接先行例は未発見

- 今回6検索の範囲では、Go言語実装のSSS高速化論文はヒットなし。
- GoSSamerはGo言語ではない。
