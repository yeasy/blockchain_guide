## Common Attack Vectors

In addition to vulnerabilities in smart contract code, blockchain networks themselves face a range of threats. This section covers some of the most common attack vectors.

### 1. 51% Attack

**Definition**:
An attacker controls more than 50% of the network’s computing power (PoW) or stake (PoS), gaining a degree of control over the ledger.

**Consequences**:
*   **Double spending**: The attacker can build a private chain on which the funds remain unspent. Once the main chain confirms the payment and the attacker receives the goods or services, the attacker broadcasts the longer private chain. It supersedes the main chain, invalidating the original payment and allowing the attacker to spend the same assets twice.
*   **Denial of service**: The attacker can refuse to include transactions from specific addresses in blocks or prevent the network from confirming new blocks.
*   **Rewriting history**: The attacker can roll back recent blocks. For an attacker with more than half the network’s computing power, the cost of rewriting N blocks of history grows roughly linearly with N. However, the absolute cost of catching up with and surpassing the work accumulated over a long period remains prohibitively high. Only for an attacker with less than half the computing power does the probability of success decrease exponentially with depth.

**Limitations**:
*   The attacker **cannot** create assets out of thin air.
*   The attacker **cannot** steal other users’ private keys or transfer their assets.
*   A 51% attack is extremely expensive on large public blockchains such as Bitcoin, but relatively common on small altcoin networks.

### 2. Double-Spending Attack

**Definition**:
Double spending occurs when someone spends the same units of digital currency twice.

**Methods**:
*   **51% attack**: The most comprehensive form of double spending.
*   **Race attack**: The attacker broadcasts two conflicting transactions to the network almost simultaneously, one paying the merchant and the other paying the attacker. If the merchant ships the goods without waiting for enough confirmations, the network may ultimately confirm the payment to the attacker.
*   **Finney attack**: The attacker is a miner who mines a block containing a payment to themselves but withholds the block. The attacker then initiates a payment to a merchant. Once the merchant ships the goods, the attacker broadcasts the previously mined block, invalidating the payment to the merchant.

**Prevention**:
*   **Wait for multiple confirmations**: Merchants should wait for enough block confirmations before delivering goods or services. For Bitcoin, the recommended wait is 6 confirmations.

### 3. Replay Attack

**Definition**:
An attacker intercepts a signed transaction valid on one chain and replays it on another, usually a chain created by a hard fork. The transaction then executes on the second chain as well.

**Scenario**:
Replay attacks are common around hard forks. For example, when ETH and ETC split, without replay protection, a transfer on the ETH chain could also have transferred the equivalent assets on the ETC chain.

**Prevention**:
*   **Chain ID**: Include a unique chain identifier in the transaction data covered by the signature, as in EIP-155, so the transaction is valid only on the intended chain.

### 4. Eclipse Attack

**Definition**:
An attacker controls all of a victim node’s connections to peers, isolating it from the rest of the network.

**Consequences**:
*   The victim sees only a false view of the blockchain that the attacker creates.
*   The attacker can trick the victim into confirming invalid transactions or double spends.

**Prevention**:
*   Maintain a diverse list of peers on each node.
*   Introduce randomness when establishing connections.

### 5. Sybil Attack

**Definition**:
An attacker creates many fake identities (nodes) to gain disproportionate influence over the network or undermine a reputation system.

**Prevention**:
*   **Consensus mechanisms**: PoW requires computing power, and PoS requires capital. Both substantially increase the cost of creating nodes that can influence consensus.
