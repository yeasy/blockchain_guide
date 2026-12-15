## Summary

Fabric combines permissioned membership, modular components, and separate channel ledgers. Private data collections restrict access further within a channel.

In the **execute–order–validate** model, clients initiate transactions, endorsing peers simulate chaincode, and orderers establish a common sequence. Committing peers validate transactions and record entire blocks. Only valid transactions update the world state. The Gateway, gossip protocol, and ordering service coordinate these steps.

The separation of roles lets organizations choose how to balance throughput, privacy, and fault tolerance. The next chapter examines how cloud services and blockchain management platforms put these design choices into practice.

---
> 📝 **Found an error or have a suggestion?** Please open an [issue](https://github.com/yeasy/blockchain_guide/issues) or submit a [PR](https://github.com/yeasy/blockchain_guide/pulls).
