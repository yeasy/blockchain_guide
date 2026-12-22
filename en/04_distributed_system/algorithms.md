## Consensus Algorithms

**Consistency** describes what clients can observe when they read and update replicated data. **Consensus** is the process by which nodes agree on a value under specified assumptions about failures. It must satisfy the three requirements in the previous section: termination, agreement, and validity.

A proposal might specify which node should lead, what value to assign to a key, or how to order a set of events. Majority voting is a common way to reach agreement, but a majority vote alone does not establish all three properties.

A single decision rarely suffices. In state machine replication, nodes repeatedly reach consensus on the command to place at each position in a log. Deterministic replicas that start in the same state and execute that log in order reach the same final state.

### Problems and Challenges

A consensus protocol must answer two questions.

* Who may submit a proposal? A protocol might pass a token, select a node at random, compare weights, or require participants to solve a puzzle.
* How do nodes reach the same decision on it? They might vote or check the proposal against agreed rules.

If every node were reliable and communication instantaneous, nodes could simply broadcast their votes and immediately compare the results. In practice, propagation and processing take time. As the system grows, so does the likelihood that a node or network link will fail.

In a **crash fault**, a node stops responding but never sends false information. In a **Byzantine fault**, a node can deviate from the protocol in any way, for example by forging messages or sending contradictory votes to different peers. Byzantine faults are harder to handle.

The cost of consensus also depends on trust. When all participating nodes have been verified, consensus is relatively cheap and performance is generally good. When anyone can join anonymously, the system must pay an extra price to deter misbehavior, such as the computing power spent on proof of work, and performance is often worse.

### Common Algorithms

Consensus algorithms fall into two categories based on whether they tolerate Byzantine faults: crash fault tolerance (CFT) and Byzantine fault tolerance (BFT).

CFT algorithms include Paxos (1990), Raft (2014), and their variants. They process requests quickly and tolerate crashes of fewer than half the nodes. Tolerating f faulty nodes takes at least 2f+1 nodes.

The best-known BFT algorithm is Practical Byzantine Fault Tolerance (PBFT, 1999). In a partially synchronous network, such algorithms tolerate Byzantine faults in fewer than 1/3 of the nodes, so they need at least 3f+1 nodes. Once made, a decision is irreversible, which gives these algorithms deterministic finality.

The proof-of-work (PoW) protocol used by Bitcoin (2008) also withstands malicious nodes, but its finality is probabilistic. The more work accumulates after a block, the less likely the block is to be overturned. Its security depends on computing power, not the number of nodes, and requires honest participants to control a majority of that power. The idea of PoW goes back to a 1993 paper by Dwork and Naor; Hashcash applied it to spam in 1997.

[XFT](https://arxiv.org/abs/1502.05831) (Cross Fault Tolerance), proposed in 2015, uses the same number of nodes as CFT. As long as a majority of replicas are correct and can communicate with one another in time, it provides correct service even if the others exhibit Byzantine faults.

*Note: In a BFT system, the result returned by a single node cannot be trusted. Clients must compare responses from several nodes or verify the signatures attached to a result.*

### Proof of Stake (PoS) and BFT

In proof of stake (PoS), nodes do not spend computing power to compete for the right to record transactions. The protocol assigns weight in proposing and voting according to the stake each node holds or has deposited. PoS determines who takes part and with how much weight. It still needs a consensus protocol to go with it:

* Ethereum switched to PoS with The Merge in 2022. Its consensus protocol, [Gasper](https://ethereum.org/developers/docs/consensus-mechanisms/pos/gasper/), combines the LMD-GHOST fork choice rule with the Casper FFG finality gadget.
* Cosmos and other networks use BFT algorithms such as Tendermint, in which validators’ votes are weighted by stake.
* In delegated proof of stake (DPoS), token holders elect a small number of delegates who take turns producing blocks. Examples include EOS (later renamed Vaulta) and [TRON](https://developers.tron.network/docs/concensus). Throughput is relatively high, but the degree of decentralization is disputed.

BFT algorithms such as Tendermint and HotStuff are covered later in this chapter, in “Byzantine Fault Tolerance.”

### Theoretical Limits

If the network can lose every message, consensus clearly cannot be guaranteed. Is consensus always possible, then, if all messages arrive? Theory says no: **Even if messages are eventually delivered reliably, no deterministic consensus algorithm can guarantee termination in every execution of a fully asynchronous system that allows even one process to crash.**

This result is known as the FLP impossibility theorem. It rules out a specific combination of requirements: full asynchrony, determinism, tolerance of at least one crash failure, and guaranteed termination. Consensus remains feasible in practice. Real systems work around the result through randomization, failure detectors, or partial synchrony assumptions.
