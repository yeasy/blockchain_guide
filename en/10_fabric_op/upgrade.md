## Upgrading Fabric

Classic Fabric supports rolling upgrades between compatible releases. Check the prerequisites for each version before upgrading. Chaguar, formerly Fabric-X, is a separate project with its own migration requirements.

A network upgrade primarily involves the following resources:

* Core components, including the peer, orderer, and CA programs.
* Capability settings. Update the version numbers of the supported capability sets in the channel configuration to enable new features.
* Third-party components, including CouchDB and, on some older networks, Kafka.

### Support Status and Migration Matrix

Starting point | Target | Upgrade or migration path | Required steps | Conclusion
--- | --- | --- | --- | ---
Classic Fabric v1.4.x | Classic Fabric 2.5 LTS | Officially supported rolling upgrade | Back up data. Resolve chaincode shim/runtime compatibility issues. Run `peer node upgrade-dbs` on peers. Enable `V2_0`/`V2_5` capabilities and migrate to the v2 chaincode lifecycle only after upgrading the nodes. | Supported. Do not skip the steps specific to the v1.4-to-v2.x upgrade.
Classic Fabric 1.x before v1.4 | Classic Fabric 2.5 LTS | Current documentation covers no direct upgrade path | First upgrade to v1.4.x using the documentation for the relevant historical release, or rebuild after assessing service downtime, ledger export, and redeployment. | Do not apply the v1.4→2.5 commands directly.
Classic Fabric 2.x/2.5 | Classic Fabric 3.x | Officially supported rolling component upgrade | Before upgrading the binaries, remove Solo/Kafka, migrate all chaincode to the v2 lifecycle, remove the system channel, and enable the Channel Participation API. Configure `OrdererEndpoints` at the organization level before enabling the `V3_0` capability. | Once the prerequisites are met, perform a rolling upgrade of orderers and peers, then enable the `V3_0` capability.
Classic Fabric 2.5/3.x | Chaguar 1.x (formerly Fabric-X) | Migration to a new platform, not an in-place upgrade of classic Fabric | Set up a separate test network. Revalidate clients, smart contracts, MSPs/policies, state and historical data imports, performance, and disaster recovery. Plan for dual writes, a cutover with downtime, or rollback. | **There is no officially supported direct upgrade path that lets you replace the images and keep using the existing ledger.**

The following official sources document these distinctions:

* The [Fabric 2.5 documentation](https://hyperledger-fabric.readthedocs.io/en/release-2.5/whatsnew.html) identifies 2.5.x as an LTS release and describes a direct rolling upgrade from v1.4.x to 2.5.x. The [2.5 upgrade considerations](https://hyperledger-fabric.readthedocs.io/en/release-2.5/upgrade_to_newest_version.html) describe the database and chaincode lifecycle migration steps.
* The [Fabric 3.x upgrade considerations](https://hyperledger-fabric.readthedocs.io/en/latest/upgrade_to_newest_version.html) explicitly state that Fabric 3.x removes Solo, Kafka, and the v1.x chaincode lifecycle. The [capabilities documentation](https://hyperledger-fabric.readthedocs.io/en/latest/capabilities_concept.html) requires networks that still use a system channel to migrate to the Channel Participation API first.
* LF Decentralized Trust originally [described classic Fabric and Fabric-X as two distinct implementations](https://www.lfdecentralizedtrust.org/projects/fabric). In November 2026, Fabric-X was renamed Chaguar and became a separate incubating project. The earlier [roadmap](https://www.lfdecentralizedtrust.org/blog/the-hyperledger-fabric-x-roadmap) explains that it uses new programming, ordering, and commit architectures and that compatibility with classic Fabric chaincode is still under investigation. Partial compatibility in its API or ledger format therefore does not mean that you can upgrade directly from classic Fabric.

### Capability Types

Fabric 1.1 introduced capabilities in the channel configuration so that nodes running different versions produce consistent results. Capabilities specify which features nodes must support and enable. A node running a version below the required level deliberately crashes when it reads the corresponding configuration block. Newer nodes enable only the features in the specified capability sets.

There are three capability types, each with a different scope, as shown below.

Type | Function  | Configuration path
--- | --- | ---
Channel capabilities | Apply to the entire channel. Both orderers and peers must meet these requirements. | /Channel/Capabilities
Orderer capabilities | Apply to the ordering service and affect only orderers. | /Channel/Orderer/Capabilities
Application capabilities | Apply to applications and affect only peers. | /Channel/Application/Capabilities

To enable a capability, update the channel configuration. For example, if the channel and orderer capabilities are `V1_1` and the application capability is `V1_3`, orderers must run at least v1.1.0 and peers at least v1.3.0. Even if the nodes run v2.x, they enable only the specified capability sets.

Only advance capabilities to newer versions. Do not roll them back. For example, you can raise the application capability from `V1_3` to `V1_4_2`. Even if you later change it back to `V1_3`, older nodes process blocks in order and still stop at the configuration block that enabled `V1_4_2`.

The following table lists the versions and features of each capability (see [common/capabilities](https://github.com/hyperledger/fabric/tree/main/common/capabilities)). Not every software version has a corresponding capability version.

Capability version | First software version | Type | Features
--- | --- | --- | ---
ChannelV1_1 | v1.1.0 | Channel | Marks that all channel members run v1.1.0 or later.
ChannelV1_3 | v1.3.0 | Channel | Supports Idemix.
ChannelV1_4_2 | v1.4.2 | Channel | Supports organization-level orderer addresses and consensus type migration.
ChannelV1_4_3 | v1.4.3 | Channel | Adds the admin and orderer roles to NodeOUs.
ChannelV2_0 | v2.0.0 | Channel | Adds no features. Kept consistent with the V2_0 application and orderer capabilities.
ChannelV3_0 | v3.0.0 | Channel | Supports the BFT ordering service and the Ed25519 algorithm in MSPs.
OrdererV1_1 | v1.1.0 | Orderer | Resubmission and identity expiration checks.
OrdererV1_4_2 | v1.4.2 | Orderer | Supports consensus type migration, allowing the ordering service to switch from Kafka to Raft.
OrdererV2_0 | v2.0.0 | Orderer | Changes how channel creation transactions are validated. There is no V3_0 orderer capability.
ApplicationV1_1 | v1.1.0 | Application | Prohibits duplicate transaction IDs within a block.
ApplicationV1_2 | v1.2.0 | Application | Full support for private data, updates to private data collection settings, and fine-grained access control lists (ACLs) for channel resources.
ApplicationV1_3 | v1.3.0 | Application | Supports key-level endorsement policies.
ApplicationV1_4_2 | v1.4.2 | Application | Stores the private data of invalid transactions.
ApplicationV2_0 | v2.0.0 | Application | Introduces the new chaincode lifecycle and implicit per-organization private data collections.
ApplicationV2_5 | v2.5.0 | Application | Supports purging private data.

### Recommended Upgrade Procedure

#### Upgrading the Ordering Service

If the consensus type stays the same, stop one orderer at a time and back up its identity files, ledger data, and configuration files. Then upgrade the software and restart the orderer. Verify that it works correctly, for example, by retrieving blocks and sending transactions, before moving on to the next one.

*Note: Kafka and Solo were deprecated in Fabric 2.0 and removed in 3.0. Networks that still use Kafka must follow the [official migration guide](https://hyperledger-fabric.readthedocs.io/en/release-2.5/kafka_raft_migration.html) and switch to Raft before upgrading to 3.x. New networks generally use Raft. Evaluate BFT when you need Byzantine fault tolerance.*

#### Upgrading Peers

Stop one peer at a time and back up its identity files, ledger data, chaincode packages, and configuration files. Then upgrade the software and restart the peer. Verify that it works correctly, for example, by running queries and sending transaction proposals, before moving on to the next one.

If a chaincode package uses older third-party libraries or shim packages, or if it needs to use new APIs, upgrade the chaincode as well.

#### Upgrading the CA Service

Stop the Fabric-CA service and back up the database.

Upgrade the fabric-ca software, restart the service, and verify that it works correctly, for example, by retrieving the root certificate.

```bash
$ fabric-ca-client getcacert -u https://<fabric-ca-server>:7054 --tls.certfiles tls-cert.pem
```

#### Upgrading the Channel Configuration

Update capabilities one channel at a time. First, verify that the orderer and peer binaries meet the target capability requirements. Then follow [the channel configuration update process](channel.md) to update the Channel, Orderer, and Application capabilities for each application channel. After the update, test network operations such as retrieving new blocks, submitting configuration updates, and invoking chaincode.

Check the version string carefully when changing the application capability. Orderers do not verify that an application capability exists. If the configuration names a version that does not exist, every peer on the channel crashes when it reads that block, and another update cannot fix the channel.

#### Upgrading Third-Party Components

Upgrade CouchDB together with the peer that uses it, and back up its data directory first. CouchDB 1.x must first be upgraded to 2.x and its databases converted. See the [CouchDB upgrade guide](https://docs.couchdb.org/en/stable/install/upgrading.html).
