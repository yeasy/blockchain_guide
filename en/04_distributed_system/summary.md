## Chapter Summary

**No consensus algorithm suits every setting. What an algorithm can guarantee depends on its assumptions about failures, delays, and participants.**

Consistency describes the state that multiple replicas present to clients. Consensus lets a group of nodes make the same decision about a value. The FLP theorem shows that in a fully asynchronous system, no deterministic algorithm can guarantee termination if even one process may crash. The CAP theorem shows that a system must choose between consistency and availability during a network partition.

Two-phase and three-phase commit solve the atomic commit problem for distributed transactions and need every participant to agree. Paxos and Raft tolerate crashes of fewer than half the nodes. In a partially synchronous network, Byzantine fault-tolerant algorithms such as PBFT tolerate fewer than 1/3 malicious nodes. A longer time between failures, faster repair, and the removal of single points of failure all improve availability.

To choose an algorithm, first decide which failures the system must tolerate, and then weigh communication cost, latency, and finality.

---
> 📝 **Found an error or have a suggestion?** Please open an [issue](https://github.com/yeasy/blockchain_guide/issues) or submit a [PR](https://github.com/yeasy/blockchain_guide/pulls).
