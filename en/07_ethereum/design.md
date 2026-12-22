## Key Design Decisions

Ethereum adapts Bitcoin’s design to support general-purpose smart contracts. The main differences concern how contracts run, how the network records state, and how nodes reach consensus.

### Smart Contract Design

#### Execution Environment

The Ethereum Virtual Machine isolates contracts from the host computer. Contract code cannot directly access the local network, file system, or other processes.

Each full node independently executes the transactions in a block to verify the resulting state. This redundancy improves fault tolerance but limits throughput.

#### Programming Languages

Developers write smart contracts in high-level languages such as Solidity. A compiler translates the source into EVM bytecode, and a deployment transaction creates the contract on the blockchain.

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

The protocol fixes the rules for an externally owned account. Its private key must sign every transaction, and the account must pay for gas in its own ether. If the key is lost, the account cannot be recovered. Account abstraction lets contract code define how an account authorizes operations and who pays the fees.

**ERC-4337** requires no change to the consensus protocol. Users sign operations called UserOperations and send them to a separate mempool. A bundler combines them into one transaction and submits it to the EntryPoint contract for execution. Smart contract wallets that follow this standard can offer several features:

* **Social recovery**: Designated contacts can help replace the signing key.
* **Gas sponsorship (Paymaster)**: An application can pay gas fees on behalf of its users.
* **Batch transactions**: A single signature can authorize multiple operations.

**EIP-7702** brings similar features to existing EOAs. Once an account signs an authorization naming a contract address, calls to the account execute that contract’s code. The original private key keeps full control of the account. Authorizing a malicious contract can cost the user everything in it.

### Consensus

Since the Merge in September 2022, Ethereum has used proof of stake (PoS):

* **Validators** replaced miners. A validator needs at least 32 ETH to activate. Since the Pectra upgrade, a single validator can have an effective balance of up to 2,048 ETH.
* Each slot lasts 12 seconds, and 32 slots form an epoch. In every slot, one randomly selected validator proposes a block, and a randomly selected group of validators votes on it. Each active validator votes once per epoch.
* A block is usually finalized after about 15 minutes. To revert a finalized block, an attacker would lose at least one-third of all staked ether.
* Validators earn ETH for performing their duties and lose small amounts when offline. A validator that proposes more than one block in a slot or casts conflicting votes is slashed, losing some or all of its stake.

Before the Merge, Ethereum used PoW with the Ethash algorithm and produced a block about every 13 seconds on average. The move to PoS cut the network’s energy consumption by more than 99%.

### Mitigating Attacks

Anyone can deploy code on Ethereum, which makes the network a target for attacks that abuse its resources. Ethereum relies on economic incentives to deter them:

* Every transaction requires a fee, which makes spam expensive.
* Execution stops as soon as it reaches its gas limit, so a malicious contract cannot tie up nodes with an endless loop.

These mechanisms protect the network. They do not make up for flaws in contract code. For risks at the contract level, see [Smart Contract Vulnerabilities](../05_crypto/smart_contract_vulns.md).

### Improving Scalability

Ethereum’s scaling roadmap has shifted from its early focus on execution sharding to a **rollup-centric** strategy. Rollups execute transactions in batches off-chain, and the mainnet provides settlement and data availability. The Dencun, Pectra, and Fusaka upgrades successively increased the blob capacity available to rollups.

The mainnet itself is also scaling. Fusaka raised the clients’ default block gas limit to 60 million. Glamsterdam will introduce block-level access lists, which help nodes verify transactions in parallel. The longer-term goal is full Danksharding.

For details on how rollups work and the status of these upgrades, see [Layer 2 and Scaling Solutions](layer2.md).
