## The Lightning Network

Bitcoin’s base layer can process roughly seven transactions per second, and waiting for six confirmations takes about an hour on average. These delays matter particularly for frequent, low-value payments.

The Lightning Network moves most payments off-chain and uses Bitcoin to open and settle payment channels. The design first appeared in the February 2015 paper *The Bitcoin Lightning Network: Scalable Off-Chain Instant Payments*.

Two mechanisms make this possible. A Revocable Sequence Maturity Contract (RSMC) lets two parties update balances directly. A Hashed Timelock Contract (HTLC) lets a payment travel across several channels.

### RSMC

Suppose two parties fund a payment channel on the blockchain. Each party’s starting balance equals its contribution. For each payment, they sign a new allocation of the funds and revoke the previous one. These intermediate updates take place off-chain.

Either party can close the channel by broadcasting a signed commitment transaction. A signature proves that both parties once accepted an allocation, but an older allocation may have since been revoked.

When one party closes the channel unilaterally, it must wait before spending its share. During that delay, the other party can prove that the submitted allocation was revoked and claim the funds as a penalty. This discourages either side from submitting an outdated allocation.

### HTLC

Transfers across multiple channels use Hashed Timelock Contracts. An HTLC is essentially a transfer with a deadline. The two parties agree through a smart contract that the sender will first lock up funds and provide a hash value. If someone supplies a string whose hash matches that value within a specified period, the funds go to the recipient. In effect, the sender has authorized the recipient to claim the funds.

As a rough analogy, anyone who learns a particular passphrase within a specified period can claim the designated funds. The passphrase must produce the matching hash.

Suppose Alice and Bob want to swap assets across blockchains or on the same blockchain:

* Alice initiates the swap and generates a secret. Bob participates in the swap and needs Alice's secret to unlock the assets.
* Alice generates a random key (the secret) and computes its hash H.
* Alice deploys an HTLC and locks her funds in it. Anyone who supplies a secret that satisfies Hash(secret) = H can unlock the assets. Alice also sets a timelock so that the funds revert to her when the contract expires.
* Bob sees the hash H that Alice supplied and deploys his own HTLC on the same blockchain or another blockchain. He locks his funds in the contract and uses the same hash H as the condition for unlocking them.
* Alice submits the secret, the preimage of the hash (for example, `abc123`), to Bob's HTLC. It satisfies the hash requirement, and she receives the assets.
* Bob reads the secret Alice supplied from the blockchain record. He uses it to unlock the funds in Alice's HTLC and receives the assets.

If either party fails to supply the correct information, the smart contract returns the assets when it expires. As the sequence shows, Bob's contract must expire before Alice's.

HTLCs can also involve more than two parties. Consider three people, A, B, and C. A wants to send money to C, so C first sends A a hash. A can then make a contract with B: “If you tell me a passphrase within a specified period, I'll pay you an agreed amount.” B then makes a contract with C: “If you tell me that passphrase, I'll pay you an agreed amount.” C gives B the passphrase and receives payment from B. B then collects payment from A. The net result is a transfer from A to C. In effect, A and C now have a virtual end-to-end payment channel.

### The Lightning Network

RSMCs allow two parties to transact directly off-chain, and HTLCs route payments across multiple channels. The Lightning Network combines these mechanisms to process many transactions off-chain. It does not guarantee that payments between any two nodes will always succeed.

In practice, the sender must find a usable route from its node to the recipient. The public network graph shows only which channels exist. It cannot guarantee that intermediate nodes are online, that enough liquidity is available in the required direction, or that fees are acceptable. Receiving payments requires inbound liquidity, and sending payments requires outbound liquidity. Routing nodes also need liquidity in the appropriate direction across adjacent channels. Channel participants must keep their nodes online and monitor on-chain channel closures, or use a watchtower to help detect fraudulent attempts to close a channel with an outdated state while they are offline.

Throughout the transaction, smart contracts serve as intermediaries, and the blockchain network ensures that the final outcome is confirmed.
