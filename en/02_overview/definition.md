## Definitions and Principles

### Definitions

Satoshi Nakamoto’s [*Bitcoin: A Peer-to-Peer Electronic Cash System*](https://bitcoin.org/bitcoin.pdf) describes how Bitcoin records transactions in a chain of blocks. The paper discusses blocks and chains separately without using the term *blockchain*.

As the technology and its standards have evolved, *blockchain* has acquired two related meanings.

In the narrow sense, a blockchain is a data structure. Each block after the first contains a cryptographic digest of its predecessor. These links make changes to earlier records detectable.

In the broader sense, *blockchain* refers to the distributed ledger technology built around this structure. It includes the peer-to-peer network and its protocols, the rules for reaching consensus, mechanisms for security and privacy, and often smart contracts.

### Early Applications

In August 1990, Stuart Haber and W. Scott Stornetta of Bellcore, a research organization spun off from AT&T in 1984, proposed using a chain structure to prevent tampering in their paper “How to Time-Stamp a Digital Document.” Each new timestamp certificate had to include the hash of the preceding certificate. This design can be seen as the earliest prototype of a blockchain.

By July 2005, the open-source version control system Git was using a similar mechanism to link commits to their predecessors.

The first large-scale application of a blockchain came with the launch of Bitcoin in early 2009. Without central administration, the Bitcoin network has kept its main chain running for years and recorded a vast number of transactions. It also experienced serious technical incidents early on, including the value overflow vulnerability in 2010 and the chain fork in 2013. Together, these experiences drove improvements in blockchain validation, compatibility among consensus rules, and the governance of node upgrades.

### Basic Principles

Three concepts describe how a blockchain records changes to a ledger.

* A **transaction** is an operation that changes the ledger’s state, such as a transfer of funds.
* A **block** groups a batch of transactions with related information, including a reference to the preceding block.
* A **chain** links blocks in order, preserving a history of changes to the ledger.

Viewed as a state machine, the ledger moves from one state to the next as nodes apply transactions. When nodes agree on a block and execute its transactions in the same order under the same rules, they arrive at the same state.

The ledger is designed to be append-only. Each block after the first records its predecessor’s hash. Altering an earlier block changes its hash and breaks the link to the next block. Nodes also validate transactions and use a consensus mechanism to determine which chain to follow.

![Example of a blockchain structure](_images/blockchain_example.png)

### How a Blockchain Works in Bitcoin

A user submits a transaction through a Bitcoin client, which broadcasts it to the network. Miners select pending transactions for a candidate block and include the previous block header’s hash in the new header.

Each miner varies a field called the *nonce* and, as needed, other inputs until the block header’s hash falls at or below the network’s target. This search is called *mining*. Each attempt has a small chance of success. A miner that can try more hashes per second has a greater chance of finding the next block.

Finding a qualifying hash takes substantial computation, but other nodes can verify the result quickly. This asymmetry is the basis of **proof of work (PoW)**.

The successful miner broadcasts the block. Other nodes check its proof of work and transactions against the consensus rules. Inclusion in the active chain gives a transaction its first confirmation. Each new block on that branch adds another confirmation and increases the work required to reverse the transaction.

Bitcoin adjusts the target to keep the average interval between blocks near ten minutes. The miner earns the transaction fees in the block plus a subsidy. The subsidy halves every 210,000 blocks, or roughly every four years. The fourth halving, in April 2024, reduced it to 3.125 bitcoins.

Anyone can join the Bitcoin network. Could malicious nodes tamper with blockchain records and undermine the entire system? For example, could they simply refuse to recognize valid candidate blocks produced by others or reject transaction requests from other nodes outright?

Bitcoin nodes check each block against the consensus rules. Among valid branches, they select the chain that would be hardest to recreate, the one with the most cumulative work. To rewrite a confirmed transaction, an attacker would have to redo the proof of work for its block and all subsequent blocks, then catch up with the chain that honest miners continue to extend. Security therefore depends on factors such as the attacker's share of the hash rate, confirmation depth, network propagation, and economic incentives. Node counts alone cannot determine security, nor can a simple geometric formula capture it. In general, the deeper the confirmation, the more costly a chain reorganization becomes. An attacker who sustains a majority of the hash rate can rewrite recent transaction history more reliably.

Even without a majority of the hash rate, an attacker may still pose localized risks through network isolation, transaction censorship, or mining pool concentration. Sustained disruption of consensus on the main chain generally requires a large, ongoing investment in computing power and entails financial losses related to the coin's price, block rewards, and infrastructure.
