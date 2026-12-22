## Measuring Performance

A consortium evaluating a blockchain platform needs to measure throughput in transactions per second (TPS), end-to-end latency, resource use, and how performance changes as the network grows.

Early versions of Fabric, such as v0.6, used a more tightly coupled transaction processing model and different consensus implementations. Beginning with 1.x, Fabric adopted the execute–order–validate architecture. Subsequent releases (2.x/3.x) continued to improve the Gateway, state databases, ordering service, and concurrent processing. Any TPS or latency figure must be interpreted in the context of clearly specified load test conditions.

### How the Architecture Affects Performance

Three design choices help explain the difference between early and more recent Fabric releases.

1. **Decoupling computation from consensus**
   In a traditional blockchain, every node must independently execute the smart contracts for every transaction in sequence. Fabric separates simulation in Phase 1 from validation and commit in Phase 3.
   - Only a subset of **endorsing peers** execute smart contracts containing complex business logic, and they can do so in parallel.
   - **Orderers** sequence transactions for each channel and assemble blocks. They leave contract execution to peers, which can use multiple CPU cores for simulation.

2. **Parallel transaction validation**
   Peers can check endorsement signatures and policies for independent transactions in parallel. They must still account for transaction order when checking versions under multiversion concurrency control (MVCC). A valid transaction earlier in a block can invalidate a later read. Neither check requires another execution of the chaincode.

3. **Pluggable consensus**
   Fabric v1.4.1 introduced Raft ordering. Raft tolerates crashes and avoids the all-to-all communication typical of protocols such as PBFT, where message counts can grow as O(N²). Fabric v3.0 added BFT ordering. The extra communication allows a network to tolerate Byzantine faults even when different organizations manage the orderers.

### Benchmarking with Hyperledger Caliper

[Hyperledger Caliper](https://github.com/hyperledger-caliper/caliper) is an open-source benchmarking tool for blockchain networks. It currently supports Fabric.

Caliper runs workloads defined by the tester and produces HTML reports. Its main metrics include the following.
* **Success rate** is the proportion of transactions committed successfully.
* **Throughput** is the number of transactions or queries processed per second.
* **Latency** is the time from submitting a transaction to confirming that it was recorded on the ledger, reported as minimum, maximum, and average values.
* **Resource consumption** covers CPU, memory, network I/O, and other resource usage.

### Interpreting Performance Figures

A throughput or latency figure is meaningful only in the context of the benchmark. Document the settings that affect the result.

* **Workload.** If a client sends one transaction at a time at long intervals, `BatchTimeout` can dominate confirmation latency. Use concurrent requests or multiple clients to test throughput under load.
* **Block batching parameters**. Increasing block size or wait time may improve throughput but usually increases confirmation latency under light loads or for individual transactions.
* **State database and query patterns**. CouchDB supports rich JSON queries but can become a bottleneck under high write throughput, with complex queries, or with large state datasets. Fabric’s [performance guidance](https://hyperledger-fabric.readthedocs.io/en/latest/performance.html) advises against CouchDB for high-throughput applications.
* **Gateway and endorsement policies.** The Gateway simplifies client connections. End-to-end throughput also depends on the `gatewayService` concurrency limit (500 by default), the number of endorsing organizations, and state-based endorsement policies.
* **Private data collections**. According to the same guidance, storing an asset in a private data collection yields about half the TPS of storing it in the world state. Privacy requirements should drive the decision to use one.
* **Environment**. Chaincode complexity, transaction size, CPU, SSD storage, and network bandwidth all matter.

### Common Starting Points for Performance Tuning

Start with a representative workload and identify the bottleneck before changing the configuration.

1. **Adjust block cutting parameters**
   Balance TPS against transaction latency by adjusting `BatchSize` (the maximum transaction count and data volume per block) and `BatchTimeout` (the maximum wait between the arrival of the first transaction and the cutting of the block) in the channel configuration.

2. **Simplify the endorsement policy**
   Check whether the policy requires more endorsements than the application’s trust model demands. Each additional organization can increase network traffic, signature verification work, and time spent waiting for responses.

3. **Optimize chaincode design and avoid MVCC conflicts**
   Transactions that read and update the same key are prone to MVCC conflicts. One may commit successfully while others fail validation. Recording changes as separate deltas or partitioning keys by organization or user can reduce contention.

4. **Use private data only when privacy requires it**
   Private data adds processing, including distribution during endorsement, retrieval at commit time, and authorization checks. Benchmark its effect under the same workload.
