## Layer 2 and Scaling Solutions

Ethereum’s base layer (Layer 1) typically processes about 15–30 transactions per second. When demand rises, fees can make small transactions prohibitively expensive. Layer 2 networks were proposed to ease this problem.

Layer 2 networks move much of the computational work off the base layer, and smart contracts on Ethereum handle settlement. Their security depends on whether data is published to the mainnet and how the mainnet verifies execution results.

### Rollups: The Core Technology Behind Layer 2

After early experiments with state channels, sidechains, and Plasma, rollups have become the most widely adopted scaling solution. Ethereum’s roadmap places them at the center of its scaling strategy.

Rollups execute transactions in batches on Layer 2 and publish compressed data to Layer 1. The two main types differ in how they verify state changes.

#### Optimistic Rollups

*   **How they work**: Optimistic rollups assume by default that results submitted to Layer 1 are correct. Validators that find an error can submit a fraud proof during a challenge period. If no one raises a challenge during that period, the results are considered final.
*   **Advantages**: Most are compatible with the Ethereum Virtual Machine (EVM), so existing DApps can migrate with few changes.
*   **Disadvantages**: Withdrawals to Layer 1 must wait until the challenge period ends, which takes about 7 days on most networks.
*   **Notable projects**: **Arbitrum**, **Base** (launched by Coinbase and built on the OP Stack), and **Optimism**. Base has introduced trusted execution environment (TEE) proofs and zero-knowledge proofs. Its [withdrawal window](https://docs.base.org/specifications/transactions/transaction-finality) is now 5 days, or 1 day when both proofs are available.

#### ZK Rollups

*   **How they work**: ZK rollups use zero-knowledge proofs. Each batch of transactions comes with a validity proof that the state transition is correct, and a smart contract on Layer 1 verifies the proof.
*   **Advantages**: No challenge period is needed. Withdrawals can complete once Layer 1 has verified the proof.
*   **Disadvantages**: Generating proofs requires additional computing resources, and security also depends on the proof system and its implementation. Many projects use the BN254 curve for the final proof they submit on-chain. The Ethereum Foundation has [warned that BN254 should be treated as insecure](https://blog.ethereum.org/2026/12/06/bn254-security-warning). See [Zero-Knowledge Proofs](../05_crypto/zkp.md) for details.
*   **Notable projects**: **zkSync**, **Starknet**, **Scroll**, and others.

Value locked, transaction share, and risk assessments change quickly. Consult sites such as [ETHBEAT](https://ethbeat.org/) (formerly L2BEAT) and DefiLlama for current figures.

*Note: In June 2025, Polygon announced that it would discontinue Polygon zkEVM Mainnet Beta. Its sequencer [stopped running on July 3, 2026](https://www.polygon.technology/polygon-zkevm). New projects should not use it.*

### A Key Upgrade: EIP-4844 and Blobs

The Dencun upgrade in March 2024 introduced **EIP-4844 (Proto-Danksharding)**. Before that, Layer 2 networks had to write transaction data to Layer 1 as `calldata`, which consumed expensive block space and was stored permanently. Publishing data therefore made up most of the cost of a Layer 2 transaction.

EIP-4844 introduced a new data format, the **blob (binary large object)**:

*   **Temporary storage**: Consensus nodes keep blob data for about 18 days (4,096 epochs) and then prune it. Unlike `calldata`, it does not remain permanently in the historical record. This gives all parties enough time to download the data and check the Layer 2 state.
*   **Separate fee market**: Blobs have their own blob gas fee market and do not compete with regular transactions for block gas.

Blobs sharply reduced the cost of publishing rollup data, and Layer 2 fees fell substantially as a result.

### Upgrades After Dencun: Pectra, Fusaka, and Glamsterdam

The **Pectra upgrade** (May 7, 2025) raised the target and maximum number of blobs per block from 3/6 to 6/9. It also introduced EIP-7702, which brings features such as batch transactions and gas sponsorship to externally owned accounts.

The **Fusaka upgrade** (December 3, 2025) centers on PeerDAS (Peer Data Availability Sampling). A regular full node stores only about one-eighth of the blob data and uses sampling to confirm that the rest is available, which eases storage and bandwidth requirements. Two later forks that changed only blob parameters raised the target and maximum to 10/15 (December 9, 2025) and 14/21 (January 7, 2026).

The next upgrade is **Glamsterdam**. Its main changes include the following:

*   **EIP-7732** builds proposer-builder separation (ePBS) into the protocol, leaving more time to propagate and execute larger blocks.
*   **EIP-7928** adds block-level access lists, which record the accounts and storage a block touches and make parallel execution easier.
*   **Gas repricing**: EIP-8037, EIP-8038, and related proposals adjust the cost of creating and accessing state. Contracts that rely on fixed gas stipends or hardcoded gas limits may be affected and [should be tested in advance](https://ethereum.org/roadmap/glamsterdam/).

Glamsterdam went live on the Sepolia testnet on October 6, 2026. Activation on the Hoodi testnet, originally scheduled for October 26, was [postponed to December 15](https://blog.ethereum.org/2026/12/01/glamsterdam-hoodi-reschedule) to study how EIP-8037 affects mainnet contracts. [Core developers](https://ethereum-magicians.org/t/all-core-devs-execution-acde-251-december-17-2026/30625) have confirmed January 26, 2027, for mainnet activation. Node operators must upgrade both their execution and consensus clients before then.

Hegotá is planned to follow in 2027 with a focus on post-quantum security. Upgrade dates can change, so check client release notes.

### Summary

Ethereum takes a modular approach to scaling. Layer 2 handles execution, and Layer 1 handles settlement and data availability. Rollups lower transaction fees but bring new risks involving withdrawal delays, proof systems, and sequencers. Evaluate each of these before choosing a network.
