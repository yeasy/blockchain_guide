## The FLP Impossibility Theorem

### Definition

The **FLP impossibility theorem** states that in a fully asynchronous system, no deterministic consensus protocol can guarantee termination if even one process may crash. The result holds even when messages are delivered reliably.

Fischer, Lynch, and Paterson proved this result in their 1985 paper “Impossibility of Distributed Consensus with One Faulty Process.” In 2001 the paper received the [PODC Influential-Paper Award](https://www.podc.org/dijkstra/), which was later renamed the Dijkstra Prize.

### Understanding the Theorem

The key distinction is whether the system can place bounds on time.

* In a **synchronous system**, message delivery, processing time, and clock error all have known upper bounds. A missed deadline indicates that something has gone wrong.
* In an **asynchronous system**, no such bounds exist. A node waiting for a reply cannot tell whether its peer has crashed or is simply slow.

Most real systems fall between the two and are called [partially synchronous](https://groups.csail.mit.edu/tds/papers/Lynch/jacm88.pdf). Bounds on delay exist but are not known in advance, or they hold only from some unknown point in time onward.

The proof has two steps. First, there is always a “bivalent” initial state, from which the outcome could still be either 0 or 1. Second, from any bivalent state, delaying certain messages can always keep the system bivalent, so it never reaches a decision.

A voting example gives the intuition. Three people in separate rooms vote on an outcome of either 0 or 1. They communicate by phone, but any of them may fall asleep at any time. Suppose A votes 0, B votes 1, and C receives both votes and then falls asleep. A and B face a dilemma. If they wait, C may never wake up. If they decide without C, they may contradict a decision C has already made. If they vote again, the same thing could happen just before each round produces a result.

Paxos and Raft are subject to the same limit. If messages keep arriving at unfavorable times, these algorithms may never decide, but they will not reach conflicting decisions. Once a real network stabilizes, the nodes can usually complete a new round quickly.

**Science identifies limits. Engineering asks what can be achieved within them, and at what cost.**

For consensus, the practical question is which assumptions about failures and timing a system can reasonably make. The CAP theorem in the next section examines a different trade-off, namely what a system can guarantee when the network splits.
