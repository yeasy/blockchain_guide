## Using Multiple Channels

### Viewing Channels in the Test Network

After creating and joining the channel in the [Fabric 3.1.4 exercise](../09_fabric_deploy/start_docker.md), run the following two commands in the same example directory.

```bash
docker exec fabric-cli bash -lc \
  'cd /tmp && source scripts/func.sh && setEnvs 1 0 && peer channel list'
make -j1 test_channel_getinfo
```

The first command should list `businesschannel` on Org1’s first peer. The second reports the ledger height and block hashes on each peer. The height increases as new blocks record transactions and configuration changes. This exercise uses one application channel. The same commands also apply to networks with multiple channels.

### Channel Commands

Use `peer channel` to manage channels from the CLI. The legacy `create` subcommand requires a system channel. Since Fabric 2.3, the recommended workflow uses `osnadmin channel` and the Channel Participation API to manage application channels on orderers.

The target depends on the operation.

Command | Target | Function
-- | -- | --
create | Ordering service | Creates an application channel on a legacy network with a system channel. Fabric 3.x does not support this workflow.
fetch | Ordering service | Retrieves a specified block from the ordering service.
update | Ordering service | Updates the channel configuration, including organization and anchor peer settings.
join  | Peer | Joins a peer to an application channel.
list | Peer | Lists all application channels the peer has joined.
getinfo | Peer | Retrieves basic channel information, including the ledger height, current block hash, and previous block hash.
signconfigtx | Local | Adds a signature to a local channel configuration update.

For detailed usage instructions, run `peer channel <subcommand> --help`.

### Command Options

The `peer channel` command supports the following global options.

Global Option | Type | Description
--- | --- | ---
--connTimeout | duration | Client connection timeout. Defaults to `3s`. A duration must include a unit, as in `3s`.
--keyfile | string | Private key file for mutual TLS authentication with the ordering service
-o, --orderer | string | Ordering service address
--tls | bool | Whether to enable TLS when connecting to the ordering service
--cafile | string | PEM-encoded certificate for the ordering service’s trusted TLS CA
--certfile | string | Certificate file for mutual TLS authentication with the ordering service
--clientauth | bool | Whether to enable mutual TLS authentication when communicating with the ordering service
--ordererTLSHostnameOverride | string | Overrides the hostname used to verify the orderer’s TLS certificate

By default, the client reads the target peer’s address and the client identity from environment variables. Set these variables in advance.

Run `make cli` in the exercise directory to enter the CLI container, then run the following commands. The example script’s `setEnvs 1 0` function call uses the Org1 administrator identity to connect to the organization’s first peer and loads the chain of trust from the mounted test certificates. The addresses, identities, and paths are specific to this test network.

```bash
cd /tmp
source scripts/func.sh
setEnvs 1 0
peer channel list
```

Subsequent examples that call `peer` directly use this CLI environment. For a network you configure yourself, use your own node addresses, MSP, and TLS root certificates.

### Creating a Channel

Starting with Fabric 2.3, the recommended way to create an application channel is through the **Channel Participation API**. First, use `configtxgen -outputBlock` to generate the application channel’s genesis block. Then use `osnadmin channel join` to join each orderer to the channel. Fabric 3.x no longer supports system channels. The `peer channel create` and `configtxgen -outputCreateChannelTx` commands depend on a system channel and are relevant only to legacy Fabric 2.x workflows.

For the steps to create and join the channel in this exercise, see [Starting a Fabric Network with Containers](../09_fabric_deploy/start_docker.md). To generate your own genesis block and administrator certificates, see the [Manual Deployment Reference](../09_fabric_deploy/start_local.md).

#### Creating a Channel on a Legacy Network with a System Channel

On networks with a system channel, an authorized organization administrator can run `peer channel create` with the ordering service address.

The subcommand supports the following options:

* -c, --channelID string: Name of the channel to create.
* -f, --file string: Transaction file to use when creating the channel.
* `--outputBlock string`. Local path for the genesis block. Defaults to `./<channelID>.block`.
* -t, --timeout duration: Channel creation timeout. Defaults to 10 seconds (`10s`).

The client normally reads a channel creation transaction from a file. If no file is supplied, it builds the transaction from `SampleConsortium` and the organization in the local MSP.

![Legacy channel creation using the system channel](_images/channel_create_flow.png)

*The client submits a configuration update to the orderer. Once the channel exists, the client retrieves its genesis block through the Deliver service.*

* The client calls sendCreateChainTransaction() to check the specified configuration transaction file or use the default configuration. It builds a configuration transaction to create the application channel, wraps it in an Envelope, and sets the channel header type to CONFIG_UPDATE.
* The client sends the configuration transaction to the ordering service.
* When the orderer receives the CONFIG_UPDATE message, it verifies that the specified channel does not already exist. It then begins creating the channel and builds its genesis block.
    * The orderer first verifies that all organizations in the channel’s Application configuration belong to the configured Consortium.
    * It then retrieves the Orderer settings from the system channel and creates the application channel configuration. The corresponding mod_policy comes from the consortium settings in the system channel configuration. This step applies only to legacy Fabric 2.x networks with a system channel.
    * Next, the orderer updates the configuration it retrieved using the contents of the CONFIG_UPDATE message. Every configuration item that changes must have its version number updated.
    * The orderer wraps the new channel configuration in an `ORDERER_TRANSACTION` envelope and submits it to the consensus implementation for the system channel.
    * The orderer receives the corresponding message from the consensus implementation and initializes the local ledger, completing the creation of the application channel.
* The client retrieves the channel’s genesis block through the orderer’s `Deliver` gRPC service, as in `peer channel fetch`. The retrieval request carries `SeekInfo` and uses the `DELIVER_SEEK_INFO` header type. The `CONFIG_UPDATE` label in the diagram applies to channel creation.
* By default, the client saves the block as `<channelID>.block` for nodes joining the channel.

The configuration transaction wraps the signed `ConfigUpdateEnvelope` in an `Envelope`.

![Channel configuration transaction structure](_images/channel_create_tx.png)

### Joining a Channel

Use `peer channel join` to join a peer to an application channel. This requires the channel’s genesis block and an administrator identity from the peer’s organization, which must belong to the channel. The peer’s configuration system chaincode (CSCC) handles the request.

The exercise script uses the same application channel genesis block to join all four peers to `businesschannel`. The following command shows how to pass the block when joining a single peer. There is no need to rerun it on a peer that has already joined the channel.

The subcommand supports the following option:

* -b, --blockpath string: Path to the genesis block file

```bash
peer channel join -b "/tmp/channel-artifacts/${APP_CHANNEL_BLOCK}"
```

![Joining a peer to a channel](_images/channel_join_flow.png)

*The administrator signs a proposal containing the genesis block. The target peer processes the request through CSCC and initializes its local ledger.*

* Create a `ChaincodeSpec` for CSCC. Set the first argument to `JoinChain` and the second to the channel’s genesis block.
* Wrap the `ChaincodeSpec` in a `ChaincodeInvocationSpec`.
* Create and sign a `Proposal` with channel header type `CONFIG`.
* The client sends the signed Proposal over gRPC to the endorser (the target peer) by calling `ProcessProposal(ctx context.Context, in *SignedProposal, opts ...grpc.CallOption) (*ProposalResponse, error)`. The peer uses the configuration system chaincode primarily to read the TLS CA root certificates of existing channel members from the configuration block, add them to its local trust store, and initialize the local chain.
* Once initialization is complete, the peer can receive gossip messages and other traffic from the channel.

The diagram below shows how `SignedProposal` encloses a `Proposal` and its invocation parameters.

![SignedProposal for a CSCC JoinChain request](_images/channel_join_signed_proposal.png)

After joining, run `peer channel list` to verify the target peer’s actual channel membership.

### Listing Channels a Peer Has Joined

The `list` subcommand asks the target peer’s configuration system chaincode which channels the peer has joined.

Configure the peer address and administrator identity in the CLI container, then run the command.

```bash
$ peer channel list
Channels peers has joined to:
   businesschannel
```

![Listing the channels a peer has joined](_images/channel_list_flow.png)

*The client calls `GetChannels` on CSCC and reads the channel list from the peer’s response. Only `JoinChain` needs the genesis block shown in the diagram.*

* Create a `ChaincodeSpec` for CSCC with `GetChannels` as its sole argument.
* Wrap the `ChaincodeSpec` in a `ChaincodeInvocationSpec`.
* Create and sign a `Proposal` with channel header type `ENDORSER_TRANSACTION`.
* The client sends the Proposal over gRPC to the endorser (the target peer) by calling `ProcessProposal(ctx context.Context, in *SignedProposal, opts ...grpc.CallOption) (*ProposalResponse, error)`. The peer uses the configuration system chaincode to query and return local chain information.
* Extract and display the channel list from the peer’s response.

The header type and arguments distinguish this request from a join request.

![SignedProposal for a CSCC GetChannels request](_images/channel_list_signed_proposal.png)

### Fetching a Block

The fetch subcommand queries the ordering service for a specified block on a given channel. It writes the block to a local file named chainID_number.block by default.

The command syntax is `peer channel fetch <newest|oldest|config|(number)> [outputfile] [flags]`.

The subcommand supports the following option:

* -c, --channelID string: Name of the channel to fetch the block from.

In the CLI container, you can retrieve the first and latest blocks of `businesschannel` from the ordering service. The following commands temporarily switch to the ordering organization’s administrator identity, write the blocks to a temporary directory in the container, and switch back to the Org1 administrator identity.

```bash
setOrdererEnvs
peer channel fetch oldest /tmp/businesschannel-oldest.block \
  -c "$APP_CHANNEL" -o "$ORDERER0_URL" \
  --tls --cafile "$ORDERER0_TLS_ROOTCERT"

peer channel fetch newest /tmp/businesschannel-newest.block \
  -c "$APP_CHANNEL" -o "$ORDERER0_URL" \
  --tls --cafile "$ORDERER0_TLS_ROOTCERT"
setEnvs 1 0
```

![Requesting a block from the ordering service](_images/channel_fetch_flow.png)

*The client sends a signed `SeekInfo` request to the orderer’s Deliver service and saves the returned block. To retrieve the latest configuration block, it first reads the last configuration index from the newest block.*

* Set `Start` and `Stop` in `SeekInfo` to the same block number to request a single block.
* Sign the `Envelope` containing `SeekInfo` and send it to the ordering service over gRPC with `deliverClient`.
* Once the client receives the block for the specified channel from the orderer, it writes the block to a local file.

For block retrieval, use the `DELIVER_SEEK_INFO` header type. The original diagrams show `CONFIG_UPDATE`, the type used for configuration updates.

![Block retrieval envelope carrying SeekInfo](_images/channel_fetch_envelope.png)

### Updating the Channel Configuration

`peer channel update` sends a configuration update signed by the relevant organizations to the ordering service. In this exercise, `make update_anchors` submits anchor peer configuration updates for both organizations. You do not need to repeat this step once the network startup procedure is complete.

This command also requires a previously generated channel configuration update transaction file that specifies the configuration changes.

The subcommand supports the following options:

* -c, --channelID string: Name of the channel to update.
* -f, --file string: Transaction file to use for the channel update.

`configtxgen --outputAnchorPeersUpdate` was deprecated in Fabric 2.5 and removed in Fabric 3.x. The following commands illustrate the legacy workflow. In newer versions, retrieve the current configuration, compute the difference between the current and proposed configurations, then package the difference as a signed channel configuration update and submit it.

```bash
$ configtxgen \
    -profile ${APP_CHANNEL_PROFILE} \
    -outputAnchorPeersUpdate ./update_anchors.tx \
    -channelID businesschannel \
    -asOrg Org1MSP
$ peer channel update \
    -c businesschannel \
    -o orderer:7050 \
    -f ./update_anchors.tx
```

![Legacy illustration of the channel update workflow](_images/channel_update_flow.png)

*For a channel update, the client submits a signed `CONFIG_UPDATE` envelope directly to the ordering service. The chaincode endorsement exchange shown in this older diagram is unnecessary for `peer channel update`.*

* The client reads the specified configuration transaction file and builds a configuration transaction envelope to update the application channel. It verifies that the channel header type is CONFIG_UPDATE and that the channel ID is present and matches the command-line argument.
* The client signs the update envelope and builds the final signed envelope with the channel header type CONFIG_UPDATE.
* The client sends the configuration transaction over gRPC to the ordering service’s Broadcast interface.
* When the orderer receives the CONFIG_UPDATE message, it identifies it as a configuration message and processes it as follows:
    * `ProcessConfigUpdateMsg()` validates the update against the current configuration and returns a `CONFIG` envelope with the proposed configuration and the associated sequence number.
    * The orderer submits the envelope for consensus, using Raft or BFT in Fabric 3.x, and acknowledges the request.
    * Once ordering is complete, the orderer stores the new configuration transaction in the ledger for peers to retrieve.
* The acknowledgment confirms submission. The ordering service completes processing asynchronously.

The signed transaction contains a `ConfigUpdateEnvelope` with the update and the organizations’ signatures.

![Channel configuration transaction structure](_images/channel_update_tx.png)

### Getting Basic Channel Information

The getinfo subcommand retrieves basic information about a channel from a specified peer, including the ledger height, current block hash, and previous block hash.

The subcommand supports the following option:

* -c, --channelID string: Name of the channel to query.

Query the default peer for information about `businesschannel`.

```bash
$ peer channel getinfo -c businesschannel
Blockchain info: {"height":7,"currentBlockHash":"bHlVT/swOzeJ8JaTXyhStu40QL4JBxZBD695FISJf2o=","previousBlockHash":"ViDfGewz/GRg3wDz68dtg4s9NNojtq3ciBB4VcpGBuk="}
```

![Retrieving channel ledger information from a peer](_images/channel_getinfo_flow.png)

*For `getinfo`, the client calls `GetChainInfo` on the query system chaincode (QSCC). The `GetChannels` label in the original diagram refers to the separate channel-listing operation.*

* Construct a `ChaincodeSpec` for QSCC with two arguments, `GetChainInfo` and the channel name.
* Wrap the `ChaincodeSpec` in a `ChaincodeInvocationSpec`.
* Create and sign a `Proposal` with channel header type `ENDORSER_TRANSACTION`.
* The client sends the signed Proposal over gRPC to the endorser (the target peer) by calling `ProcessProposal(ctx context.Context, in *SignedProposal, opts ...grpc.CallOption) (*ProposalResponse, error)`. The peer uses the query system chaincode (QSCC) to retrieve basic information about the corresponding ledger and return it to the client.

The proposal embeds the query name and channel ID in its invocation arguments.

![SignedProposal for a QSCC GetChainInfo request](_images/channel_getinfo_signed_proposal.png)

### Signing a Channel Configuration Update

The signconfigtx subcommand signs a local channel configuration update transaction. It runs entirely on the client and does not contact a peer or orderer.

The subcommand supports the following option:

* -f, --file string: Channel configuration update transaction file to sign.

For example, the following command adds a signature to a local channel configuration update.

```bash
$ peer channel signconfigtx -f config_delta_env.pb
```
