# Installing and Deploying Fabric

**Books can teach only so much. Understanding comes with practice.**

Fabric is an open source distributed ledger platform for enterprise consortia. To deploy it, first choose a release series, then prepare the identity materials, channel configuration, and node settings.

If you have Docker running on ARM64, start with [Running a Fabric Network in Containers](start_docker.md). Use Compose to start a local Fabric 3.1.4 network with Raft ordering. Then create `businesschannel` and join the nodes to it. For details on certificates, keys, genesis blocks, and node configuration, see [Starting a Local Fabric Network](start_local.md).

## Version Selection and Migration Constraints

Classic Fabric 2.5.x is the long-term support (LTS) branch. The 3.x series introduces the `V3_0` channel capability and SmartBFT. Chaguar, formerly called Fabric-X, was renamed in November 2026 and became an independent LFDT incubation project. It targets high-throughput digital asset applications with Arma Byzantine fault-tolerant ordering and parallel validation. Its version numbers are separate from those of classic Fabric.

Current or target version | Official status | Recommended path | Key checks before proceeding
--- | --- | --- | ---
Classic Fabric 1.x | A legacy branch that is no longer maintained. Official instructions for a rolling upgrade directly to 2.5.x cover only v1.4.x | Back up the network first. For v1.4.x, follow the 2.5 upgrade documentation. For networks running versions earlier than v1.4, first upgrade to v1.4.x using the relevant historical documentation, or consider rebuilding the network | Update legacy chaincode dependencies, upgrade peer databases, and prepare for the `V2_0` chaincode lifecycle
Classic Fabric 2.5 LTS | The production LTS branch of classic Fabric | For new deployments, use the latest 2.5.x patch release. Existing 2.x networks can roll out an upgrade to 2.5.x | Upgrade the binaries first, then enable the `V2_5` application capability as needed
Classic Fabric 3.x | The current feature branch of classic Fabric | Perform a rolling upgrade from 2.x. While still on 2.x, eliminate dependencies on features removed in 3.x | Replace Kafka/Solo with Raft, migrate from the legacy chaincode lifecycle to the v2 lifecycle, remove the system channel and use the Channel Participation API, and configure `OrdererEndpoints` at the organization level
Chaguar 1.x (formerly Fabric-X) | An independent incubation project for high-throughput digital asset applications | Deploy and validate it separately as a new platform. Plan the migration of applications, identities, governance, and data | You cannot upgrade from classic Fabric 2.5/3.x simply by replacing the binaries. API or block format compatibility does not imply a supported in-place upgrade path

Use the official documentation to guide your decision. See the [Fabric 2.5 LTS overview](https://hyperledger-fabric.readthedocs.io/en/release-2.5/whatsnew.html), [considerations for upgrading from 1.4/2.x to 2.5](https://hyperledger-fabric.readthedocs.io/en/release-2.5/upgrade_to_newest_version.html), [prerequisites for upgrading to Fabric 3.x](https://hyperledger-fabric.readthedocs.io/en/latest/upgrade_to_newest_version.html), [the Chaguar project page](https://www.lfdecentralizedtrust.org/projects/chaguar), and the [Fabric-X roadmap](https://www.lfdecentralizedtrust.org/blog/the-hyperledger-fabric-x-roadmap). For detailed upgrade procedures, see the [upgrade matrix in the operations chapter](../10_fabric_op/upgrade.md).
