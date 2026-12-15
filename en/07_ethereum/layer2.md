## Layer 2 and Scaling Solutions

Ethereum’s base layer (Layer 1) typically processes about 15–30 transactions per second. When demand rises, fees can make small transactions prohibitively expensive.

Layer 2 networks move much of the computational work off the base layer. Smart contracts on Ethereum handle settlement. The security guarantees depend on how each network publishes data and verifies results.

### Rollups: The Core Technology Behind Layer 2

After early experiments with state channels, sidechains, and Plasma, rollups have become the most widely adopted scaling solution. Ethereum’s roadmap places them at the center of its scaling strategy.

Rollups execute transactions in batches on Layer 2 and publish compressed data to Layer 1. Two main approaches differ in how they verify state changes.

#### Optimistic Rollups

*   **How they work**: Optimistic rollups assume by default that data submitted to Layer 1 is correct. If the data is incorrect, network validators can submit a fraud proof during a challenge period, typically 7 days. If no one challenges the transactions during that period, they are considered final.
*   **Advantages**: EVM compatibility allows existing DApps to migrate with few changes.
*   **Disadvantages**: Withdrawals to Layer 1 must wait through a challenge period of several days.
*   **Notable projects**: **Arbitrum**, **Base** (launched by Coinbase and built on the OP Stack), and **Optimism**. Layer 2 networks’ shares of total value locked (TVL) and transaction volume change rapidly. Consult live dashboards such as L2BEAT and DefiLlama for current figures. A single day’s market share should not be treated as a long-term fact.

#### ZK Rollups

*   **How they work**: ZK rollups use zero-knowledge proofs. When Layer 2 batches transactions, it generates a mathematical proof (a validity proof) that the transactions are valid and the state transition is correct. A smart contract on Layer 1 only needs to verify this proof.
*   **Advantages**: Once Layer 1 verifies the proof, withdrawals do not require a separate fraud-proof challenge period.
*   **Disadvantages**: Generating zero-knowledge proofs requires additional computing resources. The engineering maturity and ecosystem of each general-purpose zkEVM still need to be evaluated individually.
*   **Notable projects**: **zkSync**, **Starknet**, **Scroll**, and others.

*Note: In June 2025, Polygon announced that it would discontinue maintenance of Polygon zkEVM Mainnet Beta. Its sequencer stopped producing blocks on July 1, 2026. Polygon zkEVM remains a useful example of zkEVM technology, but it should no longer be the default choice for new projects.*

### A Key Upgrade: EIP-4844 and Blobs

The Dencun upgrade in March 2024 introduced **EIP-4844 (Proto-Danksharding)**, a milestone in the development of Layer 2.

Before EIP-4844, Layer 2 networks had to store transaction data as `calldata` on Ethereum Layer 1. This consumed expensive block space and required permanent storage. As a result, Layer 2 fees were lower than Layer 1 fees but still too high.

EIP-4844 introduced a new data format, the **blob (binary large object)**.
*   **Temporary storage**: Unlike `calldata`, which remains permanently in the historical record, blob data is retained by consensus nodes for about 18 days (4096 epochs) and then pruned. This gives Layer 2 networks enough time to verify transaction validity.
*   **Separate fee market**: Blobs have their own blob gas fee market and do not compete directly with regular execution transactions for block gas. This generally makes them better suited to publishing rollup data.

Once EIP-4844 went live, rollups that adopted blobs could publish data at a lower cost. Layer 2 fees fell substantially, making high-frequency applications such as social platforms and games more affordable to run.

### Upgrades After Dencun: Pectra, Fusaka, and Glamsterdam

After Dencun laid the groundwork for more efficient Layer 2 networks, the Ethereum community continued to refine the protocol. The **Pectra upgrade**, activated on May 7, 2025, raised the blob throughput target and introduced account abstraction features such as EIP-7702, further improving the experience of using rollups and wallets.

The **Fusaka upgrade** followed on December 3, 2025. Its centerpiece, PeerDAS (Peer Data Availability Sampling), lets nodes verify data availability by sampling only a portion of the blob data. This substantially raises the upper limit on blob throughput and reduces storage and bandwidth requirements for nodes. Together with phased increases in the blob target, PeerDAS further reduced the cost of publishing Layer 2 data.

Next is the **Glamsterdam upgrade**. The official roadmap targets the fourth quarter of 2026, but the mainnet date has yet to be set. Glamsterdam went live on the Sepolia testnet on October 6, 2026. [Activation on the Hoodi testnet](https://blog.ethereum.org/2026/10/22/glamsterdam-hoodi-delay), originally scheduled for October 26, was postponed to allow further study of how EIP-8037 interacts with mainnet smart contracts. The October postponement announcement did not specify a replacement date. Hegotá is planned for 2027. Roadmap targets can change. Consult the official roadmap and client release notes for confirmed dates.

### Summary

Layer 2 has become an important part of the Ethereum ecosystem. As the technology has matured, the industry has broadly endorsed a modular blockchain architecture in which Layer 2 handles execution and Layer 1 handles settlement and data availability. Layer 3 (L3) networks may emerge to provide further scaling tailored to specific applications.
