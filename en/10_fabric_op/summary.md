## Summary

**Organizations jointly manage channel configurations and chaincode definitions, and changes must satisfy the corresponding policies. Each organization operates its own nodes, certificates, and backups.**

* Channels. Orderers join a channel through the Channel Participation API, and peers join with `peer channel join`. To change a configuration, compute the difference, then collect the signatures that `mod_policy` requires.
* Nodes. Peers endorse and commit, orderers sequence transactions, and CAs manage identities. Adding or removing an orderer also requires a channel configuration update.
* Chaincode. In the legacy lifecycle, which Fabric 3.0 removed, one party instantiated the chaincode. In the new lifecycle, organizations package, install, approve, and commit, and a majority must approve by default.
* Events. Applications obtain commit status, chaincode events, and block events through the Gateway API.
* Service discovery. The `discover` tool queries a peer for nodes, the channel configuration, and the sets of peers that satisfy an endorsement policy.
* Operations service. Peers and orderers expose log levels, health checks, and metrics through a separate HTTP interface. Restrict access to it.
* Upgrades. Upgrade all nodes first, then raise the channel’s capability versions. Classic Fabric cannot be upgraded in place to Chaguar (formerly Fabric-X).
* SDKs. New applications use Fabric Gateway. The legacy Node.js, Java, and Go SDKs are archived.
* Best practices. Plan resources by role, rotate certificates in advance, and make regular full backups. Ledger snapshots do not replace backups.

To continue with writing chaincode, run the [Go examples in Chapter 11](../11_app_dev/README.md) on your own machine.

---
> To report an error or suggest an improvement, [open an issue](https://github.com/yeasy/blockchain_guide/issues) or [submit a pull request](https://github.com/yeasy/blockchain_guide/pulls).
