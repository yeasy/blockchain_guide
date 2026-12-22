## The CAP Theorem

Eric Brewer of the University of California, Berkeley, proposed the CAP theorem. It [first appeared in fall 1998 and was published in 1999](https://www.infoq.com/articles/cap-twelve-years-later-how-the-rules-have-changed/), and it became widely known through Brewer’s keynote at the 2000 ACM Symposium on Principles of Distributed Computing (PODC). Seth Gilbert and Nancy Lynch of MIT proved it in 2002.

### Definition

The **CAP theorem** states that a distributed system cannot guarantee consistency, availability, and partition tolerance all at once. During a network partition, it must give up either consistency or availability.

* **Consistency** here means linearizability, also called atomic consistency. Each operation appears to take effect at a single instant between the request and the response, as if all clients used one copy of the data. In ACID, consistency has a different meaning. Each transaction must leave the database in a valid state.
* **Availability** means that every request received by a nonfaulty node eventually gets a nonerror response.
* **Partition tolerance** means that the system keeps its promises even when any message between nodes may be lost or delayed, splitting the network into isolated groups. Broken links between data centers, misconfigured switches or firewalls, one-way network failures, and prolonged packet loss can all cause partitions.

Suppose one replica accepts an update while a partition prevents another replica from learning about it. A client then asks the second replica for the latest value. Returning the old value violates consistency. Waiting for the partition to heal violates availability.

CAP is often summarized as “pick two out of three,” but that wording [is misleading](https://www.infoq.com/articles/cap-twelve-years-later-how-the-rules-have-changed/). When there is no partition, a system can provide both consistency and availability. The trade-off arises only during a partition.

*Note: If isolated groups of nodes each assume they have exclusive authority to accept updates, the system enters a “split-brain” state.*

### Applications

The choice depends on the cost of returning stale data compared with the cost of delaying or rejecting a request.

#### Relaxing Consistency

Applications that are less sensitive to inconsistent results can allow updates to take some time to reach every node. During that interval, the system does not guarantee linearizability.

Examples include static web pages, databases serving queries that do not require up-to-the-minute results, caches, DNS, and storage systems that use Gossip or Dynamo-style replication. These systems typically prioritize availability and converge through conflict resolution or background synchronization once the partition heals.

#### Relaxing Availability

Applications that depend heavily on consistent results, such as account balance systems, lock services, and metadata management systems, reject or delay some requests when they cannot confirm the latest state.

Majority-based protocols such as Paxos and Raft, and systems built on such protocols, including ZooKeeper and etcd, fall into this category. The partition containing a majority of nodes can continue to make progress. To avoid producing two different results, a minority partition must stop accepting writes, and it cannot serve linearizable reads.

#### Relaxing Partition Tolerance

For a system that replicates data over a network, partitions are a condition of the environment that its fault model must include. They cannot be relaxed away.

A system can be said to relax partition tolerance only if its fault model excludes network partitions between nodes. Examples include a database that runs on one machine and components that share memory within a single process. Another is a system that assumes a reliable LAN, halts when communication fails, and waits for manual recovery.

Redundant routes, links across availability zones, timeouts, and fault isolation can reduce the likelihood or impact of a partition. They cannot rule one out.
