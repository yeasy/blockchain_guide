## How Blockchain Designs Have Evolved

Since its first large-scale use in the Bitcoin network, blockchain technology has found its way into a growing range of distributed ledger applications.

### How Blockchains Have Evolved

Bitcoin uses simple scripts to specify when funds can be spent. Bitcoin Script is deliberately Turing-incomplete. It excludes loops, eliminating the risk that a script will run indefinitely.

Smart contracts allow blockchains to execute more complex business rules. Support for high-level programming languages and access controls extends the range of applications further.

The table compares three common designs.

| Use Case | Function | Smart Contracts | Consensus | Permissions | Type | Performance | Programming Language | Example |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| Digital currency | Bookkeeping | None or limited | PoW | None | Public blockchain | Relatively low | Simple scripts | Bitcoin network |
| Distributed application engine | Smart contracts | Turing-complete | PoS (after the Ethereum Merge in 2022) | None | Public blockchain | Limited | Specialized languages such as Solidity | Ethereum network |
| Permissioned distributed ledger | Business processing | Multiple languages, Turing-complete | Pluggable mechanisms, including CFT and BFT | Supported | Consortium blockchain | Scalable | High-level programming languages | Hyperledger Fabric |

### Blockchains and Distributed Ledgers

![A handwritten double-entry ledger, with debits (Dr) on the left page and credits (Cr) on the right](_images/ledger.jpg)

[Modern double-entry bookkeeping](https://en.wikipedia.org/wiki/Double-entry_bookkeeping) took shape in Italy between the late Middle Ages and the Renaissance and remains central to accounting today. It records both the source and destination of each transaction. The built-in cross-check makes records more reliable and easier to trace, but only within a single set of books. A blockchain gives several parties the same verifiable transaction history. **It extends reconciliation from one ledger to many parties.**

The nodes in a blockchain network can belong to different organizations and need not trust one another. They jointly maintain the data on the chain, and each stores a full or partial copy of the records.

Compared with traditional bookkeeping technologies, blockchain-based distributed ledgers have the following characteristics.

* They maintain an append-only chain that makes changes to confirmed records difficult to conceal.
* They use decentralized consensus, or consensus distributed across multiple centers, without central control.
* They use cryptography to prevent parties from repudiating transactions and to protect transaction integrity. Privacy for users and records has to be designed in separately.

### Types of Blockchains

Based on who can participate, blockchains fall into three categories: public (permissionless), consortium (permissioned), and private.

Anyone can use and help maintain a public blockchain. Participants often use pseudonyms. On public blockchains such as Bitcoin and Ethereum, anyone can inspect the transactions recorded on the ledger.

A central administrator controls access to a private blockchain. Only a small number of insiders can use it, and its information is private. Private blockchains are generally considered to differ little from traditional centralized bookkeeping systems.

A consortium blockchain falls between the two. Several organizations, such as participants in a supply chain or members of a banking consortium, jointly maintain a blockchain. Access requires permission, and the relevant information is protected. Hyperledger Fabric is a typical platform for building such networks.

A hybrid model known as a “permissioned public chain” also exists. Anyone can use the network, but only approved nodes take part in consensus. The [mainnet nodes](https://docs.hedera.com/support/glossary) of Hedera, for example, are run by trusted entities.

Architecturally, most blockchains have at least a network layer, a consensus layer, a smart contract layer, and an application layer. Consortium blockchains often add permission management mechanisms.

Public blockchains allow anyone to verify the ledger independently, but open participation also creates security challenges, and processing transactions at internet scale requires further scaling. Applications such as cryptocurrencies, stablecoins, and decentralized finance run mainly on public blockchains. Consortium blockchains have a known set of participants, which makes it easier to meet enterprise requirements for access control and compliance.

The figure below sketches the relationship between trust and decentralization. In general, greater decentralization increases trust, but the relationship is not linear. Trust often grows rapidly at first as control spreads among more independent parties and key resources become more widely distributed. Beyond a certain point, adding nodes alone does little to improve trust if a few parties still control most of the computing power, stake, development authority, or infrastructure.

![Trust rises quickly with decentralization at first, then levels off (illustrative)](_images/trust_curve.svg)

Blockchains can also be classified by purpose and use case. Currency chains support digital currencies, property rights chains record ownership, and crowdfunding chains support crowdfunding. General-purpose chains serve no single application. Their design must account for a broader range of requirements across different applications.

#### Modular Blockchains

A monolithic blockchain handles execution, settlement, and data availability on a single chain. **Modular blockchains** separate these functions so that individual components can specialize and scale independently. Ethereum rollups, for example, execute transactions on Layer 2 and rely on the main network for settlement and data availability (see [Layer 2 and Scaling](../07_ethereum/layer2.md)). [Celestia](https://celestia.org/what-is-celestia/) specializes in providing data availability to rollups. Polkadot and Cosmos use multichain architectures. The Polkadot relay chain provides shared security to many parachains, and the IBC protocol used in Cosmos connects independent application chains.
