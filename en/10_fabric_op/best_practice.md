## Operational Best Practices

Running Fabric in production requires coordination across nodes and organizations. This section covers deployment, maintenance, and security.

### Differences Among Node Roles

Nodes in a Fabric network can serve different roles. Each role handles a different part of the network’s workload and has distinct processing requirements. In production, deploy peers, orderers, and CAs on separate physical or virtual machines.

The ordering service sequences transactions separately for each channel. Each orderer stores the blockchain for the channels it has joined, generating substantial disk traffic. Provision adequate storage and memory, allow at least 1 Gbps of network bandwidth, and deploy a cluster for reliability.

Peers validate transactions, commit blocks, maintain the world state, and verify identities. Endorsing peers also execute chaincode and sign results. Each channel requires a state database and blockchain files. Size CPU, memory, and storage accordingly, allowing extra CPU capacity for signature processing on endorsers. Nodes with many open files, including those using CouchDB, may need a higher `ulimit`.

Chaincode containers maintain little state of their own and mainly consume processing power. They typically run on the same server as the peer. As a starting point, reserve at least 2 GB of free memory and 4 CPU cores for the peer service, and allocate 256 MB of memory and 1/10 of a CPU core to each chaincode container. Then adjust these allocations to suit the chaincode logic and load test results.

### Log Levels

Lower log levels produce more detailed output, which makes debugging easier, but excessive logging slows transaction processing. Production systems usually run at INFO or WARNING. Lower the level temporarily only when troubleshooting.

Fabric supports different log levels for different components. For example, the following setting uses WARNING globally and ERROR for gRPC, which handles a high volume of messages.

```bash
FABRIC_LOGGING_SPEC=warning:grpc=error
```

To track changes in ledger state, use [event listeners](events.md). Do not rely on debug logs.

### Upgrading Chaincode

For the upgrade procedure, see [The Chaincode Lifecycle](chaincode_v2.md). Once committed, the new definition takes effect across the entire channel at the same time. It cannot be tried out at selected organizations only. Before the commit, each organization should ensure that its endorsing peers have the corresponding chaincode package installed. Otherwise, those peers cannot endorse transactions.

The new chaincode must be able to read state data written by the previous version. First, test reads and writes on a test network with data that has the same structure as in production. Then approve and commit the definition on the production channel.

The Fabric documentation [recommends using ordinary chaincode functions for initialization](https://hyperledger-fabric.readthedocs.io/en/release-2.5/upgrade_to_newest_version.html). Check the initialization state in the function to avoid overwriting existing data. With `--init-required`, use `--isInit` only when the current version has not been initialized. If you change the policy and keep the same version, do not initialize it again just because the sequence number increased.

### Organizational Structure

An organization represents the identity of an independent member that helps maintain the network. Each member of a consortium blockchain typically has its own organization. An organization can encompass multiple entities that share a high degree of mutual trust and present a single organizational identity to others.

The gossip protocol uses MSPs as organizational boundaries and disseminates blocks and other data mainly among peers of the same MSP. A one-to-one mapping between organizations and MSPs is therefore generally recommended. Each organization should have its own MSP. Assigning multiple MSPs to one organization can hinder communication among members. Sharing one MSP across multiple organizations can lead to unintended data disclosure across organizational boundaries.

An organization can have multiple member identities. For high availability, deploy multiple peers under the same organization’s MSP, each with its own certificate and private key.

### Certificate Management

Use `cryptogen` only to generate credentials for development and test networks. In production, each organization should use Fabric CA or an external PKI that meets its security requirements. These services handle identity registration, certificate issuance, rotation, and revocation for peers, orderers, administrators, and clients.

An attacker who compromises a CA can issue certificates for any identity. Keep the CA off public networks and restrict access to a small number of authorized users. The root CA’s private key is usually kept offline, and intermediate CAs issue certificates to individual entities. Never use a root certificate directly as an organization administrator’s identity certificate.

Expired certificates stop peers, orderers, and clients from working. Set up expiration alerts and rotate certificates in advance.

### Ledger Backup and Pruning

Estimate disk space requirements based on business needs and transaction throughput. At an average of 100 transactions per second (TPS) and about 1 KB per transaction, a network generates about 3 TB of block data per year. Every transaction carries the certificates and signatures of the client and the endorsing peers, so real transactions are often larger. Base the estimate on measured transaction sizes. In production, plan capacity and set alert thresholds separately for block files, the state database, private data, the history database, and the snapshot directory.

Ledger files reside in `/var/hyperledger/production` by default. They include block files, the state database, private data, the history database, and peer-local metadata. Do not manually delete old block files from an active peer to “prune” its ledger. Otherwise, commands such as `reset`, `rollback`, and `rebuild-dbs` stop working, and the peer may be unable to recover to a consistent state.

Starting with Fabric 2.3, [peer ledger snapshots](https://hyperledger-fabric.readthedocs.io/en/latest/peer_ledger_snapshot.html) allow a new peer to join a channel at a specific block height. Operators can also compare the hashes of snapshots taken at the same height on several peers to check for ledger forks. A snapshot contains only the minimum data needed to join a channel, which is public state, private data hashes, transaction IDs, and collection configuration history. Note the following limits.

* Snapshots cannot replace full peer backups. They also cannot archive, prune, or roll back the ledger of a peer that has already joined the channel.
* Peers that join a channel from a snapshot lack the complete block history. They cannot query blocks from before the snapshot height or use `reset`, `rollback`, or `rebuild-dbs`.
* After joining, a new peer must still pull the private data that it is authorized to access from peers in the collection.
* A peer stops committing blocks on the channel while it generates a snapshot.

Fabric 2.5 and later can also purge private data. This does not prune the public ledger either.

A full backup should capture the peer’s file system, state database (such as CouchDB), private data, MSP, TLS material, and configuration files within a window that ensures consistency across all components. Run recovery drills to verify that the peer can rejoin the network, synchronize blocks, query the ledger, and process chaincode invocations.

### System Tuning

Adjust system caching policies, the maximum number of open file handles, and network settings such as TCP connection timeouts to match the load. If you use containers, you can also adjust their resource limits and access permissions.

Tune third-party software according to its documentation as well. For example, when using CouchDB as the state database, plan separately for authentication, network isolation, backups, and capacity alerts.
