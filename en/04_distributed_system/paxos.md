## Paxos and Raft

Suppose nodes may crash and messages may be lost or duplicated, but no node is malicious and message contents are never wrong. Reaching consensus under these conditions is often called the Paxos problem, after the story Leslie Lamport used to describe the algorithm, set on the island of Paxos. The main algorithms for solving it are the Paxos family and Raft.

### Paxos

In 1988, Brian M. Oki and Barbara H. Liskov proposed a primary-copy replication protocol in their paper “Viewstamped Replication: A New Primary Copy Method to Support Highly-Available Distributed Systems.” Its consensus component is very close to Paxos.

Leslie Lamport independently completed the [Paxos](https://www.microsoft.com/en-us/research/publication/part-time-parliament/) algorithm in 1989. The paper, “The Part-Time Parliament,” was submitted in 1990 but did not appear in *ACM Transactions on Computer Systems* (TOCS) until 1998. Paxos is used in systems such as Google’s Chubby. ZooKeeper uses the ZAB protocol, which has similar goals. Lamport received the 2013 Turing Award for contributions to distributed systems.

The paper tells a fictional story. On the ancient Aegean island of Paxos, members of parliament voted on proposals by exchanging messages through messengers. Members could leave, and messengers could get lost or deliver the same message more than once. Many readers found this style hard to follow. In 2001, Lamport published [“Paxos Made Simple”](https://lamport.azurewebsites.net/pubs/paxos-simple.pdf) to explain the algorithm again.

#### Basic Principles

The algorithm defines three logical roles:

* Proposer: Makes proposals. Each proposal consists of a unique number and a value.
* Acceptor: Votes on proposals by deciding whether to accept them.
* Learner: Learns which value was chosen. It does not vote.

In practice, a server usually plays all three roles. Clients send requests to a server, which makes proposals on their behalf.

Once a majority of acceptors accept a proposal, its value is chosen and becomes the decision. The algorithm must meet two kinds of requirements:

* Safety: No wrong outcome can occur.
    * Only a value that has been proposed can be chosen.
    * Only one value is chosen in a single execution.
    * A node never believes that a value has been chosen unless it actually has been.
* Liveness: A value is eventually chosen once a majority of acceptors and the network are working normally and a stable proposer emerges.

Safety always holds, whereas liveness depends on those conditions. If several proposers keep interrupting one another with higher numbers, the system can enter a livelock and never choose a value. Real systems usually elect a leader to make proposals and elect a new one after a timeout.

Paxos has been highly influential. The Chubby paper notes that [every working protocol for asynchronous consensus its author had encountered was, at its core, Paxos](https://static.googleusercontent.com/media/research.google.com/en//archive/chubby-osdi06.pdf). The following sections start with simple cases and work up to the general case to show why the algorithm is designed as it is.

#### One Proposer + Multiple Acceptors

If only one designated node can act as the proposer, reaching consensus is straightforward. There are no competing proposals, so a proposal passes as soon as the proposer receives votes from a majority of acceptors.

If the proposer fails, however, the entire system stops working.

#### Multiple Proposers + One Acceptor

If only one designated node can act as the acceptor, consensus is again straightforward. The acceptor chooses the first proposal it receives and informs the other proposers.

If the acceptor fails, however, the system stops working as well.

Both cases resemble the primary-replica model. They are simple and widely used, but each has a single point of failure.

#### Multiple Proposers + Multiple Acceptors

Avoiding a single point of failure means allowing multiple proposers and multiple acceptors at the same time.

One option is to ensure that only one proposer is active in any given period, which reduces the problem to the single-proposer case. But getting all nodes to agree on who the proposer is amounts to a consensus problem in its own right.

Another option is to allow multiple proposers at once. If each acceptor accepts only the first proposal it receives, different acceptors may accept different proposals, and none may win a majority. Acceptors must therefore be able to accept more than one proposal and use proposal numbers to tell newer ones from older ones.

Proposal numbers must be unique and totally ordered. A common scheme combines a round number with a node ID. Each time, the proposer picks a round higher than any it has seen.

Because an acceptor can accept several proposals over time, the algorithm must guarantee that once a value is chosen, every proposal chosen later has the same value. Paxos uses two phases to ensure this. They resemble the two-phase commit described in the previous section, but only a majority of nodes needs to reply.

#### Committing in Two Phases

**Prepare phase**:

* The proposer picks a number n and sends a prepare request to a majority of acceptors.
* Acceptor i keeps M_i, the highest number it has promised. If n > M_i, it sets M_i = n, promises not to accept proposals numbered below n, and returns P_i, the highest-numbered proposal it has accepted, or an empty result if it has accepted none. The proposer thus learns of any value that may already have been chosen.

**Accept phase**:

* Once a majority of acceptors have promised n, the proposer sends an accept request numbered n. If any replies contain accepted proposals, it uses the value of the highest-numbered one. Otherwise, it can specify any value. If it fails to obtain promises from a majority, it starts the prepare phase again with a higher number.
* When acceptor i receives an accept request numbered n, it accepts the proposal if n >= M_i, sets M_i = n, and updates P_i to that proposal. Otherwise, it rejects or ignores the request.

An acceptor must write M_i and P_i to durable storage before it replies. Otherwise, it might break an earlier promise after a crash and restart.

When a majority of acceptors accept proposals with the same number, the value of that proposal is chosen. Any two majorities share at least one acceptor, so a proposer with a higher number always learns of a chosen value during the prepare phase and proposes the same value.

The figure below shows one proposer and three acceptors. Acceptor 3 does not respond, but the other two form a majority, so the outcome is unaffected.

![The two phases of Paxos: obtain promises from a majority, then ask a majority to accept](_images/paxos_phases.svg)

### Raft

The Paxos papers mainly describe how to reach consensus on a single value. Extending the algorithm to a series of values is known as Multi-Paxos, but the papers leave out many implementation details. Later algorithms, including Fast Paxos, ZooKeeper Atomic Broadcast (ZAB), and Raft, focus on efficiency and ease of implementation.

Diego Ongaro and John Ousterhout of Stanford University proposed [Raft](https://raft.github.io/raft.pdf) in their 2014 paper “In Search of an Understandable Consensus Algorithm.” Their goal was an algorithm that is easy to understand and implement. Raft produces results equivalent to Multi-Paxos, but its structure is different and closer to Viewstamped Replication. It first elects a leader to simplify the process, and it treats leader election, log replication, and safety separately.

Raft defines three roles: leader, candidate, and follower. Time is divided into consecutive terms, and at most one leader is elected in each term. Log entries flow in only one direction, from the leader to the followers.

A typical execution works as follows:

* Leader election: All nodes start as followers, and the leader sends them periodic heartbeats. If a follower neither hears from a leader nor grants its vote to a candidate before a randomized timeout expires, it becomes a candidate, starts a new term, and requests votes. Each node casts at most one vote per term and refuses candidates whose logs are less up to date than its own. A candidate that wins more than half the votes becomes the leader. If no candidate wins, a new term begins after another randomized timeout.
* Log replication: The leader receives client requests, writes them to its own log, and replicates the entries to followers through the AppendEntries RPC. Each request includes the index and term of the entry immediately preceding the new entries (prevLogIndex and prevLogTerm). If a follower cannot find a matching entry, it rejects the request. The leader then backs up and retries until it finds the last entry the two logs share. The follower deletes any conflicting entries after that point and appends the leader’s entries.
* Commit: The leader can commit an entry from its current term once a majority of nodes have stored it. All earlier entries are committed along with it. For an entry left over from a previous term, the leader cannot conclude that it is committed merely because a majority of nodes have stored it.

Raft’s log matching property requires that if two logs contain entries with the same index and term, those entries store the same command, and all preceding entries in the two logs are identical. The leader only appends to its own log. It never overwrites or deletes entries.
