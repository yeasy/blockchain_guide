## Starting a Local Fabric Network

These instructions start each network component manually. For a shorter introduction, complete the [container exercise](start_docker.md) first.

Fabric 2.3 introduced the Channel Participation API for creating application channels. Fabric 3.x removed the system channel. The steps below use the Channel Participation API.

* **Plan the network topology**. Identify the consortium members, the orderers in the cluster, and the initial member organizations of each application channel.
* **Prepare the configuration**. Define the organizations and issue identity certificates. Use Fabric CA or an enterprise PKI in production and `cryptogen` for testing. Prepare each channel’s genesis block and the files needed for later configuration updates.
* **Start the orderers**. Start each orderer with `BootstrapMethod: none`. Orderers no longer depend on a system channel genesis block.
* **Start the peers**. Each organization starts its peers according to their assigned roles.
* **Create the channel**. Use `configtxgen` to generate the application channel’s genesis block, then use `osnadmin channel join` to join the orderers to the channel.
* **Join the channel**. Peers use the application channel’s genesis block to join the channel.

<!--
* **Use chaincode**. Users deploy chaincode to the network through a client. Once the chaincode container starts, users can invoke the chaincode and submit transactions to the channel.
-->

The original diagram below shows the legacy startup sequence for comparison.

![Legacy Fabric network startup with a system channel](_images/network_bootup.png)

*The legacy workflow generated a system channel genesis block, channel creation transactions, and anchor peer updates before starting the nodes. For the current workflow, generate each application channel’s genesis block and join the orderers with `osnadmin channel join`. Peers join using the same block.*

### Planning the Initial Network Topology

The example network has three orderers, four peers, and a client. The client generates the startup files and runs administrative commands.

![Three Raft orderers and four peers in two organizations](_images/network_topology.png)

*The client at the bottom connects to the ordering service and the peers. Each organization has two peers on `businesschannel`.*

The ordering service uses Raft. Each organization, Org1 and Org2, designates `peer0` as its anchor peer for cross-organization discovery.

### Preparing the Startup Configuration Files

Before starting a Fabric network, generate the required startup files. These include MSP identity files (`msp/*`), TLS identity files (`tls/*`), and the application channel’s genesis block (for example, `businesschannel.genesis.block`).

The following table describes the purpose of each file.

Startup configuration | Used by | Required files | Main purpose
-- | -- | -- | --
MSP files `msp/*` | Peers, orderers, clients | crypto-config.yaml | Contain certificates, private signing keys, and other information that identifies an entity
TLS files `tls/*` | Peers, orderers, clients | crypto-config.yaml | Provide authentication when TLS is enabled
Application channel genesis block file `businesschannel.genesis.block` | Orderers, peers | configtx.yaml | Used to create the application channel through `osnadmin` and to join peers to the channel
Channel configuration update envelope | Clients | configtx.yaml, current channel configuration block | Used for subsequent updates to anchor peers, organizations, policies, and other channel settings

This section focuses on generating these files. Later sections explain their functions in detail.

#### Defining the Organizational Structure and Generating Identity Certificates

Consortium members maintain the network jointly. Each organization provisions its nodes and clients with credentials for authentication and access control.

Fabric CA, an enterprise public key infrastructure (PKI), or OpenSSL can generate certificates and private keys. For a test network, Fabric’s `cryptogen` utility uses Go’s standard cryptography libraries and a local `crypto-config.yaml` file to generate credentials in advance. In production, use Fabric CA or an enterprise PKI for registration, certificate issuance, and rotation.

`crypto-config.yaml` groups organizations under `OrdererOrgs` and `PeerOrgs`. List individual nodes under `Specs` or generate them from a `Template`. The `Users` field specifies how many additional user identities to generate.

This example defines one ordering organization (`example.com`) with three nodes and two peer organizations (`org1.example.com` and `org2.example.com`), each with two peers and one regular user.

```yaml
OrdererOrgs:
  - Name: Orderer
    Domain: example.com
    CA:
        Country: US
        Province: California
        Locality: San Francisco
    Specs:
      - Hostname: orderer0
      - Hostname: orderer1
      - Hostname: orderer2
PeerOrgs:
  - Name: Org1
    Domain: org1.example.com
    EnableNodeOUs: true
    CA:
        Country: US
        Province: California
        Locality: San Francisco
    Template:
      Count: 2
    Users:
      Count: 1
  - Name: Org2
    Domain: org2.example.com
    EnableNodeOUs: true
    CA:
        Country: US
        Province: California
        Locality: San Francisco
    Template:
      Count: 2
    Users:
      Count: 1
```

Generate the identities in the `crypto-config` directory.

```bash
$ cryptogen generate \
    --config=./crypto-config.yaml \
    --output ./crypto-config
```

After editing the configuration, run `extend` to add identities to `crypto-config`.

```bash
$ cryptogen extend \
    --config=./crypto-config.yaml \
    --input ./crypto-config
```

The generated `crypto-config` directory mirrors the organization structure.

```bash
$ tree -L 4 crypto-config
crypto-config
|-- ordererOrganizations
|   `-- example.com
|       |-- ca
|       |   |-- 293def0fc6d07aab625308a3499cd97f8ffccbf9e9769bf4107d6781f5e8072b_sk
|       |   `-- ca.example.com-cert.pem
|       |-- msp
|       |   |-- admincerts/
|       |   |-- cacerts/
|       |   `-- tlscacerts/
|       |-- orderers
|       |   `-- orderer0.example.com/
|       |   `-- orderer1.example.com/
|       |   `-- orderer2.example.com/
|       |-- tlsca
|       |   |-- 2be5353baec06ca695f7c3b04ca0932912601a4411939bfcfd44af18274d5a65_sk
|       |   `-- tlsca.example.com-cert.pem
|       `-- users
|           `-- Admin@example.com/
`-- peerOrganizations
    |-- org1.example.com
    |   |-- ca
    |   |   |-- 501c5f828f58dfa3f7ee844ea4cdd26318256c9b66369727afe8437c08370aee_sk
    |   |   `-- ca.org1.example.com-cert.pem
    |   |-- msp
    |   |   |-- admincerts/
    |   |   |-- cacerts/
    |   |   `-- tlscacerts/
    |   |-- peers
    |   |   |-- peer0.org1.example.com/
    |   |   `-- peer1.org1.example.com/
    |   |-- tlsca
    |   |   |-- 592a08f84c99d6f083b3c5b9898b2ca4eb5fbb9d1e255f67df1fa14c123e4368_sk
    |   |   `-- tlsca.org1.example.com-cert.pem
    |   `-- users
    |       |-- Admin@org1.example.com/
    |       `-- User1@org1.example.com/
    `-- org2.example.com
        |-- ca
        |   |-- 86d97f9eb601868611eab5dc7df88b1f6e91e129160651e683162b958a728162_sk
        |   `-- ca.org2.example.com-cert.pem
        |-- msp
        |   |-- admincerts/
        |   |-- cacerts/
        |   `-- tlscacerts/
        |-- peers
        |   |-- peer0.org2.example.com/
        |   `-- peer1.org2.example.com/
        |-- tlsca
        |   |-- 4b87c416978970948dffadd0639a64a2b03bc89f910cb6d087583f210fb2929d_sk
        |   `-- tlsca.org2.example.com-cert.pem
        `-- users
            |-- Admin@org2.example.com/
            `-- User1@org2.example.com/
```

`ordererOrganizations` contains credentials for the ordering organization and its three orderers. `peerOrganizations` contains credentials for both peer organizations and their four peers. Each entity has an `msp` directory for identity credentials and a `tls` directory for TLS certificates and private keys.

For each orderer, copy the contents of `ordererOrganizations/example.com/orderers/ordererX.example.com`, including `msp` and `tls`, to the orderer’s configuration directory (default `/etc/hyperledger/fabric`).

For each peer, copy its identity files from `peerOrganizations`. For example, on Org1’s `peer0`, copy the contents of `peerOrganizations/org1.example.com/peers/peer0.org1.example.com`, including `msp` and `tls`, to the peer’s configuration directory (default `/etc/hyperledger/fabric`).

On the client, copy the directory for the intended user identity. For Org1’s administrator, use `peerOrganizations/org1.example.com/users/Admin@org1.example.com/`.

#### Generating the Application Channel Genesis Block

Without a system channel, each application channel has its own initial configuration block. After startup, each orderer receives this block through `osnadmin channel join` and joins the channel.

The genesis block contains the channel configuration, including the ordering service, application organizations, policies, and capabilities. You can generate it with `configtxgen`, which reads the `configtx.yaml` file.

`configtx.yaml` defines the network topology and configuration. Use `sampleconfig/configtx.yaml` as a reference. The example below illustrates the fields discussed later in this chapter.

```yaml
Organizations:
    - &OrdererOrg
        Name: OrdererOrg
        SkipAsForeign: false
        ID: OrdererMSP
        MSPDir: msp
        Policies:
            Readers:
                Type: Signature
                Rule: "OR('OrdererMSP.member')"
            Writers:
                Type: Signature
                Rule: "OR('OrdererMSP.member')"
            Admins:
                Type: Signature
                Rule: "OR('OrdererMSP.admin')"
        OrdererEndpoints:
            - "orderer0.example.com:7050"
            - "orderer1.example.com:7050"
            - "orderer2.example.com:7050"

    - &Org1
        Name: Org1MSP
        SkipAsForeign: false
        ID: Org1MSP
        MSPDir: msp
        Policies:
            Readers:
                Type: Signature
                Rule: "OR('Org1MSP.admin', 'Org1MSP.peer', 'Org1MSP.client')"
            Writers:
                Type: Signature
                Rule: "OR('Org1MSP.admin', 'Org1MSP.client')"
            Admins:
                Type: Signature
                Rule: "OR('Org1MSP.admin')"
            Endorsement:
                Type: Signature
                Rule: "OR('Org1MSP.member')"
        AnchorPeers:
            - Host: peer0.org1.example.com
              Port: 7051
    - &Org2
        Name: Org2MSP
        SkipAsForeign: false
        ID: Org2MSP
        MSPDir: msp
        Policies:
            Readers:
                Type: Signature
                Rule: "OR('Org2MSP.admin', 'Org2MSP.peer', 'Org2MSP.client')"
            Writers:
                Type: Signature
                Rule: "OR('Org2MSP.admin', 'Org2MSP.client')"
            Admins:
                Type: Signature
                Rule: "OR('Org2MSP.admin')"
            Endorsement:
                Type: Signature
                Rule: "OR('Org2MSP.member')"
        AnchorPeers:
            - Host: peer0.org2.example.com
              Port: 7051
Capabilities:
    Channel: &ChannelCapabilities
        V2_0: true
    Orderer: &OrdererCapabilities
        V2_0: true
    Application: &ApplicationCapabilities
        V2_0: true
Application: &ApplicationDefaults
    ACLs: &ACLsDefault
        _lifecycle/CommitChaincodeDefinition: /Channel/Application/Writers
        _lifecycle/QueryChaincodeDefinition: /Channel/Application/Readers
        _lifecycle/QueryNamespaceDefinitions: /Channel/Application/Readers
        lscc/ChaincodeExists: /Channel/Application/Readers
        lscc/GetDeploymentSpec: /Channel/Application/Readers
        lscc/GetChaincodeData: /Channel/Application/Readers
        lscc/GetInstantiatedChaincodes: /Channel/Application/Readers
        qscc/GetChainInfo: /Channel/Application/Readers
        qscc/GetBlockByNumber: /Channel/Application/Readers
        qscc/GetBlockByHash: /Channel/Application/Readers
        qscc/GetTransactionByID: /Channel/Application/Readers
        qscc/GetBlockByTxID: /Channel/Application/Readers
        cscc/GetConfigBlock: /Channel/Application/Readers
        peer/Propose: /Channel/Application/Writers
        peer/ChaincodeToChaincode: /Channel/Application/Readers
        event/Block: /Channel/Application/Readers
        event/FilteredBlock: /Channel/Application/Readers
    Organizations:
    Policies:
        LifecycleEndorsement:
            Type: ImplicitMeta
            Rule: "MAJORITY Endorsement"
        Endorsement:
            Type: ImplicitMeta
            Rule: "MAJORITY Endorsement"
        Readers:
            Type: ImplicitMeta
            Rule: "ANY Readers"
        Writers:
            Type: ImplicitMeta
            Rule: "ANY Writers"
        Admins:
            Type: ImplicitMeta
            Rule: "MAJORITY Admins"
    Capabilities:
        <<: *ApplicationCapabilities
Orderer: &OrdererDefaults
    OrdererType: etcdraft
    Addresses:
        - orderer0.example.com:7050
        - orderer1.example.com:7050
        - orderer2.example.com:7050
    BatchTimeout: 2s
    BatchSize:
        MaxMessageCount: 500
        AbsoluteMaxBytes: 10 MB
        PreferredMaxBytes: 2 MB
    MaxChannels: 0
    EtcdRaft:
        Consenters:
            - Host: orderer0.example.com
              Port: 7050
              ClientTLSCert: crypto-config/ordererOrganizations/example.com/orderers/orderer0.example.com/tls/server.crt
              ServerTLSCert: crypto-config/ordererOrganizations/example.com/orderers/orderer0.example.com/tls/server.crt
            - Host: orderer1.example.com
              Port: 7050
              ClientTLSCert: crypto-config/ordererOrganizations/example.com/orderers/orderer1.example.com/tls/server.crt
              ServerTLSCert: crypto-config/ordererOrganizations/example.com/orderers/orderer1.example.com/tls/server.crt
            - Host: orderer2.example.com
              Port: 7050
              ClientTLSCert: crypto-config/ordererOrganizations/example.com/orderers/orderer2.example.com/tls/server.crt
              ServerTLSCert: crypto-config/ordererOrganizations/example.com/orderers/orderer2.example.com/tls/server.crt
        Options:
            TickInterval: 500ms
            ElectionTick: 10
            HeartbeatTick: 1
            MaxInflightBlocks: 5
            SnapshotIntervalSize: 16 MB
    Organizations:
    Policies:
        Readers:
            Type: ImplicitMeta
            Rule: "ANY Readers"
        Writers:
            Type: ImplicitMeta
            Rule: "ANY Writers"
        Admins:
            Type: ImplicitMeta
            Rule: "MAJORITY Admins"
        BlockValidation:
            Type: ImplicitMeta
            Rule: "ANY Writers"
    Capabilities:
        <<: *OrdererCapabilities
Channel: &ChannelDefaults
    Policies:
        Readers:
            Type: ImplicitMeta
            Rule: "ANY Readers"
        Writers:
            Type: ImplicitMeta
            Rule: "ANY Writers"
        Admins:
            Type: ImplicitMeta
            Rule: "MAJORITY Admins"
    Capabilities:
        <<: *ChannelCapabilities
Profiles:
    TwoOrgsApplicationGenesis:
        <<: *ChannelDefaults
        Capabilities:
            <<: *ChannelCapabilities
        Orderer:
            <<: *OrdererDefaults
            Organizations:
                - *OrdererOrg
            Capabilities:
                <<: *OrdererCapabilities
        Application:
            <<: *ApplicationDefaults
            Organizations:
                - *Org1
                - *Org2
            Capabilities:
                <<: *ApplicationCapabilities
```

This configuration file defines the `TwoOrgsApplicationGenesis` profile, which you can use to generate the application channel’s initial configuration block directly. The ordering service uses Raft for consensus.

Run the following commands to generate the application channel’s genesis block.

```bash
$ export APP_CHANNEL=businesschannel
$ export APP_CHANNEL_PROFILE=TwoOrgsApplicationGenesis
$ export APP_CHANNEL_GENESIS_BLOCK=${APP_CHANNEL}.genesis.block
$ configtxgen \
    -configPath ./ \
    -channelID ${APP_CHANNEL} \
    -profile ${APP_CHANNEL_PROFILE} \
    -outputBlock ${APP_CHANNEL_GENESIS_BLOCK}
```

Distribute the generated genesis block file to the orderer administrators and the administrators of the peers that need to join the channel. Orderers no longer load this file at startup through `ORDERER_GENERAL_BOOTSTRAPFILE`. They join the channel after startup through `osnadmin channel join`.

*Note: If you use CouchDB as the state database, application channel names may contain only lowercase ASCII characters, periods, and hyphens. Names must begin with a letter and be no longer than 249 characters. See FAB-2487 for details.*

#### Preparing an Anchor Peer Configuration Update

Anchor peers help peers discover one another across organizations on a channel. You can declare the initial anchor peers directly in `AnchorPeers` in the original `configtx.yaml` file. To change anchor peers later, follow the standard channel configuration update procedure to generate a configuration update envelope, then submit it with `peer channel update`.

Fabric 2.5 deprecated `configtxgen --outputAnchorPeersUpdate`, and Fabric 3.x removed it. New procedures should not depend on it.

Once all configuration files are ready, start the network. Start the orderers first, then the peers.

### Starting the Orderers

First, verify that the following files and directories are in place in the configuration directory (by default, `/etc/hyperledger/fabric`).

* `orderer.yaml` defines node settings. See `sampleconfig/orderer.yaml` for an example.
* The generated `msp` and `tls` directories contain the orderer’s credentials.
* The server TLS certificate for the admin endpoint and the client TLS certificate used to run `osnadmin`.

You can configure an orderer through a configuration file or environment variables. The following table lists common settings.

Setting (environment variable example) | Purpose | Notes
-- | -- | --
`FABRIC_LOGGING_SPEC=info:orderer.common.blockcutter,orderer.operations=warning:orderer.common.cluster=debug`  | Log level | At least INFO is recommended. Separate module-specific settings with colons
ORDERER_GENERAL_LISTENADDRESS=0.0.0.0 | Service listen address | Specify a network address when possible
ORDERER_GENERAL_LISTENPORT=7050 | Service listen port | Defaults to 7050
ORDERER_GENERAL_BOOTSTRAPMETHOD=none | How the orderer obtains the genesis block | Must be set to none when operating without a system channel
ORDERER_CHANNELPARTICIPATION_ENABLED=true | Whether to enable the channel participation API | `osnadmin channel join` requires this API
ORDERER_ADMIN_LISTENADDRESS=0.0.0.0:7053 | Admin endpoint listen address | `osnadmin` connects to this endpoint. Avoid conflicts with the application port
ORDERER_ADMIN_TLS_ENABLED=true | Whether to enable TLS for the admin endpoint | Enabling TLS is recommended
ORDERER_ADMIN_TLS_PRIVATEKEY=/etc/hyperledger/fabric/admin-tls/server.key | Admin endpoint TLS private key | Use a dedicated certificate for the admin endpoint when possible
ORDERER_ADMIN_TLS_CERTIFICATE=/etc/hyperledger/fabric/admin-tls/server.crt | Admin endpoint TLS certificate | Must match the chain of trust specified by `--ca-file`
ORDERER_ADMIN_TLS_CLIENTAUTHREQUIRED=true | Whether to require a client certificate | `osnadmin` typically uses mutual TLS
ORDERER_ADMIN_TLS_CLIENTROOTCAS=[/etc/hyperledger/fabric/admin-tls/client-ca.crt] | TLS root certificate for admin clients | Used to verify the `osnadmin` client certificate
ORDERER_GENERAL_LOCALMSPID=OrdererMSP | MSP ID | Adjust to match your deployment
ORDERER_GENERAL_LOCALMSPDIR=/etc/hyperledger/fabric/msp | MSP directory path | Must match the path to the files generated by Fabric CA, an enterprise PKI, or cryptogen for testing
ORDERER_GENERAL_TLS_ENABLED=true | Whether to enable TLS | Enable TLS for better security
ORDERER_GENERAL_TLS_PRIVATEKEY=/etc/hyperledger/fabric/tls/server.key | Path to the private signing key when TLS is enabled | Must match the actual file path
ORDERER_GENERAL_TLS_CERTIFICATE=/etc/hyperledger/fabric/tls/server.crt| Path to the identity certificate when TLS is enabled | Must match the actual certificate path
ORDERER_GENERAL_TLS_ROOTCAS=[/etc/hyperledger/fabric/tls/ca.crt] | Path to the trusted root CA certificate when TLS is enabled | Must match the actual certificate path
ORDERER_GENERAL_CLUSTER_CLIENTPRIVATEKEY=/var/hyperledger/orderer/tls/server.key | Client private key for mutual TLS authentication with other orderers | Used only with Raft
ORDERER_GENERAL_CLUSTER_CLIENTCERTIFICATE=/var/hyperledger/orderer/tls/server.crt | Client certificate for mutual TLS authentication with other orderers | Used only with Raft
ORDERER_GENERAL_CLUSTER_ROOTCAS=[/var/hyperledger/orderer/tls/ca.crt] | Trusted server root certificate for mutual TLS authentication with other orderers | Used only with Raft
ORDERER_OPERATIONS_LISTENADDRESS=127.0.0.1:8443 | Listen address for the operations REST service | This setting is suitable for local debugging. For remote monitoring, bind to a restricted internal network address and enable TLS and client certificates for the operations service
ORDERER_METRICS_PROVIDER=prometheus | Metrics collection mechanism | statsd, prometheus, or disabled

The operations service and metrics use a separate operations endpoint. When TLS is enabled, the logging and metrics APIs require a valid client certificate. In production, use a separate CA to issue certificates for the operations endpoint.

Run the following command to start the orderer. Once the orderer starts without a system channel, it waits for an administrator to join it to an application channel through `osnadmin`.

```bash
$ orderer start
...
Registrar initializing without a system channel, number of application channels: 0
Starting orderer
...
```

### Starting the Peers

First, verify that the following files and directories are in place in the configuration directory (by default, `/etc/hyperledger/fabric`).

* `core.yaml` defines node settings. See `sampleconfig/core.yaml` for an example.
* The generated `msp` and `tls` directories contain the peer’s credentials.

You can configure a peer through a configuration file or environment variables. The following table lists common settings.

Setting (environment variable example) | Purpose | Notes
-- | -- | --
`FABRIC_LOGGING_SPEC=info:msp,gossip=warning:chaincode=debug` | Log level | At least INFO is recommended. Separate module-specific settings with colons
CORE_PEER_ID=peer0.org1.example.com | Peer ID | Assign each peer a unique ID
CORE_PEER_LISTENADDRESS=0.0.0.0:7051 | Local service listen address | You can restrict the service to a specific network address
CORE_PEER_GOSSIP_EXTERNALENDPOINT=peer0.org1.example.com:7051 | Address advertised to peers outside the organization | Set this address separately for each peer. Without it, peers outside the organization cannot connect to this peer
CORE_PEER_GOSSIP_USELEADERELECTION=true | Whether to elect a leader peer automatically | Automatic election is recommended
CORE_PEER_GOSSIP_ORGLEADER= false | Whether this peer acts as the organization’s leader and pulls blocks from the ordering service | Leave this disabled to allow automatic election
CORE_PEER_LOCALMSPID=Org1MSP | MSP ID of the peer’s organization | Set this for each peer to match your deployment
CORE_PEER_MSPCONFIGPATH=msp | Relative path to the msp directory | Must match the path to the files generated by Fabric CA, an enterprise PKI, or cryptogen for testing
CORE_VM_ENDPOINT=unix:///var/run/docker.sock | Docker service address | Set this to match your deployment
CORE_VM_DOCKER_HOSTCONFIG_NETWORKMODE=host | Network mode for chaincode containers | If set, place the containers on the same network as the peer so they can communicate
CORE_PEER_TLS_ENABLED=true | Whether to enable server-side TLS | Enable TLS for better security
CORE_PEER_TLS_CERT_FILE=/etc/hyperledger/fabric/tls/server.crt | Path to the server identity certificate when TLS is enabled | Must match the actual certificate path
CORE_PEER_TLS_KEY_FILE=/etc/hyperledger/fabric/tls/server.key | Path to the server’s private signing key when TLS is enabled | Must match the actual file path
CORE_PEER_TLS_ROOTCERT_FILE=/etc/hyperledger/fabric/tls/ca.crt | Path to the trusted server root CA certificate when TLS is enabled | Must match the actual certificate path
CORE_OPERATIONS_LISTENADDRESS=127.0.0.1:9443 | Listen address for the operations REST service | This setting is suitable for local debugging. For remote monitoring, bind to a restricted internal network address and enable TLS and client certificates for the operations service
CORE_METRICS_PROVIDER=prometheus | Metrics collection mechanism | statsd, prometheus, or disabled

The peer’s operations endpoint also uses a separate port from the application service. It does not use the channel MSP for access control. When Prometheus is enabled, the operations service exposes metrics at `/metrics`. If TLS is enabled for the operations service, accessing metrics requires a valid client certificate.

Once configuration is complete, run the following command on each server to start its peer service. After a successful startup, the local logs show messages like these.

```bash
$ peer node start
UTC [ledgermgmt] initialize -> INFO 002 Starting peer:
 Version: 2.5.16
 Commit SHA: 83c7930
 Go version: go1.26.4
 OS/Arch: linux/amd64
 Chaincode:
  Base Docker Namespace: hyperledger
  Base Docker Label: org.hyperledger.fabric
  Docker Namespace: hyperledger"
...
UTC [nodeCmd] serve -> INFO 01e Started peer with ID=[name:"peer0.org1.example.com" ], network ID=[dev], address=[peer0.org1.example.com:7051]
...
```

The peer is now running and attempts to discover neighboring peers through gossip.

### Creating a Channel

The peers are running but have yet to join the application channel.

Without a system channel, the key step in creating a channel is to join the orderers to the application channel through their admin endpoints. Clients no longer use `peer channel create` to submit a channel creation transaction to the system channel. Recent versions of the command reference mark `peer channel create` as deprecated. It applies only to older Fabric 2.x networks that still use a system channel.

Each orderer administrator uses `osnadmin channel join` to join the orderer to the channel. The following example joins `orderer0` first. Repeat the procedure for the other orderers.

```bash
$ APP_CHANNEL=businesschannel
$ APP_CHANNEL_GENESIS_BLOCK=${APP_CHANNEL}.genesis.block
$ OSN_TLS_CA_ROOT_CERT=/etc/hyperledger/fabric/admin-tls/tls-ca.crt
$ ADMIN_TLS_SIGN_CERT=/etc/hyperledger/fabric/admin-tls/client.crt
$ ADMIN_TLS_PRIVATE_KEY=/etc/hyperledger/fabric/admin-tls/client.key

$ osnadmin channel join \
    --channelID ${APP_CHANNEL} \
    --config-block ${APP_CHANNEL_GENESIS_BLOCK} \
    -o orderer0.example.com:7053 \
    --ca-file ${OSN_TLS_CA_ROOT_CERT} \
    --client-cert ${ADMIN_TLS_SIGN_CERT} \
    --client-key ${ADMIN_TLS_PRIVATE_KEY}
```

For a Raft channel with three consenters, at least two must join to form a quorum. Check the channel status on an orderer.

```bash
$ osnadmin channel list \
    --channelID ${APP_CHANNEL} \
    -o orderer0.example.com:7053 \
    --ca-file ${OSN_TLS_CA_ROOT_CERT} \
    --client-cert ${ADMIN_TLS_SIGN_CERT} \
    --client-key ${ADMIN_TLS_PRIVATE_KEY}
```

### Joining a Channel

Any peer belonging to a member organization of the application channel can join the channel.

On the client, use the appropriate administrator identity to join all peers in Org1 and Org2 to the new application channel, one at a time. For each operation, specify the target peer’s address and the application channel’s genesis block.

For example, run the following command for peer0 in Org1.

```bash
$ CORE_PEER_LOCALMSPID="Org1MSP" \
    CORE_PEER_MSPCONFIGPATH=/etc/hyperledger/fabric/crypto-config/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp \
    CORE_PEER_ADDRESS=peer0.org1.example.com:7051 \
    peer channel join \
    -b ${APP_CHANNEL_GENESIS_BLOCK}

Peer joined the channel!
```

The peer now connects to the ordering service specified in the application channel configuration and starts receiving blocks. Since version 2.5, Fabric has warned that support for block dissemination through gossip may be removed in a future release. In production, configure peers to receive blocks directly from the ordering service.

### Updating the Anchor Peer Configuration

Anchor peers represent their organizations and exchange information with peers in other organizations. The channel configuration lists each organization’s anchor peers. Peers contact other organizations’ anchor peers to discover peers in those organizations.

Organization administrators can change anchor peers through a channel configuration update. The usual procedure is to retrieve the latest configuration block, decode it to JSON, modify `AnchorPeers` for the relevant organization in the `Application` group, compute the configuration update, wrap it in an envelope, and submit it with `peer channel update`. For example, after generating `${UPDATE_ANCHOR_ORG1_TX}`, submit it with the following command.

```bash
$ CORE_PEER_LOCALMSPID="Org1MSP" \
    CORE_PEER_MSPCONFIGPATH=/etc/hyperledger/fabric/crypto-config/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp \
    peer channel update \
    -o orderer0.example.com:7050 \
    -c ${APP_CHANNEL} \
    -f ${UPDATE_ANCHOR_ORG1_TX} \
    --tls \
    --cafile /etc/hyperledger/fabric/crypto-config/ordererOrganizations/example.com/orderers/orderer0.example.com/msp/tlscacerts/tlsca.example.com-cert.pem
```

Once the anchor peer configuration is updated, peers from different organizations on the same channel can communicate through gossip and jointly maintain the channel ledger. Users can then update ledger records through smart contracts on the channel.
