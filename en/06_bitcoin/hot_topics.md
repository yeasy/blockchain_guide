## Current Issues

### Design Trade-Offs

Bitcoin aims to support a secure, open, distributed digital currency system. Many aspects of the protocol reflect trade-offs made in pursuit of that goal.

* Block capacity: Larger blocks can increase transaction throughput, but they also raise bandwidth, verification, and storage costs for nodes, increasing the risk of centralization. Since SegWit, Bitcoin's consensus rules have imposed a block weight limit of 4,000,000 weight units in place of a simple 1 MB limit.
* Block interval: Shorter block intervals can reduce transaction confirmation times, but they may also lead to more forks and lower network availability.
* Scripting capabilities: A more powerful scripting instruction set offers greater flexibility but also introduces more security risks.

### Forks

Changes to Bitcoin’s consensus rules can affect which transactions and blocks nodes accept. Because nodes upgrade at different times, compatibility matters.

* A **soft fork** tightens the rules. Older nodes still accept blocks that meet the new rules, although they may also accept blocks that upgraded nodes reject.
* A **hard fork** allows blocks that older nodes reject. If both groups continue to extend their own branches, the network can split into two independent chains.

Soft forks ease coordination, but a change that permits previously invalid blocks requires a hard fork.

### Transaction Malleability

Transaction malleability is a design flaw in Bitcoin. It means that a transaction ID can change even after the sender has signed the transaction.

Here is an example of a Bitcoin transaction.

```json
{
  "txid": "f200c37aa171e9687452a2c78f2537f134c307087001745edacb58304053db20",
  "version": 1,
  "locktime": 0,
  "vin": [
    {
      "txid": "21f10dbfb0ff49e2853629517fa176dc00d943f203aae3511288a7dd89280ac2",
      "vout": 0,
      "scriptSig": {
        "asm": "304402204f7fb0b1e0d154db27dbdeeeb8db7b7d3b887a33e712870503438d8be2d66a0102204782a2714215dc0d581e1d435b41bc6eced2c213c9ba0f993e7fcf468bb5d311[ALL] 025840d511c4bc6690916270a54a6e9290fab687f512c18eb2df0428fa69a26299",
        "hex": "47304402204f7fb0b1e0d154db27dbdeeeb8db7b7d3b887a33e712870503438d8be2d66a0102204782a2714215dc0d581e1d435b41bc6eced2c213c9ba0f993e7fcf468bb5d3110121025840d511c4bc6690916270a54a6e9290fab687f512c18eb2df0428fa69a26299"
      },
      "sequence": 4294967295
    }
  ],
  "vout": [
    {
      "value": 0.00167995,
      "n": 0,
      "scriptPubKey": {
        "asm": "OP_DUP OP_HASH160 7c4338dea7964947b3f0954f61ef40502fe8f791 OP_EQUALVERIFY OP_CHECKSIG",
        "hex": "76a9147c4338dea7964947b3f0954f61ef40502fe8f79188ac",
        "type": "pubkeyhash",
        "address": "1CL3KTtkN8KgHAeWMMWfG9CPL3o5FSMU4P"
      }
    }
  ]
}
```

In a legacy non-SegWit transaction, the sender's signature appears in the scriptSig field of a transaction input (vin). It is part of the serialized transaction data to which the txid commits. The transaction ID (txid) is a hash of the serialized transaction data. This creates a problem. An attacker, particularly a signer, can alter scriptSig to change the txid while keeping the transaction valid. For example, negating the S value in an ECDSA signature leaves the signature valid, and the transaction can still propagate. SegWit excludes signatures and other witness data from the txid commitment, resolving the main form of third-party transaction malleability.

A malleability attack can change the transaction ID but leaves the transaction's inputs and outputs unchanged, so an attacker cannot directly steal bitcoin this way. This helps explain why the issue persisted on the Bitcoin network for so long. SegWit activation in 2017 finally addressed the main form of third-party malleability.

Malleability attacks can still cause problems. For example, broadcasting a transaction with a modified ID before the original transaction is confirmed can mislead the parties involved about its status or even enable a denial-of-service attack. In a multisignature transaction, one signer can change the transaction ID, potentially putting other signers' assets at risk. Malleability also complicates the implementation of Bitcoin scaling solutions such as the Lightning Network.

### Scaling and Upgrades

The Bitcoin community has long debated how to scale the network. It ultimately chose to upgrade the technology rather than simply increase block capacity.

#### Segregated Witness (SegWit)

Segregated Witness (SegWit) activated as a soft fork in August 2017. It separated witness data from the legacy transaction serialization, resolving the main form of third-party transaction malleability. It also introduced block weight, increasing the amount of data a block can hold. Actual capacity depends on the proportion of legacy data to witness data in the block. SegWit also paved the way for off-chain solutions such as the Lightning Network.

#### The Taproot Upgrade

In November 2021, the Bitcoin network underwent its largest upgrade since SegWit. Taproot introduced **Schnorr signatures** and **Merkelized Abstract Syntax Trees (MAST)**.
*   **Schnorr signatures** allow multiple signatures to be aggregated into one, improving privacy and efficiency.
*   **MAST** allows complex smart contracts to reveal only the executed branch on-chain, substantially reducing data requirements and improving privacy.

### Ecosystem Developments: Inscriptions and Runes

Bitcoin has long been viewed as “digital gold” and has lacked an application ecosystem comparable to Ethereum's. New protocols that use features introduced by **Taproot** have spurred activity on the Bitcoin network.

*   **Ordinals (Inscriptions)**: In early 2023, Casey Rodarmor proposed ordinal theory, which assigns a number to each satoshi, the smallest unit of bitcoin. Inscribing data on individual satoshis made it possible to issue NFTs on the Bitcoin blockchain. This drew considerable attention and controversy.
*   **Runes**: The earlier BRC-20 protocol caused substantial growth in the UTXO set. Runes, a more efficient native fungible token protocol, launched in 2024 to address that problem and expand Bitcoin's asset issuance capabilities.

These developments have expanded Bitcoin's uses beyond storing value to include hosting data and supporting applications. They have also substantially increased miners' fee revenue, strengthening network security after halvings.

### Regulatory Acceptance: The ETF Era

As blockchain technology has matured, mainstream financial markets have begun to accept Bitcoin.

*   **Spot ETPs/ETFs**: In January 2024, the U.S. Securities and Exchange Commission (SEC) approved the listing and trading of shares in several spot bitcoin exchange-traded products (ETPs). The regulatory decision concerned changes to exchange rules and the framework for product disclosures. It did not constitute SEC approval or endorsement of bitcoin itself. Investors still need to consider the risks of bitcoin and related products.
*   **Regulatory tracking**: Although Bitcoin addresses are anonymous, regulators can effectively trace illicit funds by combining **on-chain analysis** with know-your-customer (KYC) information from regulated exchanges. Bitcoin no longer offers complete anonymity.
