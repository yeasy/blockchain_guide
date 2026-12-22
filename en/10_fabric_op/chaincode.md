## Managing Chaincode (Legacy Lifecycle)

> **Historical note**: This section documents the legacy chaincode lifecycle used in Fabric 1.x and on Fabric 2.x channels where the `V2_0` application capability is disabled. It covers `peer chaincode install/instantiate/upgrade/list/package/signpackage` and the internal workings of the Lifecycle System Chaincode (LSCC). Once a channel enables the `V2_0` application capability, the legacy lifecycle can no longer instantiate or upgrade chaincode, although chaincode already deployed can still be invoked in Fabric 2.x. Fabric 3.0 removed the legacy lifecycle, so all chaincode must be redeployed under the new lifecycle before an upgrade to 3.x. Current networks should use the `peer lifecycle chaincode` command family. See [The Chaincode Lifecycle](chaincode_v2.md). Chaguar (formerly Fabric-X) is a separate project, and neither command family applies to it directly. For migration constraints, see the [Upgrade Matrix](upgrade.md).

For hands-on practice with the Fabric 3.1.4 network in this book, start with the [Chaincode Lifecycle Exercise](chaincode_v2.md). The legacy paths, commands, and output below illustrate how the earlier implementation worked.

Chaincode implements an application’s smart contracts.

Chaincode runs in an isolated environment or as an external service and communicates with a peer over gRPC. During transaction simulation, the peer records the keys read and the proposed changes in a read-write set.

Once the Fabric network is running, you can invoke chaincode from the command line or through an SDK.

*Note: User chaincode differs from system chaincode. System chaincode runs within the Fabric peer process and implements platform functions such as system configuration, endorsement, and validation. Later chapters cover system chaincode.*

### Client Commands for Chaincode Operations

The legacy CLI supports `install`, `instantiate`, `invoke`, `query`, `upgrade`, `list`, `package`, and `signpackage`. All but the last two send a signed proposal to a peer and receive a `ProposalResponse`.

The `instantiate`, `upgrade`, and `invoke` subcommands also assemble a transaction from proposal responses and submit it to the ordering service. The `package` and `signpackage` subcommands run locally.

In Fabric 3.x, `peer chaincode` retains only `invoke` and `query`, which work with chaincode whose definition has been committed.

The following table summarizes each command.

Command | Destination | Function
-- | -- | --
install | Peer | Packages chaincode information and installs it on a peer (legacy lifecycle)
query | Peer | Queries chaincode
list | Peer | Lists legacy lifecycle chaincode information, including chaincode installed on a peer or instantiated on a channel
instantiate | Peer and ordering service | Instantiates chaincode on a channel (legacy lifecycle)
invoke | Peer and ordering service | Invokes chaincode
upgrade | Peer and ordering service | Upgrades chaincode (legacy lifecycle)
package | Local operation | Packages local chaincode as a deployment spec package (legacy lifecycle)
signpackage | Local operation | Adds a signature to a specified chaincode package (legacy lifecycle)

Run `peer chaincode <subcommand> --help` for instructions on using a specific command.

![Legacy chaincode lifecycle. Source code or a package is installed on a peer, then instantiated or upgraded on the channel, and a stopped container restarts on the next call](_images/chaincode_lifecycle.svg)

*Chaincode can be installed directly or packaged and signed first. Instantiation starts the chaincode. If the container stops, the peer restarts it on the next request. A legacy upgrade requires installing the new version first. Applies to Fabric 1.x and to 2.x channels where the `V2_0` application capability is disabled.*

The legacy lifecycle installs chaincode on a peer and instantiates it on a channel that the peer has joined. Applications then use `invoke` or `query`.

The examples use the Go chaincode `example02` from the Fabric 1.x source tree. In versions 1.0 and 1.1, it is located at `examples/chaincode/go/chaincode_example02`.

### Command Options

The following table lists the global options available for chaincode operations.

Global option | Type | Description
--- | --- | ---
--connTimeout | duration | Client connection timeout. Defaults to `3s`. The value must include a unit.
--keyfile | string | Private key file for mutual TLS authentication with the ordering service
-o, --orderer | string | Ordering service address. If omitted, `invoke`, `instantiate`, and `upgrade` obtain it from the channel configuration
--transient | string | Transient data in JSON format, for use by peers only during endorsement
--tls | bool | Whether to enable TLS when connecting to the orderer
--cafile | string | Trusted TLS CA certificate for the ordering service, encoded in PEM format
--certfile | string | Certificate file for mutual TLS authentication with the ordering service
--clientauth | bool | Whether to enable mutual TLS authentication when communicating with the ordering service
--ordererTLSHostnameOverride | string | Overrides the hostname checked during TLS verification of the orderer

The following table lists the main options supported by individual subcommands.

Subcommand option | Type | Description
--- | --- | ---
--collections-config | string | Private data collection configuration file in JSON format, for `instantiate` and `upgrade`
--connectionProfile | string | Specifies the connection profile file
-C, --channelID | string | Target channel (no default)
-c, --ctor  | string | Specifies chaincode command arguments in JSON format. Defaults to `{}`
-E, --escc  | string | Specifies the name of the endorsement system chaincode. Defaults to `escc`
-l, --lang  | string | Chaincode implementation language. Defaults to `golang`
-n, --name  | string | Chaincode name
--peerAddresses | string list | Peer addresses. Only `invoke` accepts more than one
--tlsRootCertFiles | string list | Trusted peer root certificates for TLS, listed in the same order as the peer addresses
-p, --path  | string | Local path to the chaincode. For Go, use the package path relative to $GOPATH/src. For other languages, use an absolute path
-P, --policy | string  | Endorsement policy associated with the chaincode, for example, `-P "OR ('Org1MSP.member','Org2MSP.member')"`
-v, --version | string | Version specified for install, instantiate, upgrade, and package
-V, --vscc  | string | Specifies the name of the validation system chaincode. Defaults to `vscc`
--waitForEvent | bool | Whether `invoke` waits until the transaction is committed to the ledger. Defaults to `false`

The following table summarizes which arguments each subcommand supports.

Command |-C Channel| -c Chaincode arguments| -E escc | -l Language | -n Name | -o Orderer | -p Path | -P Policy | -v Version | -V vscc |
-- | -- | -- | -- | -- | -- | -- | -- | -- | -- | -- |
install    |Unsupported| Supported |Unsupported | Supported |Required|Unsupported|Required|Unsupported| Required | Unsupported |
instantiate|Required| Required |Supported | Supported |Required|Supported|Unsupported|Supported|Required | Supported |
invoke     |Required| Required |Unsupported | Unsupported |Required|Supported|Unsupported|Unsupported|Unsupported|Unsupported |
query      |Required| Required |Unsupported | Unsupported |Required|Unsupported|Unsupported|Unsupported|Unsupported|Unsupported |
upgrade    |Required| Required |Supported | Supported |Required|Supported|Supported|Supported| Required| Supported |
list      |Supported| Unsupported |Unsupported | Unsupported |Unsupported|Unsupported|Unsupported|Unsupported|Unsupported|Unsupported |
package    |Unsupported| Supported |Unsupported | Supported |Required|Unsupported|Required|Unsupported|Required | Unsupported|
signpackage |Unsupported| Unsupported |Unsupported | Unsupported |Unsupported|Unsupported|Unsupported|Unsupported|Unsupported | Unsupported|

“Supported” means that the argument is optional. If you omit it, the command uses a default value or obtains one automatically. “Unsupported” means that the argument has no effect or causes an error. When `install` reads an existing package file, it needs no name, path, or version. When `list` queries instantiated chaincode, the channel is required. The `signpackage` command accepts only an input file name and an output file name.

### Installing Chaincode

The legacy install command bundles the chaincode source code, environment information, and related data into a Chaincode Install Package (CIP) and sends it to the specified peer.

Installation interacts only with the peer. It does not change the ledger state or generate a transaction. Only peers with the chaincode installed can execute it and endorse transactions that use it. By default, the user running the command must be an administrator of the peer.

For example, the following commands install version 1.0 of the test_cc chaincode on the specified peer.

```bash
$ export CORE_PEER_ADDRESS=peer.your_domain.com:7051 # Set the default peer address
$ peer chaincode install \
	-n test_cc \
	-v 1.0 \
	-p github.com/hyperledger/fabric/examples/chaincode/go/chaincode_example02
```

The peer checks and parses the request, then saves the CIP file in `${CORE_PEER_FILESYSTEMPATH}/chaincodes/` under a name of the form cc_name.version, such as /var/hyperledger/production/chaincodes/test_cc.1.0. The peer uses this file for subsequent operations, such as recreating and starting the chaincode container.

A CIP file contains the following main items.

* `ChaincodeDeploymentSpec`: The chaincode source code and associated environment information, such as the name and version.
* The chaincode instantiation policy. If none is specified, an MSP administrator of any organization on the channel can instantiate the chaincode.
* Certificates and signatures of the entities that own the chaincode. This part may be empty.

The central structure is ChaincodeDeploymentSpec (CDS). Its main components are the ChaincodeSpec (CS) data structure, which contains chaincode deployment information, and CodePackage, which contains the chaincode source code and related data. The instantiate and upgrade commands also use both structures.

![Installing chaincode. The client sends the deployment specification to LSCC in a signed proposal, and the peer stores it locally without involving the orderer](_images/chaincode_install_flow.svg)

*The client reads an existing package or builds one from source, signs an installation proposal, and sends it to the peer. Installation is local to the peer. Applies to Fabric 1.x and to 2.x channels where the `V2_0` application capability is disabled.*

* First, construct a signed proposal (SignedProposal).
    * Call `InitCmdFactory()` to initialize helper structures such as EndorserClient (for communicating with peers), BroadcastClient (for communicating with orderers), and Signer (for signing). All chaincode subcommands perform this step, initializing the structures they need.
    * Parse the command-line arguments to determine whether to read the ChaincodeDeploymentSpec (CDS) directly from a supplied package file or construct it from local source files.
    * When building from source, first construct a ChaincodeSpec (CS) from the path, name, and other information supplied on the command line. Combine it with the chaincode package data to create a ChaincodeDeploymentSpec, and pass that to the local `install()` method.
    * The install method constructs a ChaincodeSpec for invoking the LSCC. It sets Type to ChaincodeSpec_GOLANG, ChaincodeId.Name to “lscc”, and Input to “install” + ChaincodeDeploymentSpec. It then wraps the ChaincodeSpec in a ChaincodeInvocationSpec (CIS).
    * Add a header to the ChaincodeInvocationSpec to create a Proposal. In the channel header, set the type to ENDORSER_TRANSACTION, leave the channel ID empty, and set TxID to the hash of a nonce concatenated with the signer’s identity.
    * Sign the Proposal to produce a SignedProposal message.
* Use EndorserClient to send the signed proposal over gRPC to the peer’s `ProcessProposal()` method.
* The peer runs the LSCC installation logic and checks the format, signature, and permissions. If the checks pass, the peer saves the package to its local file system.

The installation request carries a `SignedProposal`. Most chaincode commands use the same structure and differ only in the blue parts of the figure. In each frame, bold text names the structure and gray text names the field that holds it.

![Nested SignedProposal structure for install. The channel ID, chaincode name and arguments vary by command](_images/chaincode_install_structure.svg)

*Applies to Fabric 1.x and to 2.x channels where the `V2_0` application capability is disabled.*

The following table lists the values for each command. The header type is always ENDORSER_TRANSACTION.

Command | Channel ID | Chaincode name | Arguments
-- | -- | -- | --
install | Empty | lscc | install, CDS
instantiate | Target channel | lscc | deploy, channel ID, CDS, endorsement policy, escc, vscc, collection configuration
upgrade | Target channel | lscc | upgrade, with the rest as for instantiate
`list --installed` | Empty | lscc | getinstalledchaincodes
`list --instantiated` | Target channel | lscc | getchaincodes
invoke, query | Target channel | User chaincode | Arguments supplied with `-c`

### Instantiating Chaincode

The legacy `instantiate` command invokes the LSCC to activate installed chaincode on a channel. The peer starts the chaincode container and runs its initialization logic. The client then submits the endorsed transaction to the ordering service.

The identity running instantiate must satisfy the instantiation policy and have write permission on the specified channel. The `-P` argument specifies the endorsement policy, which peers check during the commit phase.

This section does not include a ready-to-run `peer chaincode instantiate` command. On current networks, approve and commit a chaincode definition as described in [The Chaincode Lifecycle](chaincode_v2.md).

The `--collections-config` argument specifies private data collections, which let a subset of channel members share private data. The feature was experimental in Fabric 1.1 and has been supported since 1.2. The current lifecycle uses the same argument, and organizations approve and commit the collection configuration with the chaincode definition. Without collections, the state that chaincode writes is visible to all channel members.

The following example shows a collection configuration file. The comments are for explanation only. The actual file must be JSON without comments.

```jsonc
[
	{
		"name": "public", // Collection name
		"policy": "OR('Org1MSP.member', 'Org2MSP.member')", // Collection members
		"requiredPeerCount": 1, // Minimum number of other peers that must receive the data before the endorsing peer signs
		"maxPeerCount": 3, // Maximum number of other peers to receive the data
		"blockToLive": 99999, // Number of blocks for which the data is kept; 0 means forever
		"memberOnlyRead": true // Whether only clients of collection member organizations can read the data
	},
	{
		"name": "private",
		"policy": "OR('Org1MSP.member')",
		"requiredPeerCount": 1,
		"maxPeerCount": 3,
		"blockToLive": 3,
		"memberOnlyRead": false
	}
]
```

The collection named `public` includes Org1 and Org2. The `private` collection includes only Org1. Only peers of the member organizations store the private data itself. Other peers on the channel store hashes. The policy supports only `OR` syntax. When `memberOnlyRead` is `false`, the peer does not restrict client reads, so the chaincode must enforce any required restrictions.

![Instantiating chaincode. One peer starts the chaincode and endorses, the client submits the transaction for ordering, and the chaincode takes effect once peers commit the block](_images/chaincode_instantiate_flow.svg)

*The client sends an instantiation proposal to a peer, uses the endorsement to assemble a signed transaction, and submits it to the ordering service. Applies to Fabric 1.x and to 2.x channels where the `V2_0` application capability is disabled.*

* First, create a SignedProposal message, much as you would for installation. In the LSCC ChaincodeSpec, Input includes the operation type (“deploy”), channel ID, ChaincodeDeploymentSpec, endorsement policy, escc, vscc, and collection configuration.
* Use EndorserClient to send the signed Proposal to the `ProcessProposal()` method of the specified peer (the endorser). The peer simulates the transaction that invokes LSCC and starts the chaincode container. If instantiation succeeds, it returns a ProposalResponse message containing the endorsement signature.
* Use the ProposalResponse message from the peer to create a SignedTX (a signed transaction in an Envelope structure).
* Send the transaction to an orderer over gRPC with `BroadcastClient`. The ordering service sequences transactions for this channel and creates blocks. Peers retrieve, validate, and commit the blocks.

The proposal contains the arguments for the LSCC deployment request. See the figure and table under “Installing Chaincode”.

The transaction envelope includes the endorsed action and its proposal response. The blue part comes from the peer’s ProposalResponse, while the header and proposal payload come from the original proposal. Transactions submitted by `invoke` use the same structure.

![Transaction Envelope. The header and proposal payload come from the original proposal, and the execution result and endorsements come from the ProposalResponse](_images/chaincode_instantiate_Envelope.svg)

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

*Note: The instantiate command cannot specify an instantiation policy. The policy is written into the package with the `-i` argument of the `package` command.*

### Invoking Chaincode

Use the invoke command to call a method in running chaincode. The command passes the function name and arguments specified by `-c` to the chaincode’s Invoke() method. Invoking chaincode requires interaction with both a peer and an orderer.

For example, run the following command in the peer0 container to transfer 10 yuan from `a` to `b`. On success, the log shows `Chaincode invoke successful. result: status:200`.

```bash
$ peer chaincode invoke \
	-o orderer0:7050 \
	-n test_cc \
	-C ${APP_CHANNEL} \
	-c '{"Args":["invoke","a","b","10"]}' \
	--tls \
	--cafile ${ORDERER_TLS_CA}
```

The current chaincode definition on the channel determines which version runs. The `invoke` command has no version argument.

![Invoking chaincode. A peer simulates and endorses, and a query ends there. An invoke goes on to submit a transaction for ordering, and peers validate it before updating the world state](_images/chaincode_invoke_flow.svg)

*The client sends a proposal to the endorsing peer, checks the response, and submits the signed transaction to the orderer. The `peer chaincode invoke` and `query` commands in Fabric 2.x and 3.x follow the same flow.*

* First, create a SignedProposal message. Construct a ChaincodeSpec from the supplied arguments, setting Input to the invocation arguments, and wrap it in a ChaincodeInvocationSpec. Combine this with the channel ID and the signer’s identity to create a Proposal with the channel header type set to ENDORSER_TRANSACTION, and sign it.
* Use EndorserClient to send the signed Proposal to the `ProcessProposal()` method of the specified peer (the endorser). The peer simulates the invocation and, on success, returns a ProposalResponse message with the endorsement signature. When several peers are specified, the client checks that their response payloads match.
* Use the ProposalResponse message from the peer to create a SignedTX (a signed transaction in an Envelope structure).
* Submit the transaction over gRPC with `BroadcastClient`. The ordering service sequences it within the channel. Peers retrieve the resulting block, validate its transactions, and commit it.

The signed proposal sent to the peer follows the structure shown under “Installing Chaincode”, and the envelope sent to the orderer follows the one shown under “Instantiating Chaincode”. Only the ChaincodeSpec changes. It contains the user chaincode name and invocation arguments.

By default, `invoke` returns after the ordering service accepts the transaction and does not wait for peers to validate it. Invalid transactions remain in the block but do not update the world state. To confirm that a transaction took effect, add the `--waitForEvent` flag or query the resulting state afterward.

### Querying Chaincode

Use `query` to read ledger state from a peer. The chaincode must implement the query logic. The client sends a signed proposal to the peer’s `ProcessProposal()` method, the chaincode’s `Invoke()` method handles the arguments supplied with `-c`, and the client prints the contents of proposalResp.Response.Payload. Unlike `invoke`, `query` creates no SignedTX and does not contact the orderer.

For example, suppose instantiation sets the balances of `a` and `b` to 100 and 200. Before the transfer, the following command returns the initial balance of `a`.

```bash
$ peer chaincode query \
	-n test_cc \
	-C ${APP_CHANNEL} \
	-c '{"Args":["query","a"]}'
100
```

After the transfer of 10 yuan from `a` to `b`, the balances are 90 and 210.

### Upgrading Chaincode

To fix vulnerabilities or add functionality, you can upgrade chaincode to a new version. Under the legacy lifecycle, install the new version on the peers, then run `peer chaincode upgrade` to activate it on the channel. The upgrade runs the new version’s Init() method, so make sure it does not overwrite existing state by accident.

In Fabric 2.5 LTS and 3.x, repackage and install the chaincode, have each organization approve a new definition with an incremented sequence number, and commit it to the channel. See [Upgrade the Chaincode](chaincode_v2.md).

An upgrade follows the same proposal, endorsement, and submission sequence as instantiation. See the figure under “Instantiating Chaincode”. In the LSCC ChaincodeSpec, the operation type in Input is “upgrade”.

### Listing Installed and Instantiated Chaincode (Legacy Lifecycle)

The legacy list subcommand lets you query chaincode installed on a peer (--installed) or instantiated on a channel (--instantiated). It sends the request to a peer, where the query calls an interface provided by LSCC. The corresponding commands in the current lifecycle are `peer lifecycle chaincode queryinstalled` and `querycommitted`.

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

![Listing chaincode. Depending on the option, LSCC returns the chaincode installed on the peer or instantiated on the channel, without involving the orderer](_images/chaincode_list_flow.svg)

*The client queries LSCC on the target peer. The installed list is local to that peer, while the instantiated list belongs to a particular channel. Applies to Fabric 1.x and to 2.x channels where the `V2_0` application capability is disabled.*

* First, create a chaincode invocation spec for LSCC from the supplied arguments. In the LSCC ChaincodeSpec, set Input to getinstalledchaincodes or getchaincodes, depending on the query type.
* Wrap the LSCC chaincode invocation spec in a Proposal with the header type set to ENDORSER_TRANSACTION. Leave the channel ID empty for installation queries or set it to the specified channel for instantiation queries.
* Use EndorserClient to send the signed Proposal to the `ProcessProposal()` method of the specified peer (the endorser). The peer runs the corresponding LSCC logic and returns a ProposalResponse message.
* The client parses the ProposalResponse message from the peer and prints the query results on success.

### Packaging and Signing Chaincode

The legacy lifecycle bundles chaincode data into a package that several owners can sign. The current lifecycle uses `peer lifecycle chaincode package` to generate a `.tar.gz` chaincode package and has no corresponding signing command.

The package command supports three specific arguments.

* -s, --cc-package: Creates a complete package that several owners can sign, instead of packaging only the ChaincodeDeploymentSpec structure.
* -S, --sign: Used with `-s`. Signs the package file using the local MSP specified by `peer.localMspId` in core.yaml. If the package is not signed at this point, signpackage cannot add signatures to it later.
* -i, --instantiate-policy string: Used with `-s`. Specifies the instantiation policy. Defaults to an administrator of the local MSP.

For example, the following command creates a local package file named ccpack.out.

```bash
$ peer chaincode package \
	-n test_cc -p github.com/hyperledger/fabric/examples/chaincode/go/chaincode_example02 \
	-v 1.0 \
	-s \
	-S \
	-i "AND('Org1MSP.admin')" \
	ccpack.out
```

You can also pass the package file directly to install, as shown below.

```bash
$ peer chaincode install ccpack.out
```

The signpackage command signs a package file by adding the current MSP’s signature to the list of signatures.

```bash
$ peer chaincode signpackage ccpack.out signedccpack.out
```

With the `-s` flag, the package file contains three main components.

* The ChaincodeDeploymentSpec structure.
* The instantiation policy.
* A list of owners’ signatures.

The overall implementation proceeds as follows.

* First, call `InitCmdFactory()` to initialize Signer and other structures. Packaging runs entirely locally and requires no connection to an endorser or orderer.
* Call `getChaincodeSpec()` to parse the command-line arguments and construct a ChaincodeSpec.
* Combine the ChaincodeSpec with the chaincode data to construct a ChaincodeDeploymentSpec and pass it to `getChaincodeInstallPackage()`.
* The `getChaincodeInstallPackage()` method adds the instantiation policy and signatures to produce a SignedChaincodeDeploymentSpec. It then uses this as Data to construct an Envelope with the ChannelHeader type set to CHAINCODE_PACKAGE.
* Serialize the Envelope and write it to the specified local file.

The envelope wraps the signed deployment specification, including the instantiation policy and owner endorsements.

![Envelope of a chaincode package file, with the deployment specification, instantiation policy and list of owner signatures](_images/chaincode_package_Envelope.svg)

*Applies to Fabric 1.x and to 2.x channels where the `V2_0` application capability is disabled.*
