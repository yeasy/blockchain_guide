## Sidechains

The sidechain protocol allows assets to move between the Bitcoin blockchain and other blockchains. This project also originated in the Bitcoin community. First proposed in December 2013, it formally began in April 2014. Blockstream, a company cofounded by Bitcoin core developers Adam Back, Matt Corallo, and others, led the research and development. The protocol was published in October 2014 in the white paper *Enabling Blockchain Innovations with Pegged Sidechains*.

Before sidechains emerged, the proliferation of altcoins was fragmenting the digital currency market. Faced with competition from projects such as Ethereum, some Bitcoin developers hoped to use sidechains to extend Bitcoin's underlying protocol.

A two-way peg links Bitcoin, the parent chain, to a sidechain. The peg locks bitcoin on the parent chain while an equivalent asset circulates on the sidechain. Returning the asset releases the original bitcoin.

![Bitcoin sidechain](_images/sidechain.png)

*The large circle represents the parent chain. Double arrows mark two-way pegs linking it to sidechains, which can in turn connect to other chains.*

A sidechain can have its own ledger, consensus rules, transaction types, and scripting language. It can handle specialized or frequent transactions without issuing new BTC on the parent chain.

Security depends on how the peg verifies that funds are locked. Blockstream’s original proposal used simplified payment verification (SPV) proofs. Other systems rely on a custodian or a federation. Liquid, for instance, entrusts the peg to a group of operators known as functionaries.

### SPV Proofs

Full nodes check transaction inputs against the UTXO set, verify scripts, and reject double spends. A recipient who only wants to check whether a payment appears in the chain and how many confirmations it has can use a lighter client.

In Satoshi Nakamoto’s SPV design, the client downloads block headers and checks their proof of work. A Merkle proof connects the payment transaction to the Merkle root in one of those headers. The client can then measure how much work has accumulated since that block.

An SPV proof thus combines a chain of headers with evidence that a block contains the transaction creating a particular output. It establishes inclusion without independently validating every transaction.

### Two-Way Pegs

The main challenge in designing a sidechain protocol is moving assets securely between the parent chain and the sidechain. The receiving chain must ensure that the coins on the sending chain are securely locked.

![How a two-way sidechain peg works](_images/sidechain_workflow.png)

*The parent chain is on the left and the sidechain on the right. Each crossing requires a confirmation period, an SPV proof, and a period during which participants can contest the transfer.*

In the proposed SPV design, the two chains verify each other’s proofs as follows.

* To transfer bitcoin to the sidechain, the user first creates a transaction on the parent chain that sends the bitcoin to a special output. This locks the bitcoin on the parent chain.
* A confirmation period allows enough proof of work to accumulate to confirm the transaction.
* The user creates a transaction on the sidechain to claim the bitcoin. The transaction input must identify the locked output on the parent chain and supply a sufficient SPV proof.
* A contest period follows to guard against double-spending attacks.
* The corresponding asset can now circulate on the sidechain.
* To return bitcoin to the parent chain, the user follows a similar process in reverse. First, the user creates a transaction on the sidechain that sends the bitcoin to a special output. After a confirmation period, the user supplies the parent chain with a sufficient SPV proof of the sidechain output to unlock the original output. Once the contest period ends, the bitcoin can circulate on the parent chain again.

### Recent Developments

Blockstream pioneered sidechain research and released work on the Liquid prototype and test network in 2015. The production Liquid Network generated its first block on September 27, 2018, at 1:29 UTC. Blockstream publicly announced the launch in October 2018.

Liquid's trust model differs from the proof-of-work (PoW) model of the Bitcoin parent chain. A subset of Liquid Federation members operate functionaries. These functionaries take turns proposing and signing new blocks and manage the BTC/L-BTC two-way peg and the federation's multisignature wallet. Liquid offers faster confirmations and asset issuance, but users must trust that the federation's signing thresholds, hardware security modules, and member governance will operate as prescribed.

After more than a year of research, Blockstream published *Strong Federations: An Interoperable Blockchain Solution to Centralized Third Party Risks* in January 2017. Described as a supplement to and refinement of the original sidechain white paper, it focuses on the concepts and applications of federated pegs.

Other companies and organizations, including ConsenSys and Rootstock, have also explored practical uses for sidechains. Lisk initially pursued a sidechain architecture with the Lisk SDK. In 2024, it switched to an Ethereum Layer 2 built on the OP Stack and joined the Optimism Superchain. It is no longer a representative example of a sidechain implementation.
