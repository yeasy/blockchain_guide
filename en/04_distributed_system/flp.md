## The FLP Impossibility Theorem

### Definition

The **FLP impossibility theorem** states that in a fully asynchronous system, no deterministic consensus protocol can guarantee termination if even one process may crash. The result holds even when messages are delivered reliably.

Fischer, Lynch, and Paterson proved this result in their 1985 paper “Impossibility of Distributed Consensus with One Faulty Process.” The paper later received the Dijkstra Prize, named after the computer scientist known for his shortest-path algorithm.

### Understanding the Theorem

The key distinction is whether the system can place bounds on time.

* In a **synchronous system**, message delivery and processing have known upper time bounds. A missed deadline indicates that something has gone wrong.
* In an **asynchronous system**, neither bound is known. A node waiting for a reply cannot tell whether its peer has crashed or is simply slow.

The original proof uses graph theory. A voting example illustrates the difficulty.

Three people in separate rooms vote on an outcome of either 0 or 1. They can communicate by phone, but they often fall asleep at unpredictable times. Suppose A votes 0, B votes 1, and C receives both votes and then falls asleep. A and B have no way to learn the final result within a guaranteed finite time because they cannot tell whether C will never reply or is simply taking a long time to respond. If they can vote again, the same thing could happen just before each round produces a result, preventing the consensus process from ever finishing.

The theorem describes a possible execution in which a deterministic protocol never reaches a decision. Even Paxos and Raft can stall if messages repeatedly arrive at unfavorable times. In practice, once communication stabilizes, the nodes can often complete a new round.

**Science identifies limits. Engineering asks what can be achieved within them, and at what cost.**

For consensus, the practical question is which assumptions about failures and timing a system can reasonably make. The CAP theorem examines a related trade-off when a network splits.

*The distinction resembles the odds at a casino. A player can win a few rounds even when the expected return over many rounds is negative.*
