## The CAP Theorem

Eric Brewer of the University of California, Berkeley, proposed the CAP conjecture at the 2000 ACM Symposium on Principles of Distributed Computing (PODC). Seth Gilbert and Nancy Lynch proved it two years later.

### Definition

The **CAP theorem** states that during a network partition, a distributed system cannot guarantee both consistency and availability.

* **Consistency** means linearizability. Each operation appears to take effect at a single instant between the request and the response, as if all clients used one copy of the data. In ACID, consistency has a different meaning. Each transaction must leave the database in a valid state.
* **Availability** means that every request received by a nonfaulty node gets a nonerror response in finite time.
* **Partition tolerance** means that the protocol accounts for failures that prevent messages from passing between groups of nodes. Broken links, misconfigured switches or firewalls, and prolonged packet loss can all cause partitions.

Suppose one replica accepts an update while a partition prevents another replica from learning about it. A client then asks the second replica for the latest value. Returning the old value violates consistency. Waiting indefinitely for the partition to heal violates availability.

When the network is healthy, the system can provide both guarantees. The trade-off arises during a partition.

*If isolated groups of nodes each assume they have exclusive authority to accept updates, the system enters a “split-brain” state.*

### Applications

The choice depends on the cost of returning stale data compared with the cost of delaying or rejecting a request.

#### Relaxing Consistency

Applications that are less sensitive to inconsistent results can allow updates to take some time to propagate after a new version goes live. During that interval, the system does not guarantee linearizability.

Examples include static web pages, databases serving queries that do not require up-to-the-minute results, caches, DNS, and storage systems that use Gossip or Dynamo-style replication. These systems typically prioritize availability and converge through conflict resolution or background synchronization once the partition heals.

#### Relaxing Availability

Applications that depend heavily on consistent results, such as account balance systems, lock services, and metadata management systems, reject or delay some requests when they cannot confirm the latest state.

Majority-based protocols and systems such as Paxos, Raft, ZooKeeper, and etcd primarily address this situation. The partition containing a majority of nodes can continue to make progress. To avoid producing two different results, a minority partition must stop accepting writes or report that the service is unavailable.

#### Relaxing Partition Tolerance

Designers of systems that replicate data over a network must account for partitions. Designers can exclude partitions from their fault model when, for example, a database runs on one machine or components share memory within a single process. A system that assumes a reliable LAN may halt on communication failure and require manual recovery.

Redundant routes, links across availability zones, timeouts, and fault isolation can reduce the likelihood or impact of a partition. They cannot rule one out.
