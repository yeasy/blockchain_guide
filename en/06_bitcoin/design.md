## How Bitcoin Works

Bitcoin is a peer-to-peer network. Miners group transactions into blocks, and full nodes verify the blocks independently. The public ledger records transactions. A wallet calculates its balance by adding up the outputs it can spend.

### Basic Transaction Flow

An ordinary Bitcoin transaction spends one or more **unspent transaction outputs (UTXOs)** and creates new outputs. Once an output has been spent, the network rejects attempts to spend it again. The first transaction in each block, the *coinbase transaction*, is a special case. Its single input references no previous output and allows the miner to claim the block reward.

To spend an output, the payer must satisfy the conditions in its locking script, typically by supplying a signature. Each new output specifies the conditions under which a recipient can spend it.

In an ordinary transaction, the total input value must equal or exceed the total output value. The difference is the fee earned by the miner who includes the transaction in a block. The protocol sets no fixed fee. Nodes decide whether to relay a transaction based on local policy, the state of their mempool, and the fee rate, usually expressed in sat/vB or BTC/kvB. Wallets estimate fee rates based on the desired confirmation time. In 2025, Bitcoin Core lowered its default minimum relay fee rate from 1 sat/vB to 0.1 sat/vB. Fees reward miners and discourage floods of low-cost transactions.

The smallest unit is the *satoshi*, one hundred millionth (10⁻⁸) of a bitcoin. The protocol represents amounts as 64-bit integers in satoshis. The full supply is about 2.1×10¹⁵ satoshis. Because this is below 2⁵³, JavaScript’s Number type can also represent it exactly.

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

Bitcoin has keys and addresses but no accounts. Users keep their private keys secret and use them to sign outgoing transactions. Other nodes verify the signatures with the corresponding public keys.

An address is a string that a wallet displays to the user. It encodes a particular type of locking script. P2PKH and P2SH addresses use Base58Check, with a 1-byte version prefix and a 4-byte checksum. SegWit v0 addresses use Bech32. Addresses for witness version 1 and later, including Taproot, use [Bech32m](https://github.com/bitcoin/bips/blob/master/bip-0350.mediawiki). The section on transaction scripts lists the script types and address prefixes.

*Note: A P2PKH address contains only the hash of the public key, which stays hidden until the output is spent. A P2TR output contains a public key directly.*

#### Transactions

A raw transaction has no fields for “payer address” or “recipient address.” Wallets and block explorers derive the addresses they display from scripts. An ordinary transaction has the following main fields:

* Version number (version): Transactions of version 2 or higher can use [relative lock times](https://github.com/bitcoin/bips/blob/master/bip-0068.mediawiki).
* Inputs (vin): Each input includes an outpoint (txid and vout) that references a previous transaction output, an unlocking script (scriptSig), and a sequence number (sequence). SegWit transactions also contain witness data for the corresponding inputs.
* Outputs (vout): Each output includes an amount (value) and a locking script (scriptPubKey).
* Locktime (locktime): A value N below 500,000,000 is a block height, and the earliest block that can include the transaction is at height N+1. Larger values are Unix times. The field has no effect if every input has a sequence number of 0xffffffff.

When a node receives a transaction, it performs the following checks:

* Has the node already processed the transaction?
* Do the previous outputs referenced by the inputs exist and remain unspent? Does the unlocking data satisfy the corresponding locking scripts?
* Is the sum of the inputs at least as large as the sum of the outputs?

If the transaction passes these checks and meets the node’s relay policy, the node adds it to its mempool and relays it to its peers.

Block explorers such as [blockchain.com](https://www.blockchain.com/explorer) display transaction details. The figure shows a 2017 transaction with two inputs and two outputs.

![A Bitcoin transaction with two inputs and two outputs. The total input of 28.83346565 BTC equals the total output of 28.83265792 BTC plus a fee of 0.00080773 BTC.](_images/transaction_example.svg)

*The values come from a block explorer. Signatures, public keys, and hashes are shortened.*

#### Transaction Scripts

Bitcoin [Script](https://en.bitcoin.it/wiki/Script) defines the conditions for spending transaction outputs. Nodes run the relevant scripts when validating a spend. The language resembles [Forth](https://en.wikipedia.org/wiki/Forth_programming_language). It is stack based, has a small instruction set, and is not Turing complete. Additional restrictions include limits on script size.

Legacy transaction inputs typically contain an unlocking script, scriptSig, and outputs contain a locking script, scriptPubKey. SegWit transactions place signatures and other unlocking data in the witness field. The scriptSig can be empty or contain only a nested witness program.

Common standard output scripts include:

* P2PKH (Pay-To-Public-Key-Hash): Locks funds to a public key hash. The spender supplies the public key and a signature. Mainnet addresses begin with `1`.
* P2SH (Pay-To-Script-Hash): Locks funds to the hash of another script, the *redeem script*. The spender supplies that script and the data needed to satisfy it. Common uses include multisignature and nested SegWit transactions. Mainnet addresses begin with `3`.
* P2WPKH/P2WSH: SegWit v0 outputs that lock funds to a public key hash and a script hash, respectively. Mainnet addresses begin with `bc1q`.
* P2TR: Taproot (SegWit v1) outputs. Mainnet addresses begin with `bc1p`.

For example, a P2PKH locking script has the following format:

```text
scriptPubKey: OP_DUP OP_HASH160 <pubKeyHash> OP_EQUALVERIFY OP_CHECKSIG
```

OP_DUP duplicates the top item on the stack. OP_HASH160 computes a hash. OP_EQUALVERIFY checks whether the top two items on the stack are equal. OP_CHECKSIG checks whether the signature is valid. Together, these instructions ensure that only the holder of the key corresponding to pubKey can legitimately spend this output.

To spend this output, another transaction must reference it and supply an unlocking script in the following format:

```text
scriptSig: <sig> <pubKey>
```

Here, `<sig>` is a signature over the transaction digest, created with the private key corresponding to `<pubKey>`. The signature hash type determines which transaction data the digest covers. The public key’s hash must match `<pubKeyHash>`.

During verification, the interpreter runs scriptSig first and then runs scriptPubKey on the resulting stack. The effect is the same as running this sequence:

```text
<sig> <pubKey> OP_DUP OP_HASH160 <pubKeyHash> OP_EQUALVERIFY OP_CHECKSIG
```

You can trace the stack one instruction at a time to see how the script verifies the transaction.

#### Blocks

Since SegWit activated, the consensus rules have limited *block weight* to 4,000,000 weight units (WU). Block weight = base size (excluding witness data) × 3 + total size (including witness data). The data outside the witness therefore still cannot exceed 1 MB. A block consists of the following:

* Block header: 80 bytes.
* Transaction count: A CompactSize variable-length integer.
* Full transaction data: Variable in length, in the same order as the leaves of the Merkle tree.

The block header contains the following fields:

* Version number: 4 bytes.
* Hash of the previous block header: Links to the previous valid block. Computed by applying SHA256 twice to that block’s header. 32 bytes.
* Merkle root of all transactions in this block: Computed level by level with double SHA256. 32 bytes.
* Timestamp: 4 bytes.
* Difficulty target: 4 bytes.
* Nonce: 4 bytes. A value miners vary when searching for a valid block header hash.

Block headers let a client check links between blocks and verify proof of work. With a Merkle proof, the client can also check whether a particular transaction appears in a block. This is the basis of simplified payment verification (SPV), which reappears in the section on sidechains. Full transaction validation requires additional data.

The figure uses block 466150 to show actual values for each field in the block header.

![Structure of block 466150. The header has six fields, including the hash of the previous header. Applying SHA256 twice to the header gives the hash of this block.](_images/block_example.svg)

*The values come from a block explorer. The block was produced on May 13, 2017, and only the start of each hash is shown.*

### Design Innovations

Bitcoin introduced several design innovations in three main areas: deterring malicious behavior, regulating the system through negative feedback, and reaching probabilistic consensus.

#### How to Deter Malicious Behavior

Bitcoin draws on economic game theory. In an open network, technology alone cannot guarantee that everyone will cooperate. Economic incentives, however, can reward participants who cooperate and expose those who do not to losses and risks.

Consider two people dividing a cake. Both want the larger piece, and no third party is available. If one person cuts the cake and the other chooses first, the cutter has an incentive to divide it evenly.

*Note: How would this work with N people?*

Miners commit computing power before they know who will find the next block. If a miner produces an invalid block, other nodes reject it. The miner bears the cost of the work and earns no reward.

#### Negative Feedback

When computing power increases, blocks arrive faster, and the network then raises the difficulty to bring the average interval back to ten minutes. The reverse happens when computing power falls. The section on mining gives the rules.

Mining itself also adjusts. As more computing power joins the network, a miner with a fixed hash rate wins a smaller share of blocks. In a simplified market model, high returns attract miners until the expected revenue from mining approaches the cost. The price of bitcoin influences this balance, but the number of miners alone cannot determine the price.

#### Consensus Mechanism

Many consensus protocols assume a known set of participants. Bitcoin must reach agreement on an open network where anyone can join and messages may be delayed or lost.

Proof of work limits how often miners can produce valid blocks. Each block confirms a batch of transactions, giving nodes time to receive and verify updates. Temporary forks remain possible.

Bitcoin therefore offers probabilistic finality. As blocks accumulate, reversing an earlier transaction requires more work. Under the usual assumption that honest miners control most of the hash rate, the probability of reversal falls roughly exponentially with confirmation depth.
