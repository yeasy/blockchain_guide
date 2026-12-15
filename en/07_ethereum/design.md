## Key Design Decisions

Ethereum adapts Bitcoin’s design to support general-purpose smart contracts. The main differences concern how contracts run, how the network records state, and how nodes reach consensus.

### Smart Contract Design

#### Execution Environment

The Ethereum Virtual Machine isolates contracts from the host computer. Contract code cannot directly access the local network, file system, or other processes.

Each full node independently executes the transactions in a block to verify the resulting state. This redundancy improves fault tolerance but limits throughput.

#### Programming Languages

Developers write smart contracts in high-level languages such as Solidity. A compiler translates the source into EVM bytecode, and a deployment transaction creates the contract on the blockchain.

*The Merge in 2022 changed who proposes blocks. Execution clients continue to run contract code on full nodes.*

### Transaction Model

Ethereum’s account model gives a contract direct access to its persistent state. Bitcoin tracks individual unspent outputs. The following table compares the two approaches.

| Feature | UTXO model | Account model |
| --- | --- | --- |
| State queries and updates | Look up and spend individual outputs | Read and update account state |
| Storage | Current set of unspent outputs | Account balances, code, and contract storage |
| Programming model | Specify inputs and create outputs | Update balances and contract variables |
| Replay protection | Reject inputs that have already been spent | Check the sender’s nonce |
| Traceability | Follow references from inputs to earlier outputs | Reconstruct changes from transactions and event logs |

### Account Abstraction

Ethereum has long distinguished between externally owned accounts (EOAs), controlled by private keys, and contract accounts (CAs), controlled by code. Only EOAs can initiate transactions, but managing private keys is difficult.

The **ERC-4337** standard introduced account abstraction, which lets users make a smart contract wallet their primary account. This enables several features:
*   **Social recovery**: Users can recover their accounts through trusted contacts without a seed phrase.
*   **Gas sponsorship (Paymaster)**: Applications can pay gas fees on behalf of users, making it easier to get started.
*   **Batch transactions**: A single signature can authorize multiple operations.

These features reduce the burden of managing keys and paying fees directly.

### Consensus

In September 2022, Ethereum completed the Merge, a major upgrade that officially switched its consensus mechanism from proof of work (PoW) to proof of stake (PoS).

Under PoS:
*   **Validators** replaced miners. Becoming a validator requires staking at least 32 ETH.
*   Validators are selected at random to propose new blocks and validate other blocks.
*   Honest validators earn ETH rewards. Malicious behavior such as double-signing results in the loss of staked funds, known as slashing.
*   **Energy consumption fell by more than 99%**, addressing longstanding criticism of PoW’s high energy use.

Block production moved from an average interval of about 13 seconds under PoW to fixed slots of **12 seconds** each.

*Note: In its early years (2015–2022), Ethereum used PoW and the Ethash algorithm. Ethereum has since phased out both entirely.*

### Mitigating Attacks

Ethereum supports a wider variety of transactions, making the network more vulnerable to attacks.

Ethereum’s core approach to mitigating attacks still relies on economic incentives to deter malicious behavior by a minority of participants:

* All transactions require fees to deter DDoS attacks.
* Gas limits the number of instructions a program can execute. Execution stops when the cost would exceed the specified limit, helping guard against malicious contracts.

As a result, attackers must pay a substantial amount of ether to consume the computing resources of EVMs across the network. These limits also make it difficult to disrupt the network with malicious loops or unstable contract code.

### Improving Scalability

Scalability is a key challenge as Ethereum handles growing transaction volumes.

Ethereum’s scaling roadmap has shifted from its early focus on execution sharding to a **rollup-centric** strategy. Scaling now relies primarily on Layer 2 solutions:

*   **Rollups** execute transactions in batches off-chain and publish compressed data to Layer 1. They use validity proofs or a challenge mechanism to verify the results. They include optimistic rollups such as Arbitrum and Optimism and ZK rollups such as zkSync and Starknet.
*   **Proto-Danksharding (EIP-4844)**: The Dencun upgrade in March 2024 introduced blobs, a data type specifically designed to store rollup data. This substantially reduced Layer 2 transaction costs. The Pectra upgrade in May 2025 further raised the target number of blobs per block. The Fusaka upgrade in December 2025 activated PeerDAS (data availability sampling), a key step toward full Danksharding.

The next upgrade on the official roadmap is Glamsterdam, targeted for the fourth quarter of 2026. It is already active on the Sepolia testnet, but the mainnet date has yet to be set. Hegotá is planned for 2027. In the longer term, Ethereum still plans to implement full Danksharding to further increase data availability capacity.
