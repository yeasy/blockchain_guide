## Common Attack Vectors

In addition to vulnerabilities in smart contract code, blockchain networks themselves face a range of attacks. This section covers some of the most common.

### 1. 51% Attack

**Definition**:
In a PoW network, an attacker who controls more than 50% of the computing power can keep producing a chain with more accumulated work than the honest nodes. In a PoS network, the threshold depends on the protocol. On [Ethereum](https://ethereum.org/developers/docs/consensus-mechanisms/pos/attack-and-defense/), for example, more than 1/3 of the stake is enough to prevent blocks from being finalized, more than 1/2 lets the attacker dominate the fork choice, and 2/3 lets the attacker finalize a chain of their choice alone.

**Consequences**:
*   **Double spending**: The attacker pays a merchant while secretly building a chain that omits the payment. After the merchant sees the payment confirmed and delivers the goods, the attacker publishes the private chain, which has more accumulated work. The original payment becomes invalid, and the same assets can be spent again.
*   **Transaction censorship**: The attacker can refuse to include transactions from specific addresses or refuse to build on blocks produced by other nodes.
*   **Rewriting history**: The attacker can roll back recent blocks. With more than half the computing power, the cost grows roughly linearly with the number of blocks, although overturning work accumulated over a long period remains extremely expensive. With less than half, the probability of success falls exponentially with depth.

**Limitations**:
*   The attacker **cannot** create assets out of thin air. Full nodes reject blocks that break the protocol rules.
*   The attacker **cannot** steal other users’ private keys or forge signatures to transfer their assets.
*   Attacking a large public blockchain such as Bitcoin is extremely expensive, but PoW chains with little computing power have been attacked repeatedly. The [MIT Digital Currency Initiative](https://www.dci.mit.edu/projects/51-percent-attacks) has documented cases such as Vertcoin (December 2019) and Bitcoin Gold (January 2020). Some of the attacks used rented computing power.

### 2. Double-Spending Attack

**Definition**:
Double spending occurs when someone spends the same units of digital currency twice.

**Methods**:
*   **51% attack**: The attacker replaces the main chain with one that has more accumulated work. Even payments with multiple confirmations can become invalid.
*   **Race attack**: The attacker broadcasts two conflicting transactions almost simultaneously, one paying the merchant and the other paying the attacker. If the merchant ships the goods without waiting for confirmation, the transaction that reaches the chain may be the one paying the attacker.
*   **Finney attack**: The attacker is a miner who mines a block containing a payment to themselves but withholds it, then uses the same funds to pay a merchant. Once the merchant ships the goods before the payment is confirmed, the attacker broadcasts the withheld block, invalidating the payment to the merchant.

**Prevention**:
*   **Wait for multiple confirmations**: The [Bitcoin developer documentation](https://developer.bitcoin.org/devguide/payment_processing.html) recommends waiting for at least 6 confirmations for high-value transactions. On PoS chains with finality, such as Ethereum, merchants can wait for the block to be finalized.

### 3. Replay Attack

**Definition**:
An attacker takes a signed transaction that is valid on one chain and submits it unchanged to another, usually a chain created by a hard fork, so that it executes again.

**Scenario**:
Replay attacks are common after hard forks. For example, the hard fork prompted by the 2016 attack on The DAO split Ethereum into ETH and ETC. Transactions had no replay protection at the time, so a transfer on one chain could also move the corresponding assets on the other.

**Prevention**:
*   **Chain ID**: Include a chain identifier in the signed data, as in [EIP-155](https://eips.ethereum.org/EIPS/eip-155), so the transaction is valid only on the intended chain.

### 4. Eclipse Attack

**Definition**:
An attacker controls all of a victim node’s peer connections, isolating it from the rest of the network.

**Consequences**:
*   The victim sees only the transactions and blocks that the attacker lets through.
*   The attacker can [use this to double-spend](https://eprint.iacr.org/2015/263) or make a victim miner waste computing power on an isolated fork. A full node still validates blocks, so the attacker cannot make it accept transactions that break the protocol rules.

**Prevention**:
*   Choose peers from many network ranges and limit the number of connections from any one range.
*   Introduce randomness when establishing connections.

### 5. Sybil Attack

**Definition**:
An attacker creates many fake identities (nodes) to gain disproportionate influence over the network or undermine a reputation system.

**Prevention**:
*   **Consensus mechanisms**: PoW and PoS allocate the right to produce blocks by computing power or stake, not by the number of nodes. Adding identities alone does not increase influence over consensus.
