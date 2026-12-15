## Paxos and Raft

The Paxos problem asks how a distributed system can reach consensus when nodes may crash but none are malicious or corrupt. Messages may be lost or duplicated, but they cannot contain erroneous information. This is the most common problem in distributed consensus. It takes its name from the story Leslie Lamport first used to describe the algorithm, set on the island of Paxos. The main algorithms for solving the Paxos problem are the Paxos family of algorithms and Raft.

### Paxos

In 1988, Brian M. Oki and Barbara H. Liskov proposed the first algorithm to solve the Paxos problem in their paper “Viewstamped Replication: A New Primary Copy Method to
Support Highly-Available Distributed Systems.”

Leslie Lamport completed the [Paxos](https://www.microsoft.com/en-us/research/publication/part-time-parliament/) consensus algorithm in 1989 and presented it in his 1990 paper “The Part-Time Parliament,” formally published in *ACM Transactions on Computer Systems* (TOCS) in 1998. Paxos provides a practical mechanism for ensuring safety in distributed systems under the crash fault model. As long as the algorithm’s assumptions hold, once a value is chosen, no other value can supersede it. Paxos is fundamentally the same as the earlier algorithm and has seen widespread use in systems such as Chubby. ZooKeeper uses the ZAB protocol, which has similar goals. Lamport, an early researcher in distributed systems, received the 2013 Turing Award for his outstanding contributions to the field.

The paper illustrates the problem with a fictional account of how a parliament on the ancient Aegean island of Paxos reached consensus by voting. Members of parliament used messengers to exchange votes on proposals. Members could leave, however, and messengers could get lost or deliver the same message more than once.

Paxos was the first consensus algorithm to be both formally proven and widely adopted. It generalizes and extends ideas similar to those behind [two-phase commit](https://en.wikipedia.org/wiki/Two-phase_commit_protocol), using message exchanges to gradually eliminate uncertainty in the system.

Paxos laid the groundwork for many later consensus algorithms, including Raft and ZAB. Its basic idea is straightforward, but the original paper was difficult to understand and faced several obstacles to publication. In 2001, Lamport published a separate paper, “Paxos Made Simple,” to explain the algorithm again.

*Note: Leslie Lamport has also studied cryptography. The hash-based signature scheme he proposed in 1979 uses multiple hashes and resists attacks by quantum computers.*

#### Basic Principles

The algorithm defines three logical roles for nodes. In practice, a single node can play several roles:

* Proposer: Submits a proposal and waits for its value to be chosen as the decision. Each proposal in the system has a unique, monotonically increasing proposal number. Clients often act as proposers.
* Acceptor: Votes on proposals by accepting them. Servers often act as acceptors.
* Learner: Learns which value was chosen and helps disseminate the result without voting. Either a client or a server can act as a learner.

The algorithm must meet two requirements, safety and liveness. Most distributed algorithms must account for both of these fundamental properties:

* Safety: The chosen value must be correct and unambiguous. No invalid outcome can occur.
    * Only a proposal submitted by a proposer can be chosen.
    * Only one final value can be chosen in a single execution. A value becomes the decision when a majority of acceptors accept the proposal carrying it.
* Liveness: The decision process can finish in finite time if enough nodes and the network eventually return to normal operation and the system can elect a stable proposer.
    * In a fully asynchronous system, deterministic Paxos cannot guarantee termination unconditionally. If multiple proposers keep competing, the system may never choose a value, but safety still holds.

The basic idea resembles two-phase commit. First, proposers compete for the right to submit a proposal by securing the support of a majority of acceptors. A successful proposer sends its proposal to everyone for confirmation. Once a majority confirms the proposal, its value becomes the decision.

Paxos guarantees safety. Once a majority of acceptors has chosen a value, no different value can ever be chosen. Learners may temporarily be unaware of the value, and replicas may temporarily lag behind, but the system cannot reach two conflicting final decisions. One potential problem is that a proposer may fail while making a proposal. Timeouts and reelections can mitigate this risk. If the proposer fails in every new round, or if multiple proposers continually interrupt one another with higher proposal numbers, the system can enter a livelock and fail to reach consensus.

Paxos can guarantee progress only when more than half of the acceptors can communicate and a stable proposer eventually emerges that can maintain communication with a majority of acceptors. Try designing a message-based consensus protocol that tolerates non-Byzantine faults. Once you account for all the constraints, you will find that the procedure closely resembles Paxos. This is why Mike Burrows, the author of Google’s Chubby, said, “There is only one consensus protocol, and that's Paxos.”

The following sections examine the algorithm, starting with simple cases and working up to the general case.

#### One Proposer + Multiple Acceptors

If only one designated node can act as the proposer, reaching consensus is straightforward. There is only one proposal, which either succeeds or fails. Once the proposer receives votes from a majority of acceptors, it can consider the proposal approved because there are no competing proposals.

If the proposer fails, however, the entire system stops working.

#### Multiple Proposers + One Acceptor

Suppose only one designated node can act as the acceptor. Consensus is again straightforward. The acceptor receives multiple proposals, chooses the first as the decision, and sends it to the other proposers.

This arrangement is also vulnerable to a single point of failure. Either the acceptor or the first proposer can fail.

Both cases resemble the primary-replica model. Despite their limited reliability, they are widely used because they are simple.

Allowing multiple proposers and multiple acceptors introduces several challenges.

#### Multiple Proposers + Multiple Acceptors

Since a single proposer or a single acceptor can fail, the system must allow multiple proposers and multiple acceptors. This makes the problem considerably more complex.

One option is to allow only one proposer in a given time interval, such as a proposal round. This reduces the problem to the single-proposer case. The system needs a mechanism to select the proposer correctly, perhaps by time, sequence, or a contest in which each node submits a value for comparison. Given the heavy workloads distributed systems must handle, this process must be as efficient as possible. Designing a mechanism that meets this requirement is difficult.

Another option is to allow multiple proposers in the same time interval. A node may then receive several proposals. How can it distinguish them? If each node accepts only the first proposal it receives, different nodes may accept different proposals. A natural solution is to assign distinct sequence numbers to proposals. Nodes use these numbers to decide which proposals to accept. Proposal numbers must be unique and totally ordered. Acceptors use the numbers to honor promises made in response to prepare requests. Proposers choose proposal values based on the replies they receive during the prepare phase.

How should proposal numbers be assigned? One option is to give each node a separate, nonoverlapping range of numbers. A timestamp prefix can help keep the numbers increasing.

Multiple proposals may proceed concurrently. Paxos uses two phases to ensure that any proposal chosen later carries the same value as one already chosen.

#### Committing in Two Phases

A reply in the prepare phase contains the acceptor’s promise regarding proposal numbers and the highest-numbered proposal it has already accepted, if any. Once the proposer receives promises from a majority of acceptors, it uses these replies to choose the value to submit and sends an accept request.

Paxos calls these two phases Prepare and Accept. In the prepare phase, acceptors promise to stop accepting lower-numbered proposals, allowing the proposer to determine which value to put forward. In the accept phase, a majority confirms the final value.

**Prepare phase**:

* The proposer sends the proposal number n it intends to use to multiple acceptors to see whether it can secure majority support.
* When acceptor i receives proposal number n, it checks M_i, the highest prepare number for which it has made a promise. If n > M_i, it promises the proposer that it will no longer accept proposals numbered below n, returns the highest-numbered proposal P_i it has accepted (or an empty result if it has accepted none), and updates M_i = n. This step tells the proposer about earlier values that may already have been chosen.

**Accept phase**:

* Once the proposer receives promises for n from a majority of acceptors, it can send an accept request (Accept) with number n. If any replies contain proposals P_i, the proposer uses the value of the highest-numbered P_i among them. Otherwise, it specifies a new value. If it receives no majority response, it sends another request.
* When acceptor i receives an accept request numbered n, it accepts the proposal if it has made no promise for a prepare request numbered higher than n (that is, n >= M_i). It then updates its accepted proposal P_i to the proposal numbered n. Otherwise, it rejects or ignores the request.

Once a majority of acceptors accept a proposal with the same number, that proposal and its value are chosen.

Paxos does not guarantee that every round will commit a proposal.

### Raft

Paxos provides a design for consensus but covers few implementation details and places little emphasis on engineering optimizations. Researchers and practitioners subsequently developed several refinements, including Fast Paxos, Multi-Paxos, ZooKeeper Atomic Broadcast (ZAB), and Raft. These algorithms focus on improving efficiency and ease of implementation.

Diego Ongaro and John Ousterhout of Stanford University proposed [Raft](https://ramcloud.atlassian.net/wiki/download/attachments/6586375/raft.pdf) in their 2014 paper “In Search of an Understandable Consensus Algorithm.” They redesigned and simplified Multi-Paxos to make it easier to implement in practice. Like ZAB, Raft first elects a leader to simplify the process and improve efficiency. Its design separates leader election, log replication, and safety requirements. It also imposes constraints to reduce the number of possible states the system must consider.

Raft defines three roles: leader, candidate, and follower. The system elects one leader for the entire cluster in each term. The leader plays a critical role in deciding when log entries are committed. All log entries pass through the leader, and replication proceeds in only one direction, from the leader to the followers.

A typical execution has two main phases:

* Leader election: All nodes start as followers. If a follower receives no message from a leader or candidate before a randomized timeout expires, it becomes a candidate, an intermediate role, and requests votes. A candidate that wins more than half the votes in the current election term becomes the leader. If no candidate wins, a new term begins after another randomized timeout, and the election repeats. The leader receives client requests and distributes them to the other nodes.
* Log synchronization: The leader replicates log entries to followers through the AppendEntries RPC. Each request includes the index and term of the entry immediately preceding the new entries (prevLogIndex and prevLogTerm). If a follower cannot find a matching entry, it rejects the append request. The leader then backs up and retries until it finds the last entry the two logs share. The follower then deletes conflicting entries and appends the leader’s entries.

Raft’s log matching property requires that if two logs contain entries with the same index and term, those entries store the same command, and all preceding entries in the two logs are identical. The leader only appends entries to its own log. It never overwrites or deletes them. The consistency checks in AppendEntries gradually correct followers’ logs.

The leader also sends periodic heartbeats to all followers. If a follower receives no heartbeat before its timeout expires, it may assume the leader is offline and start a new election.
