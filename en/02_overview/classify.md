## Evolution and Classification of Blockchain Technology

Since its first large-scale use in the Bitcoin network, blockchain technology has found its way into a growing range of distributed ledger applications.

### How Blockchains Have Evolved

Bitcoin uses simple scripts to specify when funds can be spent. Bitcoin Script is deliberately Turing-incomplete. It excludes loops, eliminating the risk that a script will run indefinitely.

Smart contracts allow blockchains to execute more complex business rules. Support for high-level programming languages and access controls extends the range of applications further.

The table compares three common designs.

| Use Case | Function | Smart Contracts | Consensus | Permissions | Type | Performance | Programming Language | Example |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| Digital currency | Bookkeeping | None or limited | PoW | None | Public blockchain | Relatively low | Simple scripts | Bitcoin network |
| Distributed application engine | Smart contracts | Turing-complete | PoS (after the Ethereum Merge in 2022) | None | Public blockchain | Limited | Specialized languages | Ethereum network |
| Permissioned distributed ledger | Business processing | Multiple languages, Turing-complete | Pluggable mechanisms, including CFT and BFT | Supported | Consortium blockchain | Scalable | High-level programming languages | Hyperledger Fabric |

### Blockchains and Distributed Ledgers

![A double-entry ledger](_images/ledger.jpg)

[Modern double-entry bookkeeping](https://zh.wikipedia.org/wiki/%E5%A4%8D%E5%BC%8F%E7%B0%BF%E8%AE%B0) first appeared in Renaissance Italy and remains central to accounting today. Double-entry bookkeeping records both the source and destination of each transaction. It was the first method to build reconciliation and verification into bookkeeping, making records more reliable and easier to trace. A blockchain records and protects the complete transaction history.

From this perspective, **a blockchain is the first digital ledger structure with built-in reconciliation**.

More broadly, a blockchain enables decentralized recordkeeping. Participating nodes need not belong to the same organization, and they may or may not trust one another. All nodes jointly maintain the data on the chain, and each stores a full or partial copy of the records.

Compared with traditional bookkeeping technologies, blockchain-based distributed ledgers have the following characteristics.

* They maintain an append-only chain that makes changes to confirmed records difficult to conceal.
* They use decentralized consensus, or consensus distributed across multiple centers, without central control. Implementations distribute operations as widely as practical.
* They use cryptography to prevent parties from repudiating transactions, protect transaction integrity, and preserve the privacy of user information and records as far as possible.

### Types of Blockchains

Based on who can participate, blockchains fall into three categories: public (permissionless), consortium (permissioned), and private.

Anyone can use and help maintain a public blockchain. Participants often use pseudonyms. On public blockchains such as Bitcoin and Ethereum, anyone can inspect the transactions recorded on the ledger.

Adding permission controls makes private and consortium blockchains possible. A hybrid model known as a “permissioned public chain” also exists. Some public blockchains with governing councils or permissioned validator sets, for example, use specific node admission rules to balance performance and security. Algorand officially describes itself as an open, permissionless network and uses Pure Proof-of-Stake consensus. It should not be classified as a permissioned public chain.

A central administrator controls access to a private blockchain. Only a small number of insiders can use it, and its information is private. Private blockchains are generally considered to differ little from traditional centralized bookkeeping systems.

A consortium blockchain falls between the two. Several organizations, such as participants in a supply chain or members of a banking consortium, jointly maintain a blockchain. Access requires permission, and the relevant information is protected. Hyperledger Fabric is one platform for building such networks. Architecturally, most blockchain implementations today have at least a network layer, a consensus layer, a smart contract layer, and an application layer. Consortium blockchains often add permission management mechanisms.

Public blockchains allow independent verification, but open participation also creates security challenges. Processing transactions at internet scale remains difficult. In the near term, many organizations may find it easier to deploy consortium blockchains with a known set of participants.

For most scenarios, the relationship between trust and centralization can be plotted as shown below. In general, greater decentralization increases trust, but the relationship is far from linear. Trust often grows rapidly at first as control spreads among more independent parties and key resources become more widely distributed. Beyond a certain point, adding nodes alone does little to improve trust if a few parties still control most of the computing power, stake, development authority, or infrastructure.

![Trust and degree of decentralization](_images/trust_curve.png)

Blockchains can also be classified by purpose and use case. Currency chains support digital currencies, property rights chains record ownership, and crowdfunding chains support crowdfunding. General-purpose chains serve no single application. Their design must account for a broader range of requirements across different applications.

#### Modular Blockchains

A monolithic blockchain handles execution, settlement, and data availability on a single chain. **Modular blockchains** separate these functions so that individual components can specialize and scale independently. One chain might execute transactions while another makes the transaction data available for verification. Celestia, Polkadot, and Cosmos illustrate different approaches to modular design.
