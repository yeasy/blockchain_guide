## Starting a Local Fabric Network

These instructions, based on Fabric 2.5.17, start each network component manually. For a shorter introduction, complete the [container exercise](start_docker.md) first.

Fabric 2.3 introduced the Channel Participation API, which creates application channels without a system channel. Fabric 3.x removed the system channel. This section uses the API in the following steps:

* **Plan the network topology**. Identify the consortium members, the orderers in the cluster, and the initial member organizations of each application channel.
* **Prepare the configuration**. Define the organizations, issue identity certificates, generate the application channel’s genesis block, and prepare the files needed for later configuration updates.
* **Start the orderers**. Start each orderer with `BootstrapMethod: none`. Orderers no longer depend on a system channel genesis block.
* **Start the peers**. Each organization starts its peers according to their assigned roles.
* **Create the channel**. Use `osnadmin channel join` to submit the application channel’s genesis block and join the orderers to the channel.
* **Join the channel**. Peers use the same genesis block to join the channel.

The diagram below shows the legacy startup sequence for comparison.

![Legacy Fabric network startup with a system channel](_images/network_bootup.svg)

*The legacy workflow generated a system channel genesis block, channel creation transactions, and anchor peer updates before starting the nodes. For the current workflow, generate each application channel’s genesis block and join the orderers with `osnadmin channel join`. Peers join using the same block.*

### Planning the Initial Network Topology

The example network has three orderers, four peers, and a client. The client generates the startup files and runs administrative commands.

![Three Raft orderers and four peers in two organizations](_images/network_topology.svg)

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
Channel configuration update envelope | Clients | Current channel configuration block | Used for subsequent updates to anchor peers, organizations, policies, and other channel settings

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

After editing the configuration, run `extend` to generate the added identities.

```bash
$ cryptogen extend \
    --config=./crypto-config.yaml \
    --input ./crypto-config
```

The generated directory has the following structure. The contents of org2.example.com match those of org1.example.com and are omitted here.

```bash
$ tree -L 4 crypto-config
crypto-config
|-- ordererOrganizations
|   `-- example.com
|       |-- ca
|       |   |-- ca.example.com-cert.pem
|       |   `-- priv_sk
|       |-- msp
|       |   |-- admincerts
|       |   |-- cacerts
|       |   `-- tlscacerts
|       |-- orderers
|       |   |-- orderer0.example.com
|       |   |-- orderer1.example.com
|       |   `-- orderer2.example.com
|       |-- tlsca
|       |   |-- priv_sk
|       |   `-- tlsca.example.com-cert.pem
|       `-- users
|           `-- Admin@example.com
`-- peerOrganizations
    |-- org1.example.com
    |   |-- ca
    |   |   |-- ca.org1.example.com-cert.pem
    |   |   `-- priv_sk
    |   |-- msp
    |   |   |-- admincerts
    |   |   |-- cacerts
    |   |   |-- config.yaml
    |   |   `-- tlscacerts
    |   |-- peers
    |   |   |-- peer0.org1.example.com
    |   |   `-- peer1.org1.example.com
    |   |-- tlsca
    |   |   |-- priv_sk
    |   |   `-- tlsca.org1.example.com-cert.pem
    |   `-- users
    |       |-- Admin@org1.example.com
    |       `-- User1@org1.example.com
    `-- org2.example.com
        `-- ...
```

`ordererOrganizations` contains credentials for the ordering organization and its three orderers. `peerOrganizations` contains credentials for both peer organizations and their four peers. Each entity has an `msp` directory for identity credentials and a `tls` directory for TLS certificates and private keys.

Each node and user directory contains an `msp` subdirectory for identity materials and a `tls` subdirectory for TLS certificates and private keys. Organizations with NodeOUs enabled use `config.yaml` to recognize administrators, peers, and clients from the organizational unit in their certificates, so their `admincerts` directories are empty.

For each orderer, copy the contents of `ordererOrganizations/example.com/orderers/ordererX.example.com`, including `msp` and `tls`, to the orderer’s configuration directory (default `/etc/hyperledger/fabric`).

For each peer, copy its identity files from `peerOrganizations`. For example, on Org1’s `peer0`, copy the contents of `peerOrganizations/org1.example.com/peers/peer0.org1.example.com`, including `msp` and `tls`, to the peer’s configuration directory (default `/etc/hyperledger/fabric`).

On the client, copy the directory for the intended user identity. For Org1’s administrator, use `peerOrganizations/org1.example.com/users/Admin@org1.example.com/`.

#### Generating the Application Channel Genesis Block

Each application channel has its own genesis block. It contains the channel configuration, including the ordering service, application organizations, policies, and capabilities. The `configtxgen` tool generates the block from `configtx.yaml`.

The following configuration is based on the official `sampleconfig/configtx.yaml`. Relative paths in `MSPDir` and the certificate fields are resolved from the directory containing `configtx.yaml`, so keep this file in the same directory as `crypto-config`.

```yaml
Organizations:
    - &OrdererOrg
        Name: OrdererOrg
        SkipAsForeign: false
        ID: OrdererMSP
        MSPDir: crypto-config/ordererOrganizations/example.com/msp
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
        MSPDir: crypto-config/peerOrganizations/org1.example.com/msp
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
        MSPDir: crypto-config/peerOrganizations/org2.example.com/msp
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
        V2_5: true
Application: &ApplicationDefaults
    ACLs: &ACLsDefault
        _lifecycle/CheckCommitReadiness: /Channel/Application/Writers
        _lifecycle/CommitChaincodeDefinition: /Channel/Application/Writers
        _lifecycle/QueryChaincodeDefinition: /Channel/Application/Writers
        _lifecycle/QueryChaincodeDefinitions: /Channel/Application/Writers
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
        cscc/GetChannelConfig: /Channel/Application/Readers
        peer/Propose: /Channel/Application/Writers
        peer/ChaincodeToChaincode: /Channel/Application/Writers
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

The `V2_5` application capability requires every peer on the channel to run Fabric 2.5 or later. Orderer addresses belong in the ordering organization’s `OrdererEndpoints`. The older global `Orderer.Addresses` setting is no longer the preferred method and cannot be used once the `V3_0` channel capability is enabled.

Use the `TwoOrgsApplicationGenesis` profile to generate the application channel’s genesis block.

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

Distribute the genesis block to the orderer administrators and the administrators of the peers that need to join the channel. Orderers do not load this file at startup. They join the channel afterward through `osnadmin channel join`.

*Note: Channel names may contain only lowercase ASCII letters, digits, periods, and hyphens. Names must begin with a letter and be no longer than 249 characters.*

#### Preparing an Anchor Peer Configuration Update

Anchor peers help peers discover one another across organizations on a channel. Declare the initial anchor peers under `AnchorPeers` in `configtx.yaml`. To change them later, generate a configuration update envelope and submit it with `peer channel update`, as described at the end of this section. Fabric 3.x removed `configtxgen --outputAnchorPeersUpdate`, so new procedures should not depend on it.

### Starting the Orderers

First, verify that the following files and directories are in place in the configuration directory (by default, `/etc/hyperledger/fabric`).

* `orderer.yaml` defines node settings. See `sampleconfig/orderer.yaml` for an example.
* The generated `msp` and `tls` directories contain the orderer’s credentials.
* The server TLS certificate for the admin endpoint and the client TLS certificate used to run `osnadmin`.

You can configure an orderer through a configuration file or environment variables. The following table lists common settings.

Setting (environment variable example) | Purpose | Notes
-- | -- | --
`FABRIC_LOGGING_SPEC=info:orderer.common.blockcutter,orderer.operations=warning:orderer.common.cluster=debug`  | Log level | At least INFO is recommended. Separate module-specific settings with colons
ORDERER_GENERAL_LISTENADDRESS=0.0.0.0 | Service listen address | Defaults to 127.0.0.1, which accepts only local connections
ORDERER_GENERAL_LISTENPORT=7050 | Service listen port | Defaults to 7050
ORDERER_GENERAL_BOOTSTRAPMETHOD=none | How the orderer obtains the genesis block | Defaults to file in 2.5, so set it to none explicitly. Defaults to none in 3.x
ORDERER_CHANNELPARTICIPATION_ENABLED=true | Whether to enable the channel participation API | Disabled by default in 2.5. Enable it before using `osnadmin`. Enabled by default in 3.x
ORDERER_ADMIN_LISTENADDRESS=0.0.0.0:7053 | Admin endpoint listen address | `osnadmin` connects to this endpoint. Defaults to 127.0.0.1:9443. Avoid conflicts with the application port
ORDERER_ADMIN_TLS_ENABLED=true | Whether to enable TLS for the admin endpoint | Enabling TLS is recommended
ORDERER_ADMIN_TLS_PRIVATEKEY=/etc/hyperledger/fabric/admin-tls/server.key | Admin endpoint TLS private key | Use a dedicated certificate for the admin endpoint when possible
ORDERER_ADMIN_TLS_CERTIFICATE=/etc/hyperledger/fabric/admin-tls/server.crt | Admin endpoint TLS certificate | Must match the chain of trust specified by `--ca-file`
ORDERER_ADMIN_TLS_CLIENTAUTHREQUIRED=true | Whether to require a client certificate | Must be true when TLS is enabled for the admin endpoint
ORDERER_ADMIN_TLS_CLIENTROOTCAS=[/etc/hyperledger/fabric/admin-tls/client-ca.crt] | TLS root certificate for admin clients | Used to verify the `osnadmin` client certificate
ORDERER_GENERAL_LOCALMSPID=OrdererMSP | MSP ID | Adjust to match your deployment
ORDERER_GENERAL_LOCALMSPDIR=/etc/hyperledger/fabric/msp | MSP directory path | Must match the path to the files generated by Fabric CA, an enterprise PKI, or cryptogen for testing
ORDERER_GENERAL_TLS_ENABLED=true | Whether to enable TLS | Enable TLS for better security
ORDERER_GENERAL_TLS_PRIVATEKEY=/etc/hyperledger/fabric/tls/server.key | Path to the private signing key when TLS is enabled | Must match the actual file path
ORDERER_GENERAL_TLS_CERTIFICATE=/etc/hyperledger/fabric/tls/server.crt| Path to the identity certificate when TLS is enabled | Must match the actual certificate path
ORDERER_GENERAL_TLS_ROOTCAS=[/etc/hyperledger/fabric/tls/ca.crt] | Path to the trusted root CA certificate when TLS is enabled | Must match the actual certificate path
ORDERER_GENERAL_CLUSTER_CLIENTPRIVATEKEY=/etc/hyperledger/fabric/tls/server.key | Client private key for mutual TLS authentication with other orderers | Used by cluster consensus such as Raft and BFT
ORDERER_GENERAL_CLUSTER_CLIENTCERTIFICATE=/etc/hyperledger/fabric/tls/server.crt | Client certificate for mutual TLS authentication with other orderers | Must match `ClientTLSCert` in `configtx.yaml`
ORDERER_GENERAL_CLUSTER_ROOTCAS=[/etc/hyperledger/fabric/tls/ca.crt] | Trusted server root certificate for mutual TLS authentication with other orderers | Used by cluster consensus such as Raft and BFT
ORDERER_OPERATIONS_LISTENADDRESS=127.0.0.1:8443 | Listen address for the operations REST service | This setting is suitable for local debugging. For remote monitoring, bind to a restricted internal network address and enable TLS and client certificates for the operations service
ORDERER_METRICS_PROVIDER=prometheus | Metrics collection mechanism | statsd, prometheus, or disabled

The operations service listens on a separate port and provides endpoints for log levels, metrics, and health checks. When TLS is enabled, the logging and metrics endpoints require a valid client certificate. In production, use a separate CA to issue these certificates.

Run the following command to start the orderer. After startup, it waits for an administrator to join it to an application channel through `osnadmin`.

```bash
$ orderer start
...
... Registrar initializing without a system channel, number of application channels: 0, with 0 consensus.Chain(s) and 0 follower.Chain(s)
...
... Beginning to serve requests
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
CORE_PEER_ADDRESS=peer0.org1.example.com:7051 | Address used by other peers in the organization | Defaults to 0.0.0.0:7051. Change it for each peer
CORE_PEER_GOSSIP_EXTERNALENDPOINT=peer0.org1.example.com:7051 | Address advertised to peers outside the organization | Set this address separately for each peer. Without it, peers outside the organization cannot discover this peer
CORE_PEER_GOSSIP_USELEADERELECTION=false | Whether to elect a leader peer automatically | Disabled by default. If this and `ORGLEADER` are both true, the peer exits
CORE_PEER_GOSSIP_ORGLEADER=true | Whether this peer acts as the organization’s leader and pulls blocks from the ordering service | Enabled by default. Have each peer receive blocks directly from the ordering service
CORE_PEER_LOCALMSPID=Org1MSP | MSP ID of the peer’s organization | Set this for each peer to match your deployment
CORE_PEER_MSPCONFIGPATH=msp | Relative path to the msp directory | Must match the path to the files generated by Fabric CA, an enterprise PKI, or cryptogen for testing
CORE_VM_ENDPOINT=unix:///var/run/docker.sock | Docker service address | Set this to match your deployment
CORE_VM_DOCKER_HOSTCONFIG_NETWORKMODE=host | Network mode for chaincode containers | Chaincode containers must be able to reach the peer
CORE_PEER_TLS_ENABLED=true | Whether to enable server-side TLS | Enable TLS for better security
CORE_PEER_TLS_CERT_FILE=/etc/hyperledger/fabric/tls/server.crt | Path to the server identity certificate when TLS is enabled | Must match the actual certificate path
CORE_PEER_TLS_KEY_FILE=/etc/hyperledger/fabric/tls/server.key | Path to the server’s private signing key when TLS is enabled | Must match the actual file path
CORE_PEER_TLS_ROOTCERT_FILE=/etc/hyperledger/fabric/tls/ca.crt | Path to the trusted server root CA certificate when TLS is enabled | Must match the actual certificate path
CORE_OPERATIONS_LISTENADDRESS=127.0.0.1:9443 | Listen address for the operations REST service | This setting is suitable for local debugging. For remote monitoring, bind to a restricted internal network address and enable TLS and client certificates for the operations service
CORE_METRICS_PROVIDER=prometheus | Metrics collection mechanism | statsd, prometheus, or disabled

The peer’s operations service also uses a separate port and does not use the channel MSP for access control. When Prometheus is enabled, the service exposes metrics at `/metrics`.

Once configuration is complete, run the following command on each server to start its peer. After a successful startup, the logs contain messages like these.

```bash
$ peer node start
... Starting peer:
 Version: v2.5.17
 Commit SHA: 432ca1e
 Go version: go1.27.5
 OS/Arch: linux/amd64
 Chaincode:
  Base Docker Label: org.hyperledger.fabric
  Docker Namespace: hyperledger
...
... Started peer with ID=[peer0.org1.example.com], network ID=[dev], address=[peer0.org1.example.com:7051]
```

The peer now attempts to discover neighboring peers through gossip, but it has yet to join the application channel.

### Creating a Channel

To create a channel, join the orderers to it through their admin endpoints. The older `peer channel create` command submits a creation transaction to the system channel. It works only on Fabric 2.x networks that still use a system channel and is deprecated in 3.x.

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

On the client, use the Org1 and Org2 administrator identities to join each organization’s peers to the channel, one at a time. For each operation, specify the target peer’s address and the application channel’s genesis block. For example, run the following command for peer0 in Org1.

```bash
$ CORE_PEER_LOCALMSPID="Org1MSP" \
    CORE_PEER_MSPCONFIGPATH=/etc/hyperledger/fabric/crypto-config/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp \
    CORE_PEER_ADDRESS=peer0.org1.example.com:7051 \
    CORE_PEER_TLS_ENABLED=true \
    CORE_PEER_TLS_ROOTCERT_FILE=/etc/hyperledger/fabric/crypto-config/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt \
    peer channel join \
    -b ${APP_CHANNEL_GENESIS_BLOCK}
...
... Successfully submitted proposal to join channel
```

The peer now connects to the ordering service specified in the channel configuration and starts receiving blocks. Block dissemination through gossip is deprecated and may be removed in a future release. In production, configure each peer to receive blocks directly from the ordering service with these settings in `core.yaml`:

```yaml
peer:
  gossip:
    useLeaderElection: false
    orgLeader: true
    state:
      enabled: false
  deliveryclient:
    blockGossipEnabled: false
```

`blockGossipEnabled` defaults to true in 2.5, so disable it explicitly.

### Updating the Anchor Peer Configuration

The channel configuration lists each organization’s anchor peers. Peers contact other organizations’ anchor peers to discover peers in those organizations.

To change its anchor peers, an organization’s administrator retrieves the latest configuration block, decodes it to JSON, and modifies the organization’s `AnchorPeers` in the `Application` group. The administrator then computes the configuration update, wraps it in an envelope, and submits it. For example, after generating `${UPDATE_ANCHOR_ORG1_TX}`, run the following command.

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

Once the update takes effect, peers from different organizations on the same channel can discover and communicate with one another through gossip.
