## Sidechains

A sidechain protocol allows assets to move between the Bitcoin blockchain and other blockchains. Adam Back, Matt Corallo, and seven coauthors proposed the design in October 2014 in the white paper [*Enabling Blockchain Innovations with Pegged Sidechains*](https://blockstream.com/sidechains.pdf). Several of the authors were cofounders of Blockstream.

At the time, the proliferation of altcoins was fragmenting the digital currency market, and projects such as Ethereum were competing with Bitcoin. Some Bitcoin developers hoped to use sidechains to try out new features without changing Bitcoin’s underlying protocol.

A two-way peg links Bitcoin, the parent chain, to a sidechain. The peg locks bitcoin on the parent chain while an equivalent asset circulates on the sidechain. Returning the asset releases the original bitcoin.

![Two-way pegs link the Bitcoin parent chain to two sidechains. BTC is locked on the parent chain while an equivalent asset circulates on a sidechain.](_images/sidechain.svg)

*Double arrows mark two-way pegs linking the parent chain to sidechains, which can in turn connect to other chains.*

A sidechain can have its own ledger, consensus rules, transaction types, and scripting language. It can handle specialized or frequent transactions without issuing new BTC on the parent chain.

Security depends on how the peg verifies that funds are locked. The white paper proposed simplified payment verification (SPV) proofs. Systems in operation such as Liquid and Rootstock rely on federations instead.

### SPV Proofs

Full nodes check transaction inputs against the UTXO set, verify scripts, and reject double spends. A recipient who only wants to check whether a payment appears in the chain and how many confirmations it has can use a lighter client.

In the SPV design from the Bitcoin white paper, the client downloads block headers and checks their proof of work. A Merkle proof connects the payment transaction to the Merkle root in one of those headers. The client can then measure how much work has accumulated since that block.

An SPV proof thus combines a chain of headers with evidence that a block contains the transaction creating a particular output. It establishes inclusion without independently validating every transaction.

### Two-Way Pegs

The main challenge in designing a sidechain protocol is moving assets securely between the parent chain and the sidechain. The receiving chain must ensure that the coins on the sending chain are securely locked.

![In a two-way peg, an asset is locked on one chain, claimed on the other with an SPV proof after a confirmation period, and released for use after a contest period.](_images/sidechain_workflow.svg)

*This is the SPV design from the 2014 white paper, which Bitcoin does not yet support. Each crossing requires a confirmation period, an SPV proof, and a period during which participants can contest the transfer.*

In the proposed SPV design, the two chains verify each other’s proofs as follows.

* To transfer bitcoin to the sidechain, the user first creates a transaction on the parent chain that sends the bitcoin to a special output. This locks the bitcoin on the parent chain.
* A confirmation period allows enough proof of work to accumulate to confirm the transaction.
* The user creates a transaction on the sidechain to claim the bitcoin. The transaction input must identify the locked output on the parent chain and supply a sufficient SPV proof.
* A contest period follows to guard against double-spending attacks.
* The corresponding asset can now circulate on the sidechain.
* To return bitcoin to the parent chain, the user follows a similar process in reverse. First, the user creates a transaction on the sidechain that sends the bitcoin to a special output. After a confirmation period, the user supplies the parent chain with a sufficient SPV proof of the sidechain output to unlock the original output. Once the contest period ends, the bitcoin can circulate on the parent chain again.

This design requires Bitcoin Script to recognize SPV proofs, which would take a soft fork to add a new opcode. Bitcoin has never adopted such a change. An appendix to the white paper therefore describes an interim approach, the *federated peg*.

### Systems in Operation

Blockstream announced the Liquid prototype in October 2015. In December 2016, it described the design, including federated block signing and federated pegs, in the paper [*Strong Federations*](https://arxiv.org/abs/1612.05491). The production network generated its first block on September 27, 2018, and Blockstream announced the launch that October.

Liquid does not use proof of work. Some members of the Liquid Federation operate nodes called functionaries, which take turns proposing blocks, each of which needs signatures from at least two-thirds of the block signers. The locked BTC sits in an [11-of-15 multisignature wallet](https://help.blockstream.com/liquid-network/faqs/how-does-liquid-bitcoin-lbtc-work). Liquid produces a block every minute and supports asset issuance, but users must trust that the signing thresholds, hardware security modules, and member governance will operate as prescribed.

[Rootstock](https://dev.rootstock.io/concepts/foundations/powpeg/) launched in 2018. It is compatible with the Ethereum Virtual Machine and reuses Bitcoin’s hash rate through merged mining. Its peg, PowPeg, relies on keys held in dedicated hardware by federation members, so it is not an SPV peg verified by the parent chain either.

Lisk, which originally pursued a sidechain architecture with the Lisk SDK, moved in 2024 to an Ethereum Layer 2 built on the OP Stack. That chain [closed](https://lisk.com/blog/posts/lisk-chain-has-closed) on November 2, 2026.
