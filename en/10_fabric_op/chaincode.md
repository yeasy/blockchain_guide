## Managing Chaincode

> **Historical note**: This section documents the legacy chaincode lifecycle used in Fabric 1.x and on channels where the `V2_0` application capability is disabled. It covers `peer chaincode install/instantiate/upgrade/list/package/signpackage` and the internal workings of the Lifecycle System Chaincode (LSCC). Production networks running Fabric 2.5 LTS or Fabric 3.x should use the `peer lifecycle chaincode` command family. See [Managing Chaincode (Lifecycle)](chaincode_v2.md). On channels with the `V2_0` application capability enabled, you can no longer use the legacy lifecycle to install, instantiate, or upgrade chaincode. During migration, you can still invoke chaincode deployed under the legacy lifecycle. Fabric-X is a separate implementation. The classic Fabric chaincode deployment commands in this section do not apply directly to Fabric-X, and you cannot upgrade in place from 2.5/3.x to Fabric-X. For version selection and migration constraints, see the [Upgrade Matrix](upgrade.md).

For hands-on practice with the Fabric 3.1.4 network in this book, start with the [Chaincode Lifecycle Exercise](chaincode_v2.md). The legacy paths, commands, and output below illustrate how the earlier implementation worked.

Chaincode implements an application’s smart contracts.

Chaincode runs in an isolated environment or as an external service and communicates with a peer over gRPC. During transaction simulation, the peer records the keys read and the proposed changes in a read-write set.

Once the Fabric network is running, you can invoke chaincode from the command line or through an SDK.

*Note: User chaincode differs from system chaincode. System chaincode runs within the Fabric peer process and implements platform functions such as system configuration, endorsement, and validation. Later chapters cover system chaincode.*

### Client Commands for Chaincode Operations

The legacy CLI supports `install`, `instantiate`, `invoke`, `query`, `upgrade`, `list`, `package`, and `signpackage`. All but the last two send a signed proposal to a peer and receive a `ProposalResponse`.

The `instantiate`, `upgrade`, and `invoke` subcommands also assemble a transaction from proposal responses and submit it to the ordering service. The `package` and `signpackage` subcommands run locally.

In Fabric 2.5 LTS and Fabric 3.x, use `peer lifecycle chaincode` to install chaincode, approve a definition on behalf of an organization, commit and query definitions, and upgrade chaincode. Continue to use `peer chaincode invoke/query` to invoke and query chaincode whose definition has been committed.

The following table summarizes each command.

Legacy command | Destination | Function
-- | -- | --
install | Peer | Packages chaincode information and installs it on a peer (legacy lifecycle)
query  | Peer | Queries chaincode
list | Peer | Lists legacy lifecycle chaincode information, including chaincode installed on a peer or instantiated on a channel
instantiate | Peer and ordering service | Instantiates chaincode on a channel (legacy lifecycle)
invoke | Peer and ordering service | Invokes chaincode
upgrade | Peer and ordering service | Upgrades chaincode (legacy lifecycle)
package | Local operation | Packages local chaincode as a deployment spec package (legacy lifecycle)
signpackage | Local operation | Adds a signature to a specified chaincode package (legacy lifecycle)

Run `peer chaincode <subcommand> --help` for instructions on using a specific command.

![Legacy chaincode lifecycle](_images/chaincode_lifecycle.png)

*Chaincode can be installed directly or packaged and signed first. Instantiation starts the chaincode. An idle container may stop and restart on the next request. A legacy upgrade requires installing the new version first.*

The legacy lifecycle installs chaincode on a peer and instantiates it on a channel. Applications then use `invoke` or `query`. In Fabric 2.5 LTS and 3.x, organizations package and install chaincode, approve its definition, and commit the definition to the channel. Each upgrade increments `--sequence`.

The examples use the Go chaincode `example02` from the historical Fabric source tree at `examples/chaincode/go/chaincode_example02`.

### Command Options

The following table lists the global options available for chaincode operations.

Global option | Type | Description
--- | --- | ---
--connTimeout | duration | Client connection timeout. Defaults to `3s`. Values of type duration must include a unit, as in `3s`.
--keyfile | string | Private key file for mutual TLS authentication with the ordering service
-o, --orderer | string | Orderer address
--transient | string | Transient data in JSON format, for use by peers only during endorsement
--tls | bool | Whether to enable TLS when connecting to the orderer
--cafile | string | Trusted TLS CA certificate for the ordering service, encoded in PEM format
--certfile | string | Certificate file for mutual TLS authentication with the ordering service
--clientauth | bool | Whether to enable mutual TLS authentication when communicating with the ordering service
--ordererTLSHostnameOverride | string | Overrides the hostname checked during TLS verification of the orderer

Individual subcommands may also support the following options.

Subcommand option | Type | Description
--- | --- | ---
--connectionProfile | string | Specifies the connection profile file
-C, --channelID | string | Target channel (no default)
-c, --ctor  | string | Specifies chaincode command arguments in JSON format. Defaults to `{}`
-E, --escc  | string | Specifies the name of the endorsement system chaincode. Defaults to `escc`
-l, --lang  | string | Chaincode implementation language. Defaults to `golang`
-n, --name  | string | Chaincode name
--peerAddresses | string list | Peer addresses. You can specify multiple addresses
-o, --orderer | string | Ordering service address
--tlsRootCertFiles | string list | Trusted peer root certificates for TLS, listed in the same order as the peer addresses
-p, --path  | string | Local path to the chaincode. For Go, use the package path relative to $GOPATH/src. For other languages, use an absolute path
-P, --policy | string  | Endorsement policy associated with the chaincode, for example, `-P "OR ('Org1MSP.member','Org2MSP.member')"`
-v, --version | string | Version specified for commands such as install, instantiate, and upgrade
-V, --vscc  | string | Specifies the name of the validation system chaincode. Defaults to `vscc`

The following table summarizes which arguments each subcommand supports.

Command |-C Channel| -c Chaincode arguments| -E escc | -l Language | -n Name | -o Orderer | -p Path | -P Policy | -v Version | -V vscc |
-- | -- | -- | -- | -- | -- | -- | -- | -- | -- | -- |
install    |Unsupported| Supported |Unsupported | Supported |Required|Unsupported|Required|Unsupported| Required | Unsupported |
instantiate|Required| Required |Supported | Supported |Required|Supported|Unsupported|Supported|Required | Supported |
invoke     |Supported| Required |Unsupported | Supported |Required|Supported|Unsupported|Unsupported|Unsupported|Unsupported |
query      |Supported| Required |Unsupported | Supported |Required|Unsupported|Unsupported|Unsupported|Unsupported|Unsupported |
upgrade    |Required| Required |Supported | Supported |Required|Supported|Unsupported|Supported| Required| Supported |
list      |Supported| Unsupported |Unsupported | Unsupported |Unsupported|Unsupported|Unsupported|Unsupported|Unsupported|Unsupported |
package    |Unsupported| Supported |Unsupported | Supported |Required|Unsupported|Required|Unsupported|Required | Unsupported|
signpackage |Unsupported| Supported |Unsupported | Supported |Required|Unsupported|Required|Unsupported|Required | Unsupported|

The three labels have the following meanings.

* Required: You must supply the argument through the command line, an environment variable, configuration, or another supported mechanism.
* Supported: You can use the argument. If you omit it, the command may use a default value or obtain one automatically.
* Unsupported: You should not use the argument.

### Installing Chaincode

The legacy install command bundles the chaincode source code, environment information, and related data into a Chaincode Install Package (CIP) and sends it to the specified peer. The current lifecycle uses `peer lifecycle chaincode install <package.tar.gz>`.

Installation interacts only with the peer. It does not change the ledger state or generate a transaction. Only peers with the chaincode installed can instantiate it and endorse transactions that use it. By default, the user running the command must be an administrator of the peer.

For example, the following commands deploy the test_cc.1.0 chaincode package to the specified peer.

```bash
$ CORE_PEER_ADDRESS=peer.your_domain.com:7051 # Set the default peer address
$ peer chaincode install \
	-n test_cc \
	-v 1.0 \
	-p github.com/hyperledger/fabric/examples/chaincode/go/chaincode_example02
```

The peer receives, checks, and parses the request. It then saves the CIP file in `${CORE_PEER_FILESYSTEMPATH}/chaincodes/`, usually under a name of the form cc_name.version, such as /var/hyperledger/production/chaincodes/testcc.1.0. The peer uses this file for subsequent operations, such as recreating and starting the chaincode container.

A CIP file contains the following main items.

* `ChaincodeDeploymentSpec`: The chaincode source code and associated environment information, such as the name and version.
* The chaincode instantiation policy. By default, an MSP administrator identity on any channel qualifies.
* Certificates and signatures of the entities that own the chaincode.
* The local MSP administrator's signature, added during installation.

The central structure is ChaincodeDeploymentSpec (CDS). Its main components are the ChaincodeSpec (CS) data structure, which contains chaincode deployment information, and CodePackage, which contains the chaincode source code and related data. Other chaincode commands, including instantiate and upgrade, also make extensive use of CDS and CS.

![Installing chaincode on a peer](_images/chaincode_install_flow.png)

*The client reads an existing package or builds one from source, signs an installation proposal, and sends it to the peer. Installation is local to the peer.*

* First, construct a signed proposal (SignedProposal).
    * Call `InitCmdFactory(isEndorserRequired, isOrdererRequired bool) (*ChaincodeCmdFactory, error)` to initialize helper structures such as EndorserClient (for communicating with peers), BroadcastClient (for communicating with orderers), and Signer (for signing). All chaincode subcommands perform this step, initializing the structures they need.
    * Parse the command-line arguments to determine whether to read the ChaincodeDeploymentSpec (CDS) directly from a supplied package file or construct it from local chaincode source files using the supplied arguments.
    * When building the structure locally, first construct a ChaincodeSpec (CS) from the path, name, and other information supplied on the command line.
    * Combine the ChaincodeSpec with the chaincode package data to create a ChaincodeDeploymentSpec with an empty chainID. Call the local `install(msg proto.Message, cf *ChaincodeCmdFactory) error` method.
    * The install method uses the supplied ChaincodeDeploymentSpec to construct a ChaincodeSpec for invoking the Lifecycle System Chaincode (LSCC). It sets Type to ChaincodeSpec_GOLANG, ChaincodeId.Name to “lscc”, and Input to “install” + ChaincodeDeploymentSpec. It then wraps the ChaincodeSpec in a ChaincodeInvocationSpec (CIS) for LSCC.
    * Add a header to the LSCC ChaincodeInvocationSpec to create a Proposal. In the channel header, set the type to ENDORSER_TRANSACTION and TxID to the hash of a nonce concatenated with the signer's identity.
    * Sign the Proposal to produce a SignedProposal message.
* Use EndorserClient to send the signed proposal over gRPC to the peer's `ProcessProposal(ctx context.Context, in *SignedProposal, opts ...grpc.CallOption) (*ProposalResponse, error)` interface.
* The peer simulates the transaction that invokes the lifecycle chaincode and checks the format, signature, permissions, and other details. If the checks pass, the peer saves the package to its local file system.

The installation request carries a `SignedProposal`. Most chaincode commands use the same outer structure.

![Data structures used in chaincode installation](_images/chaincode_install_structure.png)

### Instantiating Chaincode

The legacy `instantiate` command invokes the Lifecycle System Chaincode (LSCC) to activate installed chaincode on a channel. The peer starts the chaincode container and runs its initialization logic. The client submits the endorsed transaction to the ordering service. Under the current lifecycle in Fabric 2.5 LTS and 3.x, channel members approve and commit a chaincode definition.

The identity of the user running instantiate must satisfy the instantiation policy, which by default requires an MSP administrator role on the channel. The user must also have write (Write) permission on the specified channel. The `-P` argument to instantiate specifies the endorsement policy for chaincode invocations. The policy is checked during the commit phase.

The older `peer chaincode instantiate` command is included here for reference. On current networks, follow [The Chaincode Lifecycle](chaincode_v2.md) and use `peer lifecycle chaincode approveformyorg` and `commit`.

The legacy command reads the private data collection configuration from `collection.json`. Fabric 1.2 introduced collections so a subset of channel members can share private data. In the current lifecycle, organizations approve and commit the collection configuration with the chaincode definition. Without an explicit collection configuration, ordinary writes to the public state are visible to all channel members.

The example below defines two collections in `collection.json`.

```jsonc
[
 {
	 "name": "public", // Collection name
	 "policy": "OR('Org1MSP.member', 'Org2MSP.member')", // Collection members
	 "requiredPeerCount": 1, // Minimum number of peers that must receive the private data
	 "maxPeerCount": 3, // Maximum number of peers to receive the private data
	 "blockToLive":99999, // Lifetime of the private data
	 "memberOnlyRead": true // Whether only collection members can access the private data
},
 {
	 "name": "private",
	 "policy": "OR('Org1MSP.member')",
	 "requiredPeerCount": 1,
	 "maxPeerCount": 3,
	 "blockToLive":3,
	 "memberOnlyRead": false
 }
]
```

The collection named `public` includes Org1 and Org2. The `private` collection includes only Org1. Each `OR` policy determines which organizations receive the private data. Other channel members receive hashes. A collection’s `memberOnlyRead` setting governs whether Fabric also restricts client reads to members. When it is `false`, the chaincode must enforce any required read restrictions.

![Instantiating chaincode on a channel](_images/chaincode_instantiate_flow.png)

*The client sends an instantiation proposal to a peer, uses the endorsement to assemble a signed transaction, and submits it to the ordering service.*

* First, create a SignedProposal message, much as you would for installation. Both instantiate and upgrade support arguments such as policy, escc, and vscc. In the LSCC ChaincodeSpec, Input includes the operation type (“deploy”), channel ID, ChaincodeDeploymentSpec, endorsement policy, escc, and vscc.
* Use EndorserClient to send the signed Proposal over gRPC to the specified peer (the endorser). Call `ProcessProposal(ctx context.Context, in *SignedProposal, opts ...grpc.CallOption) (*ProposalResponse, error)` for endorsement. The peer simulates the transaction that invokes LSCC and starts the chaincode container. If instantiation succeeds, it returns a ProposalResponse message containing the endorsement signature.
* Use the ProposalResponse message from the peer to create a SignedTX (a signed transaction in an Envelope structure).
* Send the transaction to an orderer over gRPC with `BroadcastClient`. The ordering service sequences transactions for this channel and creates blocks. Peers retrieve, validate, and commit the blocks.

The proposal contains the arguments for the LSCC deployment request.

![SignedProposal structure for chaincode instantiation](_images/chaincode_instantiate_signedproposal.png)

The transaction envelope includes the endorsed action and its proposal response.

![Transaction Envelope structure](_images/chaincode_instantiate_Envelope.png)

The ProposalResponse message returned by the peer is defined as follows.

```go
type ProposalResponse struct {
	// Message protocol version
	Version int32 `protobuf:"varint,1,opt,name=version" json:"version,omitempty"`
	// Timestamp when the message was created
	Timestamp *google_protobuf1.Timestamp `protobuf:"bytes,2,opt,name=timestamp" json:"timestamp,omitempty"`
	// Response, including status, message, metadata payload, and other information
	Response *Response `protobuf:"bytes,4,opt,name=response" json:"response,omitempty"`
	// Data payload, including the proposal hash and extended action
	Payload []byte `protobuf:"bytes,5,opt,name=payload,proto3" json:"payload,omitempty"`
	// Endorsement details, including the endorser's certificate and signature over the payload concatenated with that certificate
	Endorsement *Endorsement `protobuf:"bytes,6,opt,name=endorsement" json:"endorsement,omitempty"`
}
```

*Note: The instantiate command-line interface does not yet support specifying an instantiation policy. The peer uses the default instantiation policy, which requires an organization administrator identity.*

### Invoking Chaincode

Use the invoke command to call a method in running chaincode. The command passes the function name and arguments specified by `-c` to the chaincode's Invoke() method. Invoking chaincode requires interaction with both a peer and an orderer.

For example, invoke the deployed chaincode to transfer 10 yuan from `a` to `b`.

Run the following command in the peer0 container and verify that the final response indicates success, `response:<status:200 message:"OK" >`.

```bash
$ peer chaincode invoke \
	-o orderer0:7050 \
	-n test_cc \
	-C ${APP_CHANNEL} \
	-c '{"Args":["invoke","a","b","10"]}' \
	--tls \
	--cafile ${ORDERER_TLS_CA}
```

This command passes `'{"Args":["invoke","a","b","10"]}'` to the `Invoke()` method of `test_cc`. Specify the orderer’s address because the command submits a transaction.

The channel determines the active chaincode version. The `invoke` command has no version argument.

![Invoking chaincode and submitting a transaction](_images/chaincode_invoke_flow.png)

*The client sends a proposal to the endorsing peer, checks the response, and submits the signed transaction to the orderer.*

* First, create a SignedProposal message. Construct a ChaincodeSpec from the supplied arguments, setting Input to the invocation arguments. Then use the ChaincodeSpec, chainID, signer's identity, and other information to create a ChaincodeInvocationSpec. Wrap this in a Proposal with the channel header type set to ENDORSER_TRANSACTION, and sign it.
* Use EndorserClient to send the signed Proposal over gRPC to the specified peer (the endorser). Call `ProcessProposal(ctx context.Context, in *SignedProposal, opts ...grpc.CallOption) (*ProposalResponse, error)` for endorsement. The peer simulates the chaincode invocation transaction. On success, it returns a ProposalResponse message with the endorsement signature.
* Use the ProposalResponse message from the peer to create a SignedTX (a signed transaction in an Envelope structure).
* Submit the transaction over gRPC with `BroadcastClient`. The ordering service sequences it within the channel. Peers retrieve the resulting block, validate its transactions, and commit it.

The signed proposal sent to the peer contains the chaincode name and invocation arguments.

![Transaction proposal sent to the peer during chaincode invocation](_images/chaincode_invoke_signedproposal.png)

The envelope sent to the orderer carries the endorsed transaction.

![Transaction structure sent to the ordering service during chaincode invocation](_images/chaincode_invoke_Envelope.png)

By default, `invoke` returns after the ordering service accepts the transaction. The peer may still mark the transaction invalid. Invalid transactions remain in the block but do not update the world state. Check the commit status or query the resulting state. Older clients used EventHub for notifications.

### Querying Chaincode

Use `query` to read ledger state from a peer.

The client sends a signed proposal to the peer’s `ProcessProposal()` gRPC method. The chaincode’s `Invoke()` method receives the arguments supplied with `-c`.

The chaincode must implement the query logic. The client returns the response directly without submitting a transaction to an orderer.

For example, the following command asks the peer for the value of state key `a` and returns the result.

```bash
$ peer chaincode query \
	-n test_cc \
	-C ${APP_CHANNEL} \
	-c '{"Args":["query","a"]}'
```

To check the initial balance, run the following command in the `peer0` container after instantiation and before submitting the transfer. The expected output is `Query Result: 100`.

```bash
$ peer chaincode query \
	-n test_cc \
	-C ${APP_CHANNEL} \
	-c '{"Args":["query","a"]}'
Query Result: 100
[main] main -> INFO 001 Exiting.....
```

Similarly, query the balance of `b` and verify that the result shows the initial value, `Query Result: 200`.

```bash
$ peer chaincode query \
	-n test_cc \
	-C ${APP_CHANNEL} \
	-c '{"Args":["query","b"]}'
Query Result: 200
[main] main -> INFO 001 Exiting.....
```

After the transfer of 10 yuan from `a` to `b`, query both balances again.

The new balance of `a` is 90.

```bash
$ peer chaincode query \
	-n test_cc \
	-C ${APP_CHANNEL} \
	-c '{"Args":["query","a"]}'
Query Result: 90
[main] main -> INFO 001 Exiting.....
```

The new balance of `b` is 210.

```bash
$ peer chaincode query \
	-n test_cc \
	-C ${APP_CHANNEL} \
	-c '{"Args":["query","b"]}'
Query Result: 210
[main] main -> INFO 001 Exiting.....
```

The query implementation has two main steps.

* Construct a signed proposal from the supplied arguments and send it to the specified peer through endorserClient.
* On success, receive the ProposalResponse and print the contents of proposalResp.Response.Payload.

The key difference between invoke and query is that query returns the result from the peer without creating a SignedTx to send to the orderer.

### Upgrading Chaincode

To fix vulnerabilities or add functionality, you can upgrade chaincode by deploying a new version. The legacy lifecycle uses `peer chaincode upgrade`. In Fabric 2.5 LTS and 3.x, repackage and reinstall the chaincode, have each organization approve the new chaincode definition, increment `--sequence`, and run `commit`.

Legacy lifecycle documentation describes installing the new chaincode version on a peer, then using `peer chaincode upgrade` to instantiate it on the channel. The current workflow for Fabric 2.5 LTS and 3.x no longer uses that legacy `upgrade` command, so no ready-to-run example is included here. Repackage and install the chaincode, have each organization approve the new chaincode definition, and increment `--sequence` when running `commit`. If initialization logic needs to run, explicitly use `--init-required` and `--isInit` in the current lifecycle. Design the initialization function carefully to avoid accidentally overwriting existing state during an upgrade.

![Upgrading chaincode under the legacy lifecycle](_images/chaincode_upgrade_flow.png)

*An upgrade follows the same proposal, endorsement, and submission sequence as instantiation. The proposal invokes the LSCC upgrade operation.*

* First, create a SignedProposal message that encapsulates a transaction invoking LSCC. Both instantiate and upgrade support arguments such as policy, escc, and vscc. In the LSCC ChaincodeSpec, Input includes the operation type (“upgrade”), channel ID, ChaincodeDeploymentSpec, endorsement policy, escc, and vscc.
* Use EndorserClient to send the signed Proposal over gRPC to the specified peer (the endorser). Call `ProcessProposal(ctx context.Context, in *SignedProposal, opts ...grpc.CallOption) (*ProposalResponse, error)` for endorsement. The peer simulates the transaction that invokes LSCC and starts the chaincode container. If instantiation succeeds, it returns a ProposalResponse message containing the endorsement signature.
* Use the ProposalResponse message from the peer to create a SignedTX (a signed transaction in an Envelope structure).
* Send the transaction to the ordering service over gRPC with `BroadcastClient`. The service orders the transaction within the channel, and peers validate and commit the resulting block.

### Listing Installed and Instantiated Chaincode (Legacy Lifecycle)

The legacy list subcommand lets you query chaincode installed on a peer (--installed) or instantiated on a channel (--instantiated). It sends the request to a peer, where the query calls an interface provided by LSCC. Under the current lifecycle, use `peer lifecycle chaincode queryinstalled`, `querycommitted`, or `checkcommitreadiness`.

For example, the following command lists the chaincode installed on the default peer. The output shows that version 1.0 of exp02 is installed.

```bash
$ peer chaincode list \
		--installed

Get installed chaincodes on peer:
Name: exp02, Version: 1.0, Path: examples/chaincode/go/chaincode_example02, Id: 08ca675c39a8bae2631847a521fc92e12969fe122bd4a9df0a707cf1059e8730
```

The following command lists the chaincode instantiated on channel ${APP_CHANNEL}. The output shows that version 1.0 of exp02 has been instantiated.

```bash
$ peer chaincode list \
		--instantiated \
		-C ${APP_CHANNEL}

Get instantiated chaincodes on channel businesschannel:
Name: exp02, Version: 1.0, Path: examples/chaincode/go/chaincode_example02, Escc: escc, Vscc: vscc
```

![Listing installed or instantiated chaincode](_images/chaincode_list_flow.png)

*The client queries LSCC on the target peer. The installed list is local to that peer, while the instantiated list belongs to a particular channel.*

* First, create a chaincode invocation spec for LSCC from the supplied arguments. In the LSCC ChaincodeSpec, set Input to getinstalledchaincodes or getchaincodes, depending on the query type.
* Wrap the LSCC chaincode invocation spec in a Proposal with the header type set to ENDORSER_TRANSACTION. Leave the channel ID empty for installation queries or set it to the specified channel for instantiation queries.
* Use EndorserClient to send the signed Proposal over gRPC to the specified peer (the endorser). Call `ProcessProposal(ctx context.Context, in *SignedProposal, opts ...grpc.CallOption) (*ProposalResponse, error)` for endorsement. The peer runs the corresponding LSCC logic and returns a ProposalResponse message on success.
* The client parses the ProposalResponse message from the peer and prints the query results on success.

### Packaging and Signing Chaincode

The legacy lifecycle bundles chaincode data into a package that users can sign. Under the current lifecycle, use `peer lifecycle chaincode package` to generate a `.tar.gz` chaincode package. The legacy `signpackage` workflow applies only to older networks.

The package command supports three specific arguments.

* -s, --cc-package: Creates a package in the full format instead of packaging only the ChaincodeDeploymentSpec structure.
* -S, --sign: Signs the package file using the local MSP specified by localMspid in core.yaml.
* -i --instantiate-policy string: Specifies the instantiation policy. This argument is optional.

For example, the following command creates a local package file named ccpack.out.

```bash
$ peer chaincode package \
	-n test_cc -p github.com/hyperledger/fabric/examples/chaincode/go/chaincode_example02 \
	-v 1.0 \
	-s \
	-S \
	-i "AND('Org1.admin')" \
	ccpack.out
```

You can also pass the package file directly to install, as shown below.

```bash
$ peer chaincode install ccpack.out
```

The signpackage command signs a package file by adding the current MSP's signature to the list of signatures.

```bash
$ peer chaincode signpackage ccpack.out signedccpack.out
```

The package file contains three main components.

* The ChaincodeDeploymentSpec structure.
* The instantiation policy.
* A list of owners' signatures.

The overall implementation proceeds as follows.

* First, call `InitCmdFactory(isEndorserRequired, isOrdererRequired bool) (*ChaincodeCmdFactory, error)` to initialize Signer and other structures. Packaging runs entirely locally and requires no connection to an endorser or orderer.
* Call getChaincodeSpec() to parse the command-line arguments and construct a ChaincodeSpec from the supplied data.
* Combine the ChaincodeSpec with the chaincode data to construct a ChaincodeDeploymentSpec and pass it to getChaincodeInstallPackage.
* The getChaincodeInstallPackage method adds the instantiation policy, signature information, and related data to the supplied ChaincodeDeploymentSpec to produce a SignedChaincodeDeploymentSpec. It then uses this as Data to construct an Envelope with the ChannelHeader type set to CHAINCODE_PACKAGE.
* Serialize the Envelope and write it to the specified local file.

The envelope wraps the signed deployment specification, including the instantiation policy and owner endorsements.

![Envelope structure used in packaging](_images/chaincode_package_Envelope.png)
