## Operational Best Practices

Running Fabric in production requires coordination across nodes and organizations. This section covers deployment, maintenance, and security.

### Differences Among Node Roles

Nodes in a Fabric network can serve different roles. Each role handles a different part of the network's workload and has distinct processing requirements.

The ordering service sequences transactions separately for each channel. Each orderer stores the blockchain for the channels it has joined, generating substantial disk traffic. Provision adequate storage and memory, allow at least 1 Gbps of network bandwidth, and deploy a cluster for reliability.

Peers validate transactions, commit blocks, maintain the world state, and verify identities. Endorsing peers also execute chaincode and sign results. Each channel requires a state database and blockchain files. Size CPU, memory, and storage accordingly, allowing extra CPU capacity for signature processing on endorsers. Nodes with many open files, including those using CouchDB, may need a higher `ulimit`.

Chaincode containers maintain little state of their own but perform computations, so they need adequate processing power.

Chaincode containers typically run on the same server as the peer. Reserve at least 2 GB of free memory and 4 CPUs for the peer service. As a general guideline, allocate 256 MB of runtime memory and 1/10 of a CPU core to each chaincode container. Adjust these allocations to suit the chaincode logic.

### Log Levels

Lower log levels produce more detailed output, which makes debugging easier when problems arise. Excessive logging can reduce system throughput, in severe cases by several orders of magnitude.

Tune log levels carefully in production. For systems on the critical path, generally set the log threshold to Warning or higher. For systems off the critical path, Info or higher is usually appropriate.

Fabric supports different log levels for different components. Set the global log level to `warning`. Because gRPC handles a high volume of messages, consider setting its log level to `error`.

To track state changes in the blockchain network, use event listeners or similar mechanisms to reduce the processing load on the network.

### Upgrading Chaincode

To upgrade chaincode in Fabric 2.x or 3.x, package and install the new code, increment `--sequence`, and update the version in the definition. Organizations approve the new definition independently. Once the lifecycle endorsement policy is satisfied (a majority by default), an organization can commit the definition to the channel. See [The Chaincode Lifecycle](chaincode_v2.md).

Unlike the legacy LSCC mechanism in 1.x, upgrades require agreement among organizations. The new definition takes effect across the entire channel. Each organization must still ensure that its endorsing peers have the corresponding chaincode package installed. Otherwise, those peers may be unable to endorse transactions.

To maintain data consistency, the new chaincode must be able to read state data written by the previous version. Incompatible data structures can cause read and write errors. First, use the new version with an incremented `--sequence` to test reads and writes against existing data on a test network or at selected organizations. Once the tests pass, proceed with approval and commitment on the production channel.

Most modern chaincode does not need an explicit `Init` method. If initialization is necessary, specify `--init-required` when approving and committing the definition, then invoke the chaincode once with `--isInit` after commitment. The chaincode's initialization logic must preserve existing state.

### Organizational Structure

An organization represents the identity of an independent member that helps maintain the network. Each member of a consortium blockchain typically has its own organization. An organization can encompass multiple entities that share a high degree of mutual trust and present a single organizational identity to others.

Because the gossip protocol currently disseminates information within the scope of an MSP, a one-to-one mapping between organizations and MSPs is generally recommended. Each organization should have its own MSP. Assigning multiple MSPs to one organization can hinder communication among members. Sharing one MSP across multiple organizations can lead to unintended data disclosure across organizational boundaries.

An organization can have multiple member identities. For high availability, deploy multiple peers under the same organization’s MSP, each with its own signing credentials.

### Certificate Management

Use `cryptogen` to generate credentials for development and test networks. In production, each organization should use Fabric CA, an enterprise PKI, or an intermediate CA that meets its security requirements. These services handle identity registration, certificate issuance, rotation, and revocation for peers, orderers, administrators, and clients.

Fabric CA is central to network security and privacy and requires strong protection. Keep the CA off public networks and restrict access to a small number of authorized users.

Root certificates are often kept offline to limit access and reduce the risk of disclosure. Intermediate certificates are typically used to issue certificates to individual entities. Never use a root certificate directly as an organization administrator's identity certificate.

### Ledger Backup and Pruning

Starting with Fabric 2.3, peer ledger snapshots allow a new peer to join a channel at a specific block height. Operators can also compare snapshot hashes across peers to check for ledger forks. A snapshot is not a full backup. Taking a snapshot does not archive or prune the ledger of a peer that has already joined the channel.

Estimate disk space requirements based on business needs and transaction throughput. At an average of 100 transactions per second (TPS), a network with relatively small transaction messages typically generates about 3 TB of data per year. In production, plan capacity and set alert thresholds separately for block files, the state database, private data, the history database, and the snapshot directory.

Ledger files typically reside in the default directory, `/var/hyperledger/production`. They include block files, the state database, the private data store, the history database, and peer-local metadata. Do not manually delete old block files from an active peer to “prune” its ledger. Doing so will break subsequent administrative operations such as `reset`, `rollback`, and `rebuild-dbs` and may prevent the peer from recovering to a consistent state.

The snapshot directory contains only the minimum data needed to join a channel, such as public state, private data hashes, transaction IDs, and collection configuration history. It excludes private data in plaintext, the complete block history, the MSP, peer configuration, and runtime database files. Consequently:

* Snapshots can be compressed, distributed to new peers, or used to verify consistency.
* Snapshots cannot replace full peer backups or roll a ledger back to an earlier block height.
* Peers that join a channel from a snapshot lack the complete block history and cannot use `reset`, `rollback`, or `rebuild-dbs`, which require a complete set of block files.
* After joining, a peer must retrieve private data through reconciliation with authorized peers in the collection. This may take additional time.
* The private data purge feature in Fabric 2.5 affects only private data state and history. It does not prune the public ledger.

A full backup should capture the peer's file system, state database (such as CouchDB), private data, MSP, TLS material, and configuration files within a window that ensures consistency across all components. Run recovery drills to verify that the peer can rejoin the network, synchronize blocks, query the ledger, and process chaincode invocations.

### System Tuning

As a distributed system, a blockchain requires computing, networking, and storage resources. Tuning the system configuration can improve resource utilization.

For example, adjust system caching policies, the maximum number of open file handles, and network settings such as TCP connection timeouts. If you use containers, you can also adjust their resource limits and access permissions.

Tune third-party software according to its documentation as well. For example, when using CouchDB as the state database, plan separately for authentication, network isolation, backups, and capacity alerts. Older Fabric 2.x networks that still use the Kafka ordering service should migrate to Raft before considering an upgrade to Fabric 3.x.
