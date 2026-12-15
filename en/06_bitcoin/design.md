## Basic Principles and Design

Bitcoin is a peer-to-peer network. Miners group transactions into blocks, and full nodes verify the blocks independently. The public ledger records transactions. A wallet calculates its balance by adding up the outputs it can spend.

### Basic Transaction Flow

An ordinary Bitcoin transaction spends one or more **unspent transaction outputs (UTXOs)** and creates new outputs. Once an output has been spent, the network rejects attempts to spend it again. The first transaction in each block, the *coinbase transaction*, is a special case. Its single input references no previous output and allows the miner to claim the block reward.

To spend an output, the payer must satisfy the conditions in its locking script, typically by supplying a signature. Each new output specifies the conditions under which a recipient can spend it.

The total input value must equal or exceed the total output value. The difference is the fee earned by the miner who includes the transaction in a block. Bitcoin sets no fixed fee of 0.0001 BTC. Nodes decide whether to relay a transaction based on local policy, the state of their mempool, and the fee rate, usually expressed in sat/vB or BTC/kvB. Wallets estimate fee rates based on the desired confirmation time. Fees reward miners and discourage floods of low-cost transactions.

The smallest unit is the *satoshi*, one hundred millionth (10⁻⁸) of a bitcoin.

The table shows simple payments. A transaction can also involve several payers and recipients.

| Transaction | Purpose | Input | Output | Signature | Fee |
| --- | --- | --- | --- | --- | --- |
| T0 | A pays B | An earlier output payable to A | Payable to B | A signs | Inputs minus outputs |
| T1 | B pays C | Output of T0 | Payable to C | B signs | Inputs minus outputs |
| ... | X pays Y | An earlier output payable to X | Payable to Y | X signs | Inputs minus outputs |

A newly broadcast transaction has no confirmations. Inclusion in the active chain gives it one confirmation. Each subsequent block adds another. Recipients often wait for several confirmations to reduce the risk of reversal.

The UTXO model makes independent transactions easier to process in parallel. It also lets users receive funds at separate addresses, although the links between transactions remain public. Nodes need storage for the UTXO set, and archival nodes also retain the full transaction history.

### Key Concepts

#### Accounts/Addresses

Bitcoin uses asymmetric cryptography. Users keep their private keys secret, use them to sign outgoing transactions, and make their public keys available.

A Bitcoin address is not an account, and it is not always a public key hash. It is a string that a wallet displays to the user and that can encode a particular type of output script or witness program. A legacy P2PKH address corresponds to the HASH160 of a public key. A P2SH address corresponds to a script hash. Native SegWit v0 addresses use Bech32 to encode witness programs, and Taproot/P2TR addresses use Bech32m to encode SegWit v1 witness programs.

Early P2PKH/P2SH addresses use Base58Check encoding, with a leading byte that identifies the supported script type and a 4-byte checksum. Modern native SegWit/Taproot addresses use Bech32/Bech32m and usually begin with `bc1q` or `bc1p`.

*Note: A legacy P2PKH address exposes only the hash of the public key. This reduces the risk of attack that could arise from revealing the public key too early.*

#### Transactions

Transactions are central to how Bitcoin works. A raw transaction has no core fields for “payer address” or “recipient address.” Wallets and block explorers typically derive addresses from scripts for display. An ordinary raw transaction has the following main fields:

* Version number (version): Specifies the transaction version. Version 2 can enable relative locktime semantics.
* Inputs (vin): Each input includes an outpoint (txid and vout) that references a previous transaction output, an unlocking script (scriptSig), and a sequence number (sequence). SegWit transactions also contain witness data for the corresponding inputs.
* Outputs (vout): Each output includes an amount (value) and a locking script (scriptPubKey). An address is simply a human-readable encoding of certain standard forms of scriptPubKey.
* Locktime (locktime): The earliest block height or Unix time at which a block can include the transaction.

When a node receives a transaction, it performs the following checks:

* Has the node already processed the transaction?
* Is the transaction valid? In particular, do the previous outputs referenced by the inputs exist and remain unspent? Does the unlocking data satisfy the corresponding locking scripts? Do the scripts execute successfully?
* Is the sum of the inputs at least as large as the sum of the outputs?

If the transaction passes all checks, the node marks it as valid but unconfirmed and broadcasts it across the network.

Users can view transactions in real time at blockchain.info. The following figure shows an example.

![Example Bitcoin transaction](_images/transaction_example.png)

#### Transaction Scripts

Bitcoin [Script](https://en.bitcoin.it/wiki/Script) defines the conditions for spending transaction outputs. Nodes run the relevant scripts when validating a spend. The language resembles [Forth](https://en.wikipedia.org/wiki/Forth_programming_language) and deliberately limits what a program can do.

Legacy transaction inputs typically contain an unlocking script, scriptSig, and outputs contain a locking script, scriptPubKey. SegWit transactions place signatures and other unlocking data in the witness field. The scriptSig can be empty or contain only a nested witness program.

A payer can require a signature from the holder of a particular private key. The spender then supplies the data needed to satisfy that requirement.

Common standard output scripts include:

* P2PKH: Pay-To-Public-Key-Hash. Users can send bitcoins to a legacy address corresponding to a public key hash. The recipient must prove control of the corresponding key. Mainnet addresses usually begin with `1`.
* P2SH: Pay-To-Script-Hash. The payer creates an output script containing the hash of another script (the redeem script). Common uses include multisignature and nested SegWit transactions. Mainnet addresses usually begin with `3`.
* P2WPKH/P2WSH: Native SegWit v0 witness outputs corresponding to a public key hash and a script hash, respectively. Addresses use Bech32 and usually begin with `bc1q` on mainnet.
* P2TR: A Taproot SegWit v1 output. Addresses use Bech32m and usually begin with `bc1p` on mainnet.

For example, a P2PKH output script has the following format:

```text
scriptPubKey: OP_DUP OP_HASH160 <pubKeyHash> OP_EQUALVERIFY OP_CHECKSIG
```

OP_DUP duplicates the top item on the stack. OP_HASH160 computes a hash. OP_EQUALVERIFY checks whether the top two items on the stack are equal. OP_CHECKSIG checks whether the signature is valid. Together, these instructions ensure that only the holder of the key corresponding to pubKey can legitimately spend this output.

To spend this output, another transaction must reference it and supply an unlocking script in the following format:

```text
scriptSig: <sig> <pubKey>
```

Here, `<sig>` is a signature over the transaction digest, created with the private key corresponding to `<pubKey>`. The signature hash type determines which transaction data the digest covers. The public key’s hash must match `<pubKeyHash>`.

During transaction verification, the interpreter processes scriptSig first, then scriptPubKey, using the stack. The complete instruction sequence is:

```text
<sig> <pubKey> OP_DUP OP_HASH160 <pubKeyHash> OP_EQUALVERIFY OP_CHECKSIG
```

You can trace the stack one instruction at a time to see how the script verifies the transaction.

Scripts add flexibility but also introduce security risks. Bitcoin Script has a small instruction set, uses a stack, and is not Turing complete. Additional restrictions include size limits.

#### Blocks

Since SegWit activation, “1 MB” alone no longer describes Bitcoin's block capacity limit. The consensus rules limit block weight, calculated as block weight = base size (excluding witness data) × 3 + total size (including witness data), to 4,000,000 weight units. The base size remains subject to the roughly 1 MB limit visible to legacy nodes. A block consists primarily of the following:

* Block header: 80 bytes.
* Transaction count: A CompactSize variable-length integer.
* Full transaction data: Variable in length, in the same order as the leaves of the Merkle tree.

The block header is particularly important. It contains the following fields:

* Version number: 4 bytes.
* Hash of the previous block header: Links to the previous valid block. Computed by applying SHA256 twice to that block's header. 32 bytes.
* Merkle root hash of all transactions in this block: Computed using two rounds of SHA256. 32 bytes.
* Timestamp: 4 bytes.
* Difficulty target: 4 bytes.
* Nonce: 4 bytes. A value miners vary when searching for a valid block header hash.

Block headers let a client check links between blocks and verify proof of work. With a Merkle proof, the client can also check whether a particular transaction appears in a block. This is the basis of simplified payment verification (SPV). Full transaction validation requires additional data.

![Block explorer view of Bitcoin block 466150](_images/block_example.png)

### Design Innovations

Bitcoin introduced several design innovations in three main areas: deterring malicious behavior, regulating the system through negative feedback, and reaching probabilistic consensus.

#### How to Deter Malicious Behavior

Bitcoin draws on economic game theory. In an open network, technology alone cannot guarantee that everyone will cooperate. Economic incentives, however, can reward participants who cooperate and expose those who do not to losses and risks.

Consider two people dividing a cake. Both want the larger piece, and no third party is available. If one person cuts the cake and the other chooses first, the cutter has an incentive to divide it evenly.

*Note: How would this work with N people?*

Miners commit computing power before they know who will find the next block. If a miner produces an invalid block, other nodes reject it. The miner bears the cost of the work and earns no reward.

#### Negative Feedback

Bitcoin illustrates a principle of control theory known as negative feedback. As more computing power joins the network, a miner with a fixed hash rate wins a smaller share of blocks. As miners leave, that share grows.

In a simplified market model, high returns attract miners until the expected revenue from mining approaches the cost. The price of bitcoin influences this balance, but the number of miners alone cannot determine the price.

Over the long term, hardware costs decline, but the block subsidy halves every 210,000 blocks (about 4 years). Because the smallest unit is the satoshi, new issuance will approach zero and eventually stop around 2140, with total issuance capped at approximately 21 million bitcoins. Miners will then earn most of their revenue from transaction fees.

*Note: Bitcoin's smallest unit, the satoshi, equals 10^(-8) bitcoin. The total number of satoshis is 2.1E15. This cap matters because it falls below 2^53, approximately 9E15, the upper limit of the range in which IEEE-754 double-precision floating-point numbers and types such as JavaScript's Number can represent every integer exactly. The total number of satoshis can therefore be represented exactly. This limit comes from the floating-point format, regardless of processor word size. The Bitcoin protocol represents amounts as 64-bit integers.*

#### Consensus Mechanism

Many consensus protocols assume a known set of participants. Bitcoin must reach agreement on an open network where anyone can join and messages may be delayed or lost.

Proof of work limits how often miners can produce valid blocks. Each block confirms a batch of transactions, giving nodes time to receive and verify updates. Temporary forks remain possible.

Bitcoin therefore offers probabilistic finality. As blocks accumulate, reversing an earlier transaction requires more work. Under the usual assumption that honest miners control most of the hash rate, the probability of reversal decreases with confirmation depth.
