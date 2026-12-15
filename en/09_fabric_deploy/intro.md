## Overview

Fabric was the Hyperledger community’s first project and remains its most popular distributed ledger implementation. IBM, DAH, and other member companies contributed it to the community in late 2015.

Designed for enterprise use, Fabric is a consortium blockchain that combines established design patterns with newer approaches. Its features include multiple channels, certificate-based identities, privacy protections, and interfaces for operations and management. Its scalable architecture can meet a range of performance requirements. For example, a deployment on virtual machines can achieve a throughput of 3,500 transactions per second (tps) with latency below 1 second (see *Hyperledger Fabric: A Distributed Operating System for Permissioned Blockchains*). With more physical resources, throughput can exceed 10,000 tps.

### Major Release History

Fabric 1.0.0, the first major release, shipped in July 2017. Feedback from users of earlier test releases informed an architectural redesign that substantially improved scalability and support for pluggable components. Subsequent releases continued to improve performance, security, and privacy. Fabric 2.5.x is the current LTS series, and Fabric 3.x is now generally available. The following table summarizes [Fabric’s major releases](https://github.com/hyperledger/fabric/releases).

Version | Release date | New features | Enhancements and improvements
--- | ------- | ---- | ----
1.0.0 | 2017-07-11 | Redesigned architecture with support for multiple channels, Kafka consensus, system chaincode, and distinct node roles | Substantial improvements in performance and scalability
1.1.0 | 2018-03-15 | Node.js chaincode, a chaincode encryption library, access control in chaincode based on certificate attributes, mutual TLS between nodes, and certificate revocation list (CRL) support in Fabric CA. Experimental features included sideDB, idemix, and fine-grained access control. | Substantial performance gains, up to an order of magnitude in some scenarios. Introduced a channel-based event notification model
1.2.0 | 2018-07-04 | Production support for private data, pluggable ESCC and VSCC, fine-grained access control, and automatic service discovery | Improved stability and ease of use
1.3.0 | 2018-10-11 | Production support for Java chaincode, fine-grained state-based endorsement policies, and idemix support for enhanced privacy | Partially redesigned chaincode lifecycle management. Added pagination to improve chaincode queries over large datasets
1.4.0 | 2019-01-09 | RESTful operations APIs for metrics, health checks, and log levels. New environment variables for logging controls | Improved private data handling. New peers automatically retrieve missing private data, and clients can control access to private data
1.4.1 | 2019-04-11 | Introduced an etcd-based Raft ordering service with crash fault tolerance (CFT) | Easier to deploy and operate than Kafka ordering. Each organization can contribute its own orderers
2.0.0 | 2020-01-29 | New channel-based chaincode lifecycle management, a standalone shim library, and external chaincode launchers | Enhanced private data support, removed the system chaincode allowlist, and improved performance
2.2.0 | 2020-07-07 | Long-term support (LTS) release. Enhanced private data handling and reconciliation | Introduced asynchronous block processing and improved the chaincode lifecycle
2.5.0 | 2023-01-23 | Long-term support (LTS) release. Added the ability to purge private data history (requires the V2_5 application capability) | Released amd64/arm64 binaries and images, statically linked the release binaries, and switched Docker images to an Ubuntu base
3.0.0 | 2024-09-17 | Introduced a production-ready Byzantine fault-tolerant (BFT) ordering service based on SmartBFT. Added support for Ed25519 MSP credentials (requires the V3_0 channel capability) | Removed the system channel, Solo/Kafka ordering, the legacy chaincode lifecycle, and the `fabric-tools` image. Switched channel creation to the participation API and `osnadmin`
3.1.0 | 2025-03-18 | Improved chaincode execution performance | Continued maintenance of the 3.x feature release series

*Note: Fabric deprecated the Kafka ordering service in 2.x and removed it in 3.x. Use Raft for new deployments. If you need Byzantine fault tolerance, evaluate the BFT ordering service in Fabric 3.x.*

### Basic Network Structure

A Fabric network relies on peers, ordering nodes, and certificate authorities (CAs). Peers validate transactions and commit blocks. A peer can also endorse transaction proposals.

For details on the network architecture and node roles, see the chapter on [Fabric Architecture and Design](../13_fabric_design/README.md).

Clients submit transactions to the ordering service, which sequences them by channel and groups them into blocks. Peers validate the transactions and commit the blocks to their local ledgers. Only valid transactions update the world state.

The following sections cover installation, deployment, and network startup.
