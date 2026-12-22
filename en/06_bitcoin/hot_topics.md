## Current Debates

### Design Trade-Offs

Many aspects of the Bitcoin protocol reflect trade-offs.

* Block capacity: Larger blocks can increase transaction throughput, but they also raise bandwidth, verification, and storage costs for nodes, increasing the risk of centralization.
* Block interval: Shorter block intervals can reduce transaction confirmation times, but they may also lead to more forks.
* Scripting capabilities: A more powerful scripting instruction set offers greater flexibility but also introduces more security risks.

### Forks

Changes to Bitcoin’s consensus rules can affect which transactions and blocks nodes accept. Because nodes upgrade at different times, compatibility matters.

* A **soft fork** tightens the rules. Older nodes still accept blocks that meet the new rules, although they may also accept blocks that upgraded nodes reject.
* A **hard fork** allows blocks that older nodes reject. If both groups continue to extend their own branches, the network can split into two independent chains.

Soft forks ease coordination, but a change that permits previously invalid blocks requires a hard fork.

### Transaction Malleability

Transaction malleability is a flaw in Bitcoin’s original design. A transaction ID (txid) can change even after the sender has signed the transaction.

Here is a legacy (non-SegWit) transaction.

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

The txid of a legacy transaction is a hash of all its serialized data, including the scriptSig field in each input (vin). A signature cannot cover the scriptSig that contains it. Changing scriptSig can therefore change the txid while the transaction remains valid. For example, replacing the S value of an ECDSA signature with N − S, where N is the order of the curve, leaves the signature valid. Since version 0.11.1 in 2015, Bitcoin Core has declined to relay transactions with high S values, but this is relay policy and not a consensus rule. A signer can also sign again and obtain a different txid.

A malleability attack cannot change which outputs a transaction spends or where the money goes, so an attacker cannot directly steal bitcoin this way. Before confirmation, however, a copy with a different txid can mislead the parties about the transaction’s status. A later transaction may also refer to an unconfirmed transaction by its txid, as presigned refund transactions do. If the txid changes, the later transaction becomes invalid. The Lightning Network and similar designs depend on presigned transactions of this kind, so malleability held them back.

SegWit excludes signatures and other witness data from the txid, which resolved the main form of third-party malleability. The fix applies only to transactions that spend SegWit outputs. Transactions that spend legacy outputs can still be affected.

### Scaling and Upgrades

The Bitcoin community has long debated how to scale the network. It ultimately chose technical upgrades over a direct increase in block size.

#### Segregated Witness (SegWit)

Segregated Witness (SegWit) is a soft fork that activated at block 481,824 on August 24, 2017. It separated witness data from the legacy transaction serialization and replaced the 1 MB limit with block weight, increasing the amount of data a block can hold. Actual capacity depends on the proportion of legacy data to witness data. SegWit also paved the way for off-chain solutions such as the Lightning Network.

#### The Taproot Upgrade

Taproot, also a soft fork, activated at block 709,632 on November 14, 2021. It introduced **Schnorr signatures** and **Merkelized Abstract Syntax Trees (MAST)**.

* **Schnorr signatures** let several parties aggregate their public keys and jointly produce one signature. On-chain, it looks the same as an individual’s signature, which saves space and improves privacy.
* **MAST** arranges spending conditions in a Merkle tree. The spender reveals only the branch used.

### Inscriptions and Runes

After Taproot activated, new protocols appeared for issuing assets on the Bitcoin blockchain.

* **Ordinals and inscriptions**: In 2022, Casey Rodarmor proposed ordinal theory, which assigns a number to each satoshi. Inscriptions, launched in January 2023, store data in the witness of a Taproot script and associate it with a particular satoshi. They can be used to issue NFTs.
* **Runes**: Rodarmor argued that the BRC-20 protocol, which appeared in 2023, caused UTXOs to proliferate. He [designed Runes](https://rodarmor.com/blog/runes/), a fungible token protocol that stores its messages in OP_RETURN outputs. Runes launched with the fourth halving on April 20, 2024.

These protocols drove up transaction fees for short periods. On the day Runes launched, fees across the network totaled about 1,258 BTC, more than that day’s block subsidies. Activity has since subsided. In 2026, fees have made up less than 1% of miners’ revenue.

The community also disagrees over whether to restrict data that is unrelated to payments. Bitcoin Core 30.0, released in October 2025, raised the default `-datacarriersize` from 83 to 100,000, which effectively removed the relay size limit on OP_RETURN data. Opponents proposed [BIP 110](https://github.com/bitcoin/bips/blob/master/bip-0110.mediawiki), a temporary soft fork that would limit the data in transactions. Its mandatory signaling period began on August 8, 2026, with little support from miners. Nodes enforcing the new rules split onto a separate chain, which soon stopped producing blocks, and the proposal was closed.

### Spot ETPs and Regulation

In January 2024, the U.S. Securities and Exchange Commission (SEC) approved the listing and trading of shares in several spot bitcoin exchange-traded products (ETPs). The decision approved changes to exchange rules. It was not an endorsement of bitcoin itself.

Bitcoin addresses are pseudonymous, not anonymous. Regulators can trace illicit funds by combining **on-chain analysis** with know-your-customer (KYC) information from exchanges.
