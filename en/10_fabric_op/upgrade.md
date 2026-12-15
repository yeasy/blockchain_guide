## Upgrading Fabric

Classic Fabric supports rolling upgrades between compatible releases. Check the prerequisites for each version before upgrading. Fabric-X is a separate implementation with its own migration requirements.

A network upgrade primarily involves the following resources:

* Core components, including the peer, orderer, and CA programs.
* Capability settings. Update the version numbers of the supported capability sets in the channel configuration to enable new features.
* Third-party resources, including dependencies such as CouchDB and the Kafka ordering service, which some older networks may still use. You must migrate away from Kafka before upgrading to Fabric 3.x.

### Support Status and Migration Matrix

Starting point | Target | Upgrade or migration path | Required steps | Conclusion
--- | --- | --- | --- | ---
Classic Fabric v1.4.x | Classic Fabric 2.5 LTS | Officially supported rolling upgrade | Back up data. Resolve chaincode shim/runtime compatibility issues. Run `peer node upgrade-dbs` on peers. Enable `V2_0`/`V2_5` capabilities and migrate to the v2 chaincode lifecycle only after upgrading the nodes. | Supported. Do not skip the steps specific to the v1.4-to-v2.x upgrade.
Classic Fabric 1.x before v1.4 | Classic Fabric 2.5 LTS | Current documentation covers no direct upgrade path | First upgrade to v1.4.x using the documentation for the relevant historical release, or rebuild after assessing service downtime, ledger export, and redeployment. | Do not apply the v1.4→2.5 commands directly.
Classic Fabric 2.x/2.5 | Classic Fabric 3.x | Officially supported rolling component upgrade | Before upgrading the binaries, remove Solo/Kafka, migrate all chaincode to the v2 lifecycle, remove the system channel, and enable the Channel Participation API. Configure `OrdererEndpoints` at the organization level. | Once the prerequisites are met, perform a rolling upgrade of orderers and peers, then enable the `V3_0` capability.
Classic Fabric 2.5/3.x | Fabric-X 1.x | Migration to a new platform, not an in-place upgrade of classic Fabric | Set up a separate test network. Revalidate clients, smart contracts, MSPs/policies, state and historical data imports, performance, and disaster recovery. Plan for dual writes, a cutover with downtime, or rollback. | **There is no officially supported direct upgrade path that lets you replace the images and keep using the existing ledger.**

The following official sources document these distinctions:

* The [Fabric 2.5 documentation](https://hyperledger-fabric.readthedocs.io/en/release-2.5/whatsnew.html) identifies 2.5.x as an LTS release and describes a direct rolling upgrade from v1.4.x to 2.5.x. The [2.5 upgrade considerations](https://hyperledger-fabric.readthedocs.io/en/release-2.5/upgrade_to_newest_version.html) describe the database and chaincode lifecycle migration steps.
* The [Fabric 3.x upgrade considerations](https://hyperledger-fabric.readthedocs.io/en/latest/upgrade_to_newest_version.html) explicitly state that Fabric 3.x removes Solo, Kafka, and the v1.x chaincode lifecycle. The [capabilities documentation](https://hyperledger-fabric.readthedocs.io/en/latest/capabilities_concept.html) requires networks that still use a system channel to migrate to the Channel Participation API first.
* LF Decentralized Trust [describes classic Fabric and Fabric-X as two distinct implementations](https://www.lfdecentralizedtrust.org/projects/fabric). The [Fabric-X roadmap](https://www.lfdecentralizedtrust.org/blog/the-hyperledger-fabric-x-roadmap) explains that Fabric-X uses new programming, ordering, and commit architectures and that compatibility with classic Fabric chaincode is still under investigation. Compatibility in specific areas of the Fabric-X API or ledger format therefore does not imply a commitment to support upgrades from classic Fabric.

### Capability Types

Fabric 1.1.0 introduced capabilities in the channel configuration to reduce the risk of forks when nodes run different component versions. Capabilities specify which features nodes must support and enable. A node running a version below the required level cannot join the channel or automatically leaves it. Newer nodes on the channel apply only the checks in the specified feature set during commit validation (see core/handlers/validation/builtin).

There are currently three capability types, each with a different scope, as shown below.

Type | Function  | Configuration path
--- | --- | ---
Channel capabilities | Apply to the entire channel. Both orderers and peers must meet these requirements. | /Channel/Capabilities
Orderer capabilities | Apply to the ordering service and affect only orderers. | /Channel/Orderer/Capabilities
Application capabilities | Apply to applications and affect only peers. | /Channel/Application/Capabilities

To enable a capability, update the corresponding setting in the channel configuration. For example, you can set the channel and orderer capabilities to v1.1.0 and the application capabilities to v1.3.0. In this case, the channel requires orderers running at least v1.1.0 (the higher of the channel and orderer requirements) and peers running at least v1.3.0 (the higher of the channel and application requirements). Even if the orderers and peers run newer versions, such as v2.x, they enable only the specified capability sets.

Only advance capabilities to newer versions. Do not roll them back. For example, you can upgrade from capability level v1.3.0 to v1.4.0, but reversing the change serves no purpose. Even if older nodes could join the channel, they would still be unable to process transactions from the period when the newer capabilities were enabled.

The following table lists the versions and features of each capability set (see common/capabilities). Capability versions do not necessarily match software versions.

Capability version | First software version | Type | Features
--- | --- | --- | ---
ChannelV1_1 | v1.1.0 | Channel | Marker only. Requires software version 1.1.0 or later.
ChannelV1_3 | v1.3.0 | Channel | Supports idemix.
OrdererV1_1 | v1.1.0 | Orderer | Resubmission and identity expiration checks.
OrdererV1_4_2 | v1.4.2 | Orderer | Introduces consensus type migration, allowing the ordering service to switch from Kafka to Raft.
OrdererV2_0 | v2.0.0 | Orderer | Inherits consensus type migration from V1_4_2. There is no V3_0 orderer capability.
ApplicationV1_1 |v1.1.0 | Application | Prohibits duplicate transaction IDs within a block.
ApplicationV1_2 |v1.2.0 | Application | Full support for private data, updates to private data collection membership settings, and fine-grained access control lists (ACLs) for channel resources.
ApplicationV1_3 |v1.3.0 | Application | Supports key-level endorsement.
ApplicationV2_0 |v2.0.0 | Application | Introduces the new chaincode lifecycle and the corresponding chaincode commands.
ApplicationV2_5 |v2.5.0 | Application | Supports Purge Private Data.
ChannelV2_0 | v2.0.0 | Channel | Complements the V2_0 application and orderer capabilities.
ChannelV3_0 | v3.0.0 | Channel | Channel capability for Fabric 3.x (required for the BFT ordering service).

### Recommended Upgrade Procedure

#### Upgrading the Ordering Service

The upgrade is relatively straightforward if the ordering mode stays the same.

Stop one orderer at a time and back up its local data, including identity files, ledger data, and configuration files.

Upgrade the ordering service software. Restart the orderer and verify that it works correctly, for example, by retrieving blocks and sending transactions.

*Note: Fabric officially deprecated the Kafka ordering service in v2.3. Complete the migration from Kafka to Raft before upgrading to v3.x. For new networks, **Raft** remains the safer default. Evaluate BFT separately when you have a specific need for Byzantine fault tolerance. Do not assume it is the preferred default for v3.0 and later.*

#### Upgrading Peers

Stop one peer at a time and back up its local data, including identity files, ledger data, chaincode packages, and configuration files.

Upgrade the peer software. Restart the peer and verify that it works correctly, for example, by running queries and sending transaction proposals.

If a chaincode package uses older third-party libraries or shim packages, or if it needs to use new APIs, upgrade the chaincode as well.

#### Upgrading the CA Service

Stop the Fabric-CA service and back up the database.

Upgrade the fabric-ca software, restart the service, and verify that it works correctly, for example, by retrieving the root certificate.

```bash
$ fabric-ca-client getcacert -u https://<fabric-ca-server>:7054 --tls.certfiles tls-cert.pem
```

#### Upgrading the Channel Configuration

Submit a channel update request in the new format. In particular, set the relevant capability fields to the new versions.

Older Fabric 2.x networks that still have a system channel must follow the official procedure to migrate to the Channel Participation API and remove the system channel before upgrading to Fabric 3.x. Fabric 3.x no longer supports system channels or the creation of application channels through a system channel.

Update capabilities one channel at a time. First, verify that the orderer and peer binaries meet the target capability requirements. Then update the Channel, Orderer, and Application capabilities for each application channel. After the update, test network operations such as retrieving new blocks, submitting configuration updates, and invoking chaincode.

#### Upgrading Third-Party Components

Back up data files before upgrading third-party components such as CouchDB.

When upgrading from CouchDB 1.x to a later version, you can follow the [CouchDB upgrade guide](https://docs.couchdb.org/en/stable/install/upgrading.html).

If the network still uses the Kafka ordering service, the safer approach is to follow the official migration documentation and switch to Raft as soon as possible, then proceed with the Fabric major version upgrade. Avoid further Kafka upgrades.
