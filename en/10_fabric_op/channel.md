## Using Multiple Channels

### Viewing Channels in the Test Network

After creating and joining the channel in the [Fabric 3.1.4 exercise](../09_fabric_deploy/start_docker.md), run the following two commands in the same example directory.

```bash
docker exec fabric-cli bash -lc \
  'cd /tmp && source scripts/func.sh && setEnvs 1 0 && peer channel list'
make -j1 test_channel_getinfo
```

The first command should list `businesschannel` on Org1’s first peer. The second reports the ledger height and block hashes on each peer. The height increases as new blocks record transactions and configuration changes. This exercise uses one application channel, but the commands below also apply to networks with several.

### Channel Commands

Use `peer channel` to manage channels from the CLI. The legacy `create` subcommand requires a system channel. Since Fabric 2.3, the recommended workflow uses `osnadmin channel` and the Channel Participation API to create, join, list, and remove application channels on orderers. Peers still join a channel with `peer channel join`.

The target depends on the operation.

Command | Target | Function
-- | -- | --
create | Ordering service | Creates an application channel on a legacy network with a system channel. Fabric 3.x does not support this workflow.
fetch | Ordering service or peer | Retrieves a specified block. The command contacts the ordering service when `-o` is set and the peer otherwise.
update | Ordering service | Updates the channel configuration, including organization and anchor peer settings.
join  | Peer | Joins a peer to an application channel.
joinbysnapshot | Peer | Joins a peer to a channel from a ledger snapshot (Fabric 2.3 and later).
joinbysnapshotstatus | Peer | Reports whether the peer is currently joining a channel from a snapshot.
list | Peer | Lists all application channels the peer has joined.
getinfo | Peer | Retrieves basic channel information, including the ledger height, current block hash, and previous block hash.
signconfigtx | Local | Adds a signature to a local channel configuration update.

For detailed usage instructions, run `peer channel <subcommand> --help`.

### Command Options

The `peer channel` command supports the following global options.

Global Option | Type | Description
--- | --- | ---
--connTimeout | duration | Client connection timeout. Defaults to `3s`. The value must include a unit.
--keyfile | string | Private key file for mutual TLS authentication with the ordering service
-o, --orderer | string | Ordering service address
--tls | bool | Whether to enable TLS when connecting to the ordering service
--cafile | string | PEM-encoded certificate for the ordering service’s trusted TLS CA
--certfile | string | Certificate file for mutual TLS authentication with the ordering service
--clientauth | bool | Whether to enable mutual TLS authentication when communicating with the ordering service
--ordererTLSHostnameOverride | string | Overrides the hostname used to verify the orderer’s TLS certificate
--tlsHandshakeTimeShift | duration | How far to shift the clock back when checking certificate expiration during TLS handshakes with the ordering service

The client reads the target peer’s address and the client identity from environment variables. Set these variables in advance.

Run `make cli` in the exercise directory to enter the CLI container, then run the following commands. The example script’s `setEnvs 1 0` function call uses the Org1 administrator identity to connect to the organization’s first peer and loads the chain of trust from the mounted test certificates.

```bash
cd /tmp
source scripts/func.sh
setEnvs 1 0
peer channel list
```

Subsequent examples that call `peer` directly use this CLI environment. For a network you configure yourself, use your own node addresses, MSP, and TLS root certificates.

### Creating a Channel

To create an application channel, first use `configtxgen -outputBlock` to generate its genesis block. Then use `osnadmin channel join` to join each orderer to the channel. The `peer channel create` and `configtxgen -outputCreateChannelTx` commands depend on a system channel. They are marked as deprecated in Fabric 3.x and are relevant only to legacy networks.

For the steps to create and join the channel in this exercise, see [Running a Fabric Network in Containers](../09_fabric_deploy/start_docker.md). To generate your own genesis block and administrator certificates, see the [Manual Deployment Reference](../09_fabric_deploy/start_local.md).

#### Creating a Channel on a Legacy Network with a System Channel

On networks with a system channel, an authorized organization administrator can run `peer channel create` with the ordering service address.

The subcommand supports the following options:

* -c, --channelID string: Name of the channel to create.
* -f, --file string: Transaction file to use when creating the channel.
* --outputBlock string: Local path for the genesis block. Defaults to `./<channelID>.block`.
* -t, --timeout duration: Channel creation timeout. Defaults to 10 seconds (`10s`).

The client normally reads a channel creation transaction from a file. If no file is supplied, it builds the transaction from the `SampleSingleMSPChannel` profile in the local `configtx.yaml`.

![Creating a channel on a legacy network. The orderer checks the update and creates the channel through system channel consensus, and the client then retrieves the genesis block](_images/channel_create_flow.svg)

*The client submits a configuration update to the orderer. Once the channel exists, the client retrieves its genesis block through the Deliver service. This flow applies only to legacy networks with a system channel and is not supported in Fabric 3.x.*

* The client calls `sendCreateChainTransaction()`, which reads the specified configuration transaction file or builds a transaction from the default profile. The transaction is wrapped in an Envelope with the channel header type CONFIG_UPDATE.
* The client sends the configuration transaction to the ordering service.
* When the orderer receives the CONFIG_UPDATE message, it verifies that the specified channel does not already exist. It then begins creating the channel and builds its genesis block.
    * The orderer first verifies that all organizations in the channel’s Application configuration belong to the configured Consortium.
    * It then retrieves the Orderer settings from the system channel and creates the application channel configuration. The corresponding mod_policy comes from the consortium settings in the system channel configuration.
    * Next, the orderer updates the configuration it retrieved using the contents of the CONFIG_UPDATE message. Every configuration item that changes must have its version number updated.
    * The orderer wraps the new channel configuration in an `ORDERER_TRANSACTION` envelope and submits it to the consensus implementation for the system channel.
    * The orderer receives the corresponding message from the consensus implementation and initializes the local ledger, completing the creation of the application channel.
* The client retrieves the channel’s genesis block through the orderer’s `Deliver` gRPC service, as in `peer channel fetch`. The retrieval request carries `SeekInfo` and uses the `DELIVER_SEEK_INFO` header type.
* By default, the client saves the block as `<channelID>.block` for nodes joining the channel.

The configuration transaction wraps the signed `ConfigUpdateEnvelope` in an `Envelope`. The structure is the same as for a channel update and is shown under “Updating the Channel Configuration” below.

### Joining a Channel

Use `peer channel join` to join a peer to an application channel. This requires the channel’s genesis block and an administrator identity from the peer’s organization. The peer’s configuration system chaincode (CSCC) handles the request.

The exercise script uses the same application channel genesis block to join all four peers to `businesschannel`. The following command shows how to pass the block when joining a single peer. There is no need to rerun it on a peer that has already joined the channel.

The subcommand supports the following option:

* -b, --blockpath string: Path to the genesis block file.

```bash
peer channel join -b "/tmp/channel-artifacts/${APP_CHANNEL_BLOCK}"
```

![Joining a channel. The client sends the genesis block in a signed proposal, and CSCC on the peer initializes the ledger without involving the orderer](_images/channel_join_flow.svg)

*The administrator signs a proposal containing the genesis block. The target peer processes the request through CSCC and initializes its local ledger.*

* Create a `ChaincodeSpec` for CSCC. Set the first argument to `JoinChain` and the second to the channel’s genesis block.
* Wrap the `ChaincodeSpec` in a `ChaincodeInvocationSpec`.
* Create and sign a `Proposal` with channel header type `CONFIG`.
* The client sends the signed Proposal over gRPC to the target peer’s `ProcessProposal()` method. CSCC reads the TLS CA root certificates of existing channel members from the configuration block, adds them to the local trust store, and initializes the local chain.
* Once initialization is complete, the peer can receive gossip messages and other traffic from the channel.

The diagram below shows how `SignedProposal` encloses a `Proposal` and its invocation parameters. In each frame, bold text names the structure and gray text names the field that holds it. The `list` and `getinfo` commands described below use the same structure and differ only in the blue fields.

![Nested SignedProposal structure for join. The header type, system chaincode name and arguments vary by command](_images/channel_join_signed_proposal.svg)

The following table lists the values for the three commands. The channel ID is empty in all of them.

Command | Header type | System chaincode | Arguments
-- | -- | -- | --
join | CONFIG | cscc | JoinChain, genesis block
list | ENDORSER_TRANSACTION | cscc | GetChannels
getinfo | ENDORSER_TRANSACTION | qscc | GetChainInfo, channel name

After joining, run `peer channel list` to verify which channels the target peer has joined.

### Listing Channels a Peer Has Joined

The `list` subcommand asks the target peer’s configuration system chaincode which channels the peer has joined.

```bash
$ peer channel list
Channels peers has joined:
businesschannel
```

![The list and getinfo flow. The client sends a signed proposal and a system chaincode on the peer returns the result without involving the orderer](_images/channel_list_flow.svg)

*The client calls `GetChannels` on CSCC and reads the channel list from the peer’s response. Only `JoinChain` requires a genesis block. The `getinfo` command described below exchanges the same messages.*

* Create a `ChaincodeSpec` for CSCC with `GetChannels` as its sole argument.
* Wrap the `ChaincodeSpec` in a `ChaincodeInvocationSpec`.
* Create and sign a `Proposal` with channel header type `ENDORSER_TRANSACTION`.
* The client sends the signed Proposal over gRPC to the target peer’s `ProcessProposal()` method. CSCC returns the local channel information.
* Extract and display the channel list from the peer’s response.

The header type and arguments distinguish this request from a join request. See the table under “Joining a Channel”.

### Fetching a Block

The fetch subcommand retrieves a specified block on a given channel and writes it to a local file. The default file name is `<channelID>_<first argument>.block`, such as `businesschannel_newest.block`.

The command syntax is `peer channel fetch <newest|oldest|config|(number)> [outputfile] [flags]`.

The subcommand supports the following options:

* -c, --channelID string: Name of the channel to fetch the block from.
* --bestEffort: Ignore errors and return blocks on a best-effort basis. Off by default.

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

![Fetching a block. The client requests the target block from the Deliver service of an orderer or peer, and for config it fetches the newest block first](_images/channel_fetch_flow.svg)

*The client sends a signed `SeekInfo` request to the Deliver service of the orderer, or of the peer when `-o` is omitted, and saves the returned block. To retrieve the latest configuration block, it first reads the last configuration index from the newest block.*

* Set `Start` and `Stop` in `SeekInfo` to the same block number to request a single block.
* Sign the `Envelope` containing `SeekInfo` and send it to the ordering service over gRPC with `deliverClient`.
* Once the client receives the block for the specified channel from the orderer, it writes the block to a local file.

Block retrieval uses the `DELIVER_SEEK_INFO` header type. Configuration updates use `CONFIG_UPDATE`.

![Block retrieval Envelope. The header type is DELIVER_SEEK_INFO, and SeekInfo selects the block with Start and Stop](_images/channel_fetch_envelope.svg)

### Updating the Channel Configuration

`peer channel update` submits a configuration update transaction to the ordering service and adds the current identity’s signature. The `mod_policy` of each changed item determines which signatures are required. Changing an organization’s own anchor peers requires only a signature from that organization’s administrator. Adding a member organization requires, by default, administrator signatures from a majority of the existing organizations.

The subcommand supports the following options:

* -c, --channelID string: Name of the channel to update.
* -f, --file string: Transaction file to use for the channel update.

In this exercise, `make update_anchors` has already set the anchor peers for both organizations, so there is no need to repeat that step. Older material often uses `configtxgen -outputAnchorPeersUpdate`, which was deprecated in Fabric 2.5 and removed in Fabric 3.x. The current approach is to retrieve the configuration, modify it, compute the difference, and wrap the difference in a configuration update transaction. The following example adds `peer1` as an anchor peer for Org1.

The CLI container uses the official `fabric-peer` image, which includes neither `configtxlator` nor `jq`, so the update is computed on the host. First, fetch the current configuration to `/tmp/channel-artifacts` in the CLI container, which is `raft/channel-artifacts` on the host.

```bash
peer channel fetch config /tmp/channel-artifacts/config_block.pb \
  -c "$APP_CHANNEL" -o "$ORDERER0_URL" --tls --cafile "$ORDERER0_TLS_ROOTCERT"
```

Then, from the exercise directory on the host, use `jq` and the `configtxlator` binary from the [Fabric release](../09_fabric_deploy/install_local.md) to modify the configuration and compute the update.

```bash
cd raft/channel-artifacts
APP_CHANNEL=businesschannel

# Decode and modify the configuration
configtxlator proto_decode --input config_block.pb --type common.Block --output config_block.json
jq '.data.data[0].payload.data.config' config_block.json > config.json
jq '.channel_group.groups.Application.groups.Org1MSP.values.AnchorPeers.value.anchor_peers
    += [{"host": "peer1.org1.example.com", "port": 7051}]' config.json > modified_config.json

# Compute the difference and wrap it in a configuration update transaction
configtxlator proto_encode --input config.json --type common.Config --output config.pb
configtxlator proto_encode --input modified_config.json --type common.Config --output modified_config.pb
configtxlator compute_update --channel_id "$APP_CHANNEL" \
  --original config.pb --updated modified_config.pb --output config_update.pb
configtxlator proto_decode --input config_update.pb --type common.ConfigUpdate --output config_update.json
jq --arg ch "$APP_CHANNEL" '{payload: {header: {channel_header: {channel_id: $ch, type: 2}},
    data: {config_update: .}}}' config_update.json |
  configtxlator proto_encode --type common.Envelope --output config_update_in_envelope.pb
```

Finally, return to the CLI container to sign and submit the update.

```bash
peer channel update -f /tmp/channel-artifacts/config_update_in_envelope.pb \
  -c "$APP_CHANNEL" -o "$ORDERER0_URL" --tls --cafile "$ORDERER0_TLS_ROOTCERT"
```

![Updating the channel configuration. The client submits directly to the orderer, which validates and orders the update, and peers then retrieve the configuration block](_images/channel_update_flow.svg)

*For a channel update, the client submits a signed `CONFIG_UPDATE` envelope directly to the ordering service. This operation requires no chaincode endorsement.*

* The client reads the specified configuration transaction file. It verifies that the channel header type is CONFIG_UPDATE and that the channel ID is present and matches the command-line argument.
* The client signs the configuration update and builds the final signed envelope, again with the channel header type CONFIG_UPDATE.
* The client sends the configuration transaction over gRPC to the ordering service’s Broadcast interface.
* When the orderer receives the CONFIG_UPDATE message, it identifies it as a configuration message and processes it as follows:
    * `ProcessConfigUpdateMsg()` validates the update against the current configuration and returns a `CONFIG` envelope with the proposed configuration and the associated sequence number.
    * The orderer submits the envelope for consensus, using Raft or BFT in Fabric 3.x, and acknowledges the request.
    * Once ordering is complete, the orderer stores the new configuration transaction in the ledger for peers to retrieve.
* The acknowledgment confirms submission. The ordering service completes processing asynchronously.

The signed transaction contains a `ConfigUpdateEnvelope` with the update and the organizations’ signatures. The submitter then signs the whole payload.

![Envelope of a channel configuration transaction. The ConfigUpdateEnvelope holds the update and the signatures of organization administrators](_images/channel_update_tx.svg)

### Getting Basic Channel Information

The getinfo subcommand retrieves basic information about a channel from a specified peer, including the ledger height, current block hash, and previous block hash.

The subcommand supports the following option:

* -c, --channelID string: Name of the channel to query.

Query the default peer for information about `businesschannel`.

```bash
$ peer channel getinfo -c businesschannel
Blockchain info: {"height":7,"currentBlockHash":"bHlVT/swOzeJ8JaTXyhStu40QL4JBxZBD695FISJf2o=","previousBlockHash":"ViDfGewz/GRg3wDz68dtg4s9NNojtq3ciBB4VcpGBuk="}
```

The message flow is the same as for `list` and appears in the figure under “Listing Channels a Peer Has Joined”. For `getinfo`, the client calls `GetChainInfo` on the query system chaincode (QSCC). The response includes the ledger height and the hashes of the current and previous blocks.

* Construct a `ChaincodeSpec` for QSCC with two arguments, `GetChainInfo` and the channel name.
* Wrap the `ChaincodeSpec` in a `ChaincodeInvocationSpec`.
* Create and sign a `Proposal` with channel header type `ENDORSER_TRANSACTION`.
* The client sends the signed Proposal over gRPC to the target peer’s `ProcessProposal()` method. QSCC returns basic information about the corresponding ledger.

The proposal embeds the query name and channel ID in its invocation arguments. See the table under “Joining a Channel”.

### Signing a Channel Configuration Update

The signconfigtx subcommand adds the current identity’s signature to a local channel configuration update transaction and writes the result back to the same file. It does not contact a peer or orderer. When several organizations must sign, each administrator runs this command in turn, and one organization then submits the file with `peer channel update`.

The subcommand supports the following option:

* -f, --file string: Channel configuration update transaction file to sign.

For example, the following command signs the configuration update generated earlier.

```bash
$ peer channel signconfigtx -f /tmp/channel-artifacts/config_update_in_envelope.pb
```
