## ACID Properties and Multiphase Commit

### ACID Properties

ACID stands for four properties: Atomicity, Consistency, Isolation, and Durability.

ACID describes transaction semantics in transaction-based systems such as databases.

Specifically, ACID defines the constraints that govern transactions in the presence of failures, during concurrent execution, and at commit time. Consistency here refers to database integrity constraints and business invariants. It differs from atomic consistency, or linearizability, in CAP, which makes multiple replicas appear to external observers as a single copy.

* Atomicity: Each transaction is atomic. Either all its operations succeed or none take effect. If any operation fails, the system must restore the state that existed before the transaction began.
* Consistency: If a transaction starts from a valid state, it must leave the database in a valid state after commit, satisfying all constraints, trigger rules, referential integrity requirements, and business invariants.
* Isolation: Transactions can run concurrently without interfering with one another. The SQL standard defines four isolation levels, from weakest to strongest: Read Uncommitted, Read Committed, Repeatable Read, and Serializable.
* Durability: State changes persist. Once a transaction commits, the changes it makes are permanent.

An alternative to ACID is BASE (Basic Availability, Soft State, Eventual Consistency), proposed by Dan Pritchett, a technical expert at eBay. Designed for large, highly available distributed systems, BASE favors eventual consistency over strong consistency to gain a measure of availability.

*Note: ACID and BASE are also the English words for an acid and a base. Both often come up in discussions of CAP trade-offs, but consistency in ACID concerns transaction validity, whereas consistency in CAP concerns what clients can observe across replicas. The two meanings are not interchangeable.*

### Two-Phase Commit

Research on consistency in distributed transactions has produced two well-known algorithms: two-phase commit (2PC) and three-phase commit (3PC).

Jim Gray first proposed two-phase commit in his 1979 paper “Notes on Database Operating Systems.” The basic idea is simple. Committing a transaction directly in a distributed system can lead to various failures and conflicts. Splitting the process into two phases, precommit and commit, reduces these risks.

* Precommit (PreCommit): The coordinator initiates a transaction and waits for the results. Each participant executes the transaction without committing it, reports whether it can complete the transaction, and blocks until the coordinator sends instructions.
* Commit (DoCommit): If all participants report success, the coordinator instructs them to commit. Otherwise, it instructs them to roll back.

Two-phase commit is widely used in relational databases and other systems because it is simple and easy to implement. It also has clear drawbacks.

* During the first phase, participants cannot process requests while blocked waiting for instructions, which reduces system availability.
* The coordinator is a single point of failure. Once participants vote to commit, they must wait for the coordinator to decide whether to commit or roll back. If the coordinator fails during the second phase, participants enter an in-doubt state and remain blocked.
* With durable logs and correct recovery mechanisms, two-phase commit aims to guarantee atomic commit. It does not permit data inconsistency. The main risk is prolonged blocking. Atomicity can be violated and inconsistencies can arise only if logs are lost, an operator makes a heuristic decision to commit or roll back, or the implementation is faulty.

### Three-Phase Commit

Three-phase commit addresses the blocking that participants experience during the first phase of two-phase commit. It splits the precommit phase into two steps: a commit inquiry and a precommit.

The full process is as follows:

* Commit inquiry (CanCommit): The coordinator asks participants whether they can commit a transaction. Participants must report whether they are ready, but they need neither commit nor block. This keeps participants from blocking at this stage.
* Precommit (PreCommit): The coordinator checks the responses. If all are affirmative, it asks participants to execute the transaction. Each participant must execute the transaction without committing it and report whether it can complete the transaction. At this point, all participants have already indicated that they are ready.
* Commit (DoCommit): If all participants report success, the coordinator asks them to commit. Otherwise, it instructs them to roll back. During this phase, participants that receive no request proceed with the commit after a timeout.

Three-phase commit mitigates blocking and the coordinator’s role as a single point of failure in two-phase commit, primarily under stronger assumptions such as bounded delays and detectable failures. In the third phase, participants that do not receive a message from the coordinator in time can commit automatically after a timeout. In asynchronous networks or during network partitions, however, timeouts are unreliable indicators of failure, so participants may still reach different decisions.

Two-phase commit addresses atomic commit for distributed transactions but can block if the coordinator fails. Three-phase commit relies on stronger timing assumptions to reduce blocking. Both differ from consensus algorithms such as Paxos and Raft, which use majority replication to continue reaching agreement on commit decisions when some nodes fail.
