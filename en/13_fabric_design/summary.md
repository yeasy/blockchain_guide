## Summary

**Fabric assigns execution, ordering, and validation to different roles, which lets organizations choose how to balance throughput, privacy, and fault tolerance.**

*   **Design.** Fabric combines permissioned membership and modular components with data isolation through channels and private data.
*   **Architecture and transaction flow.** Clients initiate transactions, endorsing peers simulate chaincode, and orderers establish a common sequence. Committing peers validate transactions and record entire blocks. Only valid transactions update the world state.
*   **Network protocols.** The Gateway collects endorsements and submits transactions for clients. Gossip handles membership discovery and private data distribution. The ordering service exchanges transactions and blocks through `Broadcast` and `Deliver`.
*   **Performance.** Figures are meaningful only alongside the workload, batching parameters, endorsement policy, and state database. Tuning should start from a measured bottleneck.

The next chapter examines how cloud services and blockchain management platforms deploy and manage such networks.

---
> 📝 **Found an error or have a suggestion?** Please open an [issue](https://github.com/yeasy/blockchain_guide/issues) or submit a [PR](https://github.com/yeasy/blockchain_guide/pulls).
