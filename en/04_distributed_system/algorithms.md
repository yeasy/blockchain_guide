## Consensus Algorithms

**Consistency** describes what clients can observe when they read and update replicated data. **Consensus** is the process by which nodes agree on a value under specified assumptions about failures.

A proposal might specify which node should lead, what value to assign to a key, or how to order a set of events. A consensus protocol must satisfy validity, agreement, and termination. Under the conditions the protocol assumes, all nonfaulty nodes must eventually decide on the same valid value.

A single decision rarely suffices. In state machine replication, for example, nodes repeatedly reach consensus on the command to place at each position in a log. Deterministic replicas that start in the same state and execute that log in order reach the same final state.

*Majority voting is a common way to reach agreement. A majority vote alone does not establish all three properties.*

### Problems and Challenges

A consensus protocol must answer two questions.

* Who may submit a proposal? A protocol might pass a token, select a node at random, assign weights, or require participants to solve a puzzle.
* How do nodes decide whether to accept it? They might vote or check the proposal against agreed rules.

If every node were reliable and communication instantaneous, nodes could simply broadcast their votes and immediately compare the results. In practice, propagation and processing take time. As the system grows, so does the likelihood that a node or network link will fail.

In a **crash fault**, a node stops responding. In a **Byzantine fault**, a node can behave arbitrarily, for example by sending contradictory votes to different peers. Consensus protocols that tolerate Byzantine faults must handle a wider range of behavior.

Consensus, like any computation, has a cost. When a system can rely on certain trust assumptions, such as verified membership, stable node performance, and strong security safeguards, consensus is relatively easy to achieve and performance is generally good. In an untrusted environment, consensus is difficult and can carry substantial costs in time, money, and security. Performance is often poor, as with proof-of-work algorithms.

*Note: A typical non-Byzantine scenario is counting people by having them count off. Occasional conflicts, such as two people calling out the same number, are easy to resolve. A familiar Byzantine scenario is the party game Mafia, in which reaching consensus quickly is difficult when many people play.*

### Common Algorithms

Consensus algorithms fall into two categories based on whether they tolerate Byzantine faults: crash fault tolerance (CFT) and Byzantine fault tolerance (BFT).

Several classic algorithms address non-Byzantine faults, including Paxos (1990), Raft (2014), and their variants. These algorithms generally perform well, process requests quickly, and tolerate failures affecting no more than half the nodes.

Algorithms that tolerate Byzantine faults include deterministic algorithms such as Practical Byzantine Fault Tolerance (PBFT, 1999) and probabilistic algorithms such as proof of work (PoW, Hashcash, 1997). Once a deterministic algorithm reaches consensus, the decision is irreversible and final. A probabilistic algorithm produces a provisional decision. As time passes or the decision gains additional support, the probability that it will be overturned decreases until the decision is effectively final. Byzantine fault-tolerant algorithms generally have lower performance and tolerate failures affecting no more than 1/3 of the nodes.

More recently proposed improvements, such as Cross Fault Tolerance (XFT, 2015), can offer response times comparable to CFT while providing BFT guarantees when most nodes operate normally.

Algorand (2017) builds on PBFT and uses a verifiable random function to solve the proposal selection problem. In theory, it can achieve higher performance (1000+ TPS) while tolerating Byzantine faults.

*Note: In practice, clients must verify consensus results themselves. A common approach is to query enough service nodes and compare their responses to ensure that the result is accurate.*

### Proof of Stake (PoS) and Modern BFT (2026 Update)

As blockchain technology has evolved, proof of stake (PoS) has gradually become a mainstream approach to addressing the energy waste and low throughput of PoW.

*   **PoS (Proof of Stake)**: The difficulty of competing for the right to record transactions is proportional to a node’s stake, measured by coin age or the number of coins held, rather than its computing power. Ethereum, following The Merge, is currently the best-known public PoS blockchain. It uses Casper to ensure security.
*   **DPoS (Delegated Proof of Stake)**: Token holders vote for delegates (supernodes) to record transactions. Examples include EOS and Tron. Performance is extremely high, but the degree of decentralization is disputed.

BFT algorithms have also seen major advances:

*   **Tendermint**: The Cosmos network uses this BFT consensus algorithm. Its instant finality greatly simplifies application development.
*   **HotStuff**: Proposed by VMware Research, HotStuff was the first BFT algorithm with linear view changes, reducing communication complexity from O(n^2) to O(n). HotStuff forms the basis of consensus on public blockchains such as Diem and Aptos (AptosBFT/Jolteon). Sui belongs to a different family. It uses Mysticeti, a DAG-based consensus protocol that evolved from Narwhal/Bullshark.

### Theoretical Limits

Scientists often seek theoretical bounds on worst-case behavior. What are the worst-case limits of consensus? Unfortunately, there is no general solution to distributed consensus that covers every possible scenario.

The reason may seem clear. If the network connecting the nodes is unreliable, consensus cannot be guaranteed. For example, every message related to consensus might be lost. But does a well-designed network that delivers messages correctly with high probability guarantee consensus?

Theory gives us the following result: **Even if messages are eventually delivered reliably, no deterministic consensus algorithm can guarantee termination in every execution of a fully asynchronous system that allows even one process to crash.**

This result is known as the FLP impossibility theorem. Consensus remains feasible in practice. The theorem rules out a specific combination of requirements: full asynchrony, determinism, tolerance of at least one crash failure, and guaranteed termination. Practical systems often work around this result through randomization, failure detectors, leases, timeouts, and partial synchrony assumptions.

*Note: Many fields beyond distributed systems have constraints reminiscent of the uncertainty principle. Perhaps these constraints reflect fundamental limits of the world itself.*
