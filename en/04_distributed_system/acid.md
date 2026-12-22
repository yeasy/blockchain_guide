## ACID Properties and Multiphase Commit

### ACID Properties

ACID stands for Atomicity, Consistency, Isolation, and Durability. The four properties describe the semantics of transactions in databases and similar systems.

* Atomicity: Either all of a transaction’s operations succeed or none take effect. If any operation fails, the system must restore the state that existed before the transaction began.
* Consistency: If a transaction starts from a valid state, it must leave the database in a valid state after commit, satisfying all constraints, trigger rules, referential integrity requirements, and business invariants.
* Isolation: Concurrent transactions do not interfere with one another. The degree of isolation is configurable. The SQL standard defines four levels, from weakest to strongest: Read Uncommitted, Read Committed, Repeatable Read, and Serializable.
* Durability: Once a transaction commits, the changes it makes are permanent and survive failures.

The counterpart of ACID is BASE, which stands for Basically Available, Soft State, and Eventual Consistency. Eric Brewer and colleagues introduced the term in a [1997 paper](https://people.eecs.berkeley.edu/~brewer/papers/TACC-sosp.pdf), and in 2008 Dan Pritchett of eBay wrote about applying it to partitioned databases. Designed for large, highly available distributed systems, BASE gives up strong consistency and accepts eventual consistency in exchange for availability.

*Note: ACID and BASE are also the English words for an acid and a base. Consistency in ACID concerns the validity of transactions. Consistency in CAP means that multiple replicas appear to clients as a single copy. The two meanings are not interchangeable.*

### Two-Phase Commit

A distributed transaction spans several nodes. Ensuring that all of them commit or all of them roll back is known as the atomic commit problem. The classic solutions are two-phase commit (2PC) and three-phase commit (3PC).

Two-phase commit took shape in the 1970s. Jim Gray gave a systematic description in [Notes on Data Base Operating Systems](https://jimgray.azurewebsites.net/papers/dbos.pdf), published in 1978. A coordinator and several participants carry it out in two phases:

* Prepare, also called voting: The coordinator asks each participant whether it can commit. The participant executes the transaction, writes the log records needed to commit or roll back to durable storage, and then votes yes or no.
* Commit: If every participant votes yes, the coordinator decides to commit. Otherwise, it decides to roll back. It records the decision in its log and then instructs all participants to carry it out.

Two-phase commit is simple and easy to implement, and it is widely used in relational databases and other systems. It has two main limitations:

* After voting yes, a participant must hold its locks until the coordinator’s decision arrives. Other transactions cannot use the affected data in the meantime.
* The coordinator is a single point of failure. If it fails after participants vote but before its decision reaches them, the participants are left in doubt. They can neither commit nor roll back and must block until the coordinator recovers.

The figure below shows two participants. The blue bars mark the period in which a participant that has voted yes holds its locks. If the coordinator fails during that period, the participants can only block and wait.

![Two-phase commit: participants vote, then commit or roll back as the coordinator decides](_images/two_phase_commit.svg)

With durable logs and correct recovery mechanisms, two-phase commit guarantees atomicity. Inconsistencies can arise only if logs are lost, an operator forces a commit or rollback, or the implementation is faulty.

### Three-Phase Commit

Dale Skeen proposed three-phase commit in the 1981 paper [Nonblocking Commit Protocols](https://www.cs.cornell.edu/courses/cs614/2004sp/papers/Ske81.pdf). Its goal is to let the remaining nodes finish a transaction without waiting for a failed coordinator to recover. It adds a precommit phase between voting and commit:

* Voting (CanCommit): This is the same as the prepare phase of two-phase commit. A participant votes yes only after confirming that it can commit.
* Precommit (PreCommit): If any participant votes no, the coordinator instructs everyone to roll back. If all vote yes, it sends a precommit message, which tells participants that the vote was unanimous. Each participant acknowledges the message.
* Commit (DoCommit): After receiving all the acknowledgments, the coordinator instructs participants to commit.

With the extra phase, by the time any node commits, every other node already knows that the vote was unanimous. If the coordinator fails, the remaining nodes choose a backup coordinator, which makes one decision for everyone based on its own state. If it has reached precommit, it commits. Otherwise, it rolls back. Participants must not decide on their own after a timeout. If the coordinator fails after sending precommit messages to only some participants, those that received one would commit while the others rolled back.

Three-phase commit assumes that the network never fails and that node failures can be detected reliably. In an asynchronous network or during a network partition, these assumptions do not hold, and participants may still reach opposite decisions.

Atomic commit also differs from consensus. An atomic commit needs a yes from every participant. Consensus algorithms such as Paxos and Raft need only a majority of nodes to reach a decision, so they can continue when some nodes fail. The two can be combined. [Paxos Commit](https://arxiv.org/abs/cs/0408036), for example, uses Paxos to replicate each participant’s vote, which removes the coordinator as a single point of failure.
