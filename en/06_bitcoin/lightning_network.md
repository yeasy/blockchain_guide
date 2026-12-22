## The Lightning Network

Bitcoin’s base layer can process roughly seven transactions per second, and waiting for six confirmations takes about an hour on average. These delays matter particularly for frequent, low-value payments.

The Lightning Network moves most payments off-chain and uses Bitcoin to open and settle payment channels. Joseph Poon and Thaddeus Dryja introduced the design in February 2015 in a draft of the paper [*The Bitcoin Lightning Network: Scalable Off-Chain Instant Payments*](https://lightning.network/lightning-network-paper.pdf).

Two mechanisms make this possible. A Revocable Sequence Maturity Contract (RSMC) lets two parties update balances directly. A Hashed Timelock Contract (HTLC) lets a payment travel across several channels.

### RSMC

Suppose two parties fund a payment channel on the blockchain. Each party’s starting balance equals its contribution. For each payment, they sign a new allocation of the funds and revoke the previous one. These intermediate updates take place off-chain.

Either party can close the channel by broadcasting a signed commitment transaction. A signature proves that both parties once accepted an allocation, but an older allocation may have since been revoked.

When one party closes the channel unilaterally, it must wait before spending its share. During that delay, the other party can prove that the submitted allocation was revoked and claim the funds as a penalty. This discourages either side from submitting an outdated allocation.

### HTLC

An HTLC is a transfer with a deadline. The payer locks up funds and specifies a hash H. The recipient can claim the funds by supplying a preimage R that satisfies Hash(R) = H, along with the recipient’s own signature, before the deadline. Otherwise, the payer recovers the funds.

HTLCs let two parties pay each other without sharing a channel. Suppose A pays C through B.

* C generates a random number R and sends its hash H to A.
* A and B agree that B will receive funds locked by A if B supplies R before a deadline.
* B and C make the same agreement with an earlier deadline.
* C supplies R and claims the funds locked by B. This reveals R to B, who uses it to claim the funds locked by A.

The net result is a payment from A to C. B can earn a routing fee from the difference between the two amounts. The deadline between B and C must be earlier. Otherwise, C could reveal R at the last moment and leave B too little time to collect from A. If someone drops out, the locked funds return to their owners after the deadlines pass.

The same mechanism supports asset swaps across blockchains. See the discussion of hashed timelock contracts in [Cross-Chain Protocols and Interoperability](../15_frontiers/interoperability.md).

### Routing and Practical Limits

The Lightning Network combines these mechanisms to process many transactions off-chain. It does not guarantee that payments between any two nodes will always succeed.

The sender must find a usable route from its node to the recipient. The public network graph shows only which channels exist. It cannot guarantee that intermediate nodes are online, that enough liquidity is available in the required direction, or that fees are acceptable. Receiving payments requires inbound liquidity, and sending payments requires outbound liquidity. Routing nodes also need liquidity in the appropriate direction across adjacent channels. Channel participants must keep their nodes online and monitor on-chain channel closures, or use a watchtower to help detect fraudulent attempts to close a channel with an outdated state while they are offline.
