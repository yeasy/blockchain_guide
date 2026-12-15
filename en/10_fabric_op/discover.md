## Service Discovery

Clients need to know which organizations belong to the network, where to find endorsing peers, and which chaincode those peers have installed.

Before Fabric 1.2.0, operators collected this information manually. Static configurations were prone to errors and needed updates whenever a node came online or went offline.

Fabric 1.2.0 introduced a discovery service on peers. The `discover` command-line client (in `discovery/cmd`) queries a peer for network information.

This section covers the standalone discovery tool. The sample output illustrates the structure of the queries. The signing material, paths, and network addresses come from the original example environment. In [this book's Raft lab](../09_fabric_deploy/start_docker.md), first use the [channel and chaincode commands](node.md) to check membership and deployment status. For applications, Fabric Gateway calls the discovery service on the server side, so clients do not need to run `discover` separately.

### Main Features

The discover tool currently supports the following queries.

* Peer information. Use the `peers` subcommand to query peer identities, services, and other details.
* Channel configuration. Use the `config` subcommand to query the channel configuration, including member organizations and ordering service information.
* Chaincode endorsement information. Use the `endorsers` subcommand to find peers that can endorse a particular chaincode.

The command syntax is `discover [global options] <subcommand> [subcommand options]`.

### Global Options

The discover tool supports the following global options.

```text
* --help: Display help.
* --configFile=CONFIGFILE: Load options from a configuration file instead of specifying them on the command line.
* --peerTLSCA=PEERTLSCA: Specify the CA certificate used to verify the peer's TLS certificate.
* --tlsCert=TLSCERT: Specify the client's TLS certificate (optional, used when the peer verifies the client's TLS certificate).
* --tlsKey=TLSKEY: Specify the client's TLS private key (optional, used when the peer verifies the client's TLS certificate).
* --userKey=USERKEY: Specify the client's private signing key.
* --userCert=USERCERT: Specify the client's signing certificate.
* --MSP=MSP: Specify the client's MSP ID.
```

### Subcommands

The discover tool currently supports four subcommands, `peers`, `config`, `endorsers`, and `saveConfig`. Use `help <subcommand>` to see what each subcommand does and how to use it.

#### The peers Subcommand

Displays information about peers in the network, including their MSP IDs, gRPC listening addresses, and identity certificates.

The command syntax is `peers [options]`. The following options are available.

```text
* --server=SERVER: Specify the address of the peer to connect to.
* --channel=CHANNEL: Specify the channel whose peers to query.
```

For example, run the following command to query peer0.org1.example.com for information about peers on businesschannel.

```bash
$ discover \
    --peerTLSCA tls/ca.crt \
    --userKey msp/keystore/f76cf3c92dac81103c82d5490c417ac0123c279f93213f65947d8cc69e11fbc5_sk \
    --userCert msp/signcerts/Admin\@org1.example.com-cert.pem \
    --MSP Org1MSP \
    --tlsCert tls/client.crt \
    --tlsKey tls/client.key \
    peers \
    --server peer0.org1.example.com:7051 \
    --channel businesschannel

[
	{
		"MSPID": "Org2MSP",
		"Endpoint": "peer1.org2.example.com:7051",
		"Identity": "-----BEGIN CERTIFICATE-----\nMIICKD...pVTw==\n-----END CERTIFICATE-----\n"
	},
	{
		"MSPID": "Org2MSP",
		"Endpoint": "peer0.org2.example.com:7051",
		"Identity": "-----BEGIN CERTIFICATE-----\nMIICKT...cGaA=\n-----END CERTIFICATE-----\n"
	},
	{
		"MSPID": "Org1MSP",
		"Endpoint": "peer0.org1.example.com:7051",
		"Identity": "-----BEGIN CERTIFICATE-----\nMIICKD...mgaA==\n-----END CERTIFICATE-----\n"
	},
	{
		"MSPID": "Org1MSP",
		"Endpoint": "peer1.org1.example.com:7051",
		"Identity": "-----BEGIN CERTIFICATE-----\nMIICKD...UO+g==\n-----END CERTIFICATE-----\n"
	}
]
```

The results show that businesschannel currently has 4 peers belonging to 2 organizations.

* Org1MSP
  * peer0.org1.example.com
  * peer1.org1.example.com
* Org2MSP
  * peer0.org2.example.com
  * peer1.org2.example.com

#### The config Subcommand

Displays channel configuration information, including each organization's MSP information and details about the orderers.

The command syntax is `config [<options>]`. The following options are available.

```text
* --server=SERVER: Specify the address of the peer to connect to.
* --channel=CHANNEL: Specify the channel whose configuration to query.
```

For example, run the following command to query peer0.org1.example.com for the configuration of businesschannel.

```bash
$ discover \
    --peerTLSCA tls/ca.crt \
    --userKey msp/keystore/f76cf3c92dac81103c82d5490c417ac0123c279f93213f65947d8cc69e11fbc5_sk \
    --userCert msp/signcerts/Admin\@org1.example.com-cert.pem \
    --MSP Org1MSP \
    --tlsCert tls/client.crt \
    --tlsKey tls/client.key \
    config \
    --server peer0.org1.example.com:7051 \
    --channel businesschannel

{
	"msps": {
		"OrdererMSP": {
			"name": "OrdererMSP",
			"root_certs": [
				"LS0tLS...tLQo="
			],
			"admins": [
				"LS0tLS...LS0K"
			],
			"crypto_config": {
				"signature_hash_family": "SHA2",
				"identity_identifier_hash_function": "SHA256"
			},
			"tls_root_certs": [
				"LS0tLS...0tCg=="
			]
		},
		"Org1MSP": {
			"name": "Org1MSP",
			"root_certs": [
				"LS0tLS...0tCg=="
			],
			"admins": [
				"LS0tLS...LS0K"
			],
			"crypto_config": {
				"signature_hash_family": "SHA2",
				"identity_identifier_hash_function": "SHA256"
			},
			"tls_root_certs": [
				"LS0tLS...LS0K"
			],
			"fabric_node_ous": {
				"enable": true,
				"client_ou_identifier": {
					"certificate": "LS0tLS...0tCg==",
					"organizational_unit_identifier": "client"
				},
				"peer_ou_identifier": {
					"certificate": "LS0tLS...0tCg==",
					"organizational_unit_identifier": "peer"
				}
			}
		},
		"Org2MSP": {
			"name": "Org2MSP",
			"root_certs": [
				"LS0tLS...LS0K"
			],
			"admins": [
				"LS0tLS...0tCg=="
			],
			"crypto_config": {
				"signature_hash_family": "SHA2",
				"identity_identifier_hash_function": "SHA256"
			},
			"tls_root_certs": [
				"LS0tLS...LS0K"
			],
			"fabric_node_ous": {
				"enable": true,
				"client_ou_identifier": {
					"certificate": "LS0tLS...LS0K",
					"organizational_unit_identifier": "client"
				},
				"peer_ou_identifier": {
					"certificate": "LS0tLS...LS0K",
					"organizational_unit_identifier": "peer"
				}
			}
		}
	},
	"orderers": {
		"OrdererMSP": {
			"endpoint": [
				{
					"host": "orderer.example.com",
					"port": 7050
				}
			]
		}
	}
}
```

The results show information about each MSP on the channel and the ordering service.

#### The endorsers Subcommand

Displays information about endorsing peers in the network, including their MSP IDs, ledger heights, service endpoints, and identity certificates.

The command syntax is `endorsers [options]`. The following options are available.

```text
* --server=SERVER: Specify the address of the peer to connect to.
* --channel=CHANNEL: Specify the channel whose peers to query.
* --chaincode=CHAINCODE: Specify a list of chaincode names.
* --collection=CC:C1,C2...: Specify the collections for a chaincode.
```

For example, run the following command to find peers that can endorse transactions involving the collectionMarbles collection of the marblesp chaincode.

```bash
$ discover \
    --peerTLSCA tls/ca.crt \
    --userKey msp/keystore/f76cf3c92dac81103c82d5490c417ac0123c279f93213f65947d8cc69e11fbc5_sk \
    --userCert msp/signcerts/Admin\@org1.example.com-cert.pem \
    --MSP Org1MSP \
    --tlsCert tls/client.crt \
    --tlsKey tls/client.key \
    endorsers \
    --server peer0.org1.example.com:7051 \
    --channel businesschannel \
    --chaincode marblesp \
    --collection=marblesp:collectionMarbles

[
	{
		"Chaincode": "marblesp",
		"EndorsersByGroups": {
			"G0": [
				{
					"MSPID": "Org1MSP",
					"LedgerHeight": 10,
					"Endpoint": "peer1.org1.example.com:7051",
					"Identity": "-----BEGIN CERTIFICATE-----\nMIICKD...UO+g==\n-----END CERTIFICATE-----\n"
				},
				{
					"MSPID": "Org1MSP",
					"LedgerHeight": 10,
					"Endpoint": "peer0.org1.example.com:7051",
					"Identity": "-----BEGIN CERTIFICATE-----\nMIICKD...mgaA==\n-----END CERTIFICATE-----\n"
				}
			],
			"G1": [
				{
					"MSPID": "Org2MSP",
					"LedgerHeight": 10,
					"Endpoint": "peer0.org2.example.com:7051",
					"Identity": "-----BEGIN CERTIFICATE-----\nMIICKT...cGaA=\n-----END CERTIFICATE-----\n"
				},
				{
					"MSPID": "Org2MSP",
					"LedgerHeight": 10,
					"Endpoint": "peer1.org2.example.com:7051",
					"Identity": "-----BEGIN CERTIFICATE-----\nMIICKD...pVTw==\n-----END CERTIFICATE-----\n"
				}
			]
		},
		"Layouts": [
			{
				"quantities_by_group": {
					"G0": 1
				}
			},
			{
				"quantities_by_group": {
					"G1": 1
				}
			}
		]
	}
]
```

The results list eligible endorsing peers by group.

#### The saveConfig Subcommand

This command saves the specified option values to a local file without contacting a peer. Subsequent commands can reference this file instead of specifying each value again.

Use `--configFile=CONFIGFILE` to specify the path to the file where the command will save the options.

For example, run the following command to save the specified options to a local file named discover_config.yaml.

```bash
$ discover \
    --peerTLSCA tls/ca.crt \
    --userKey msp/keystore/f76cf3c92dac81103c82d5490c417ac0123c279f93213f65947d8cc69e11fbc5_sk \
    --userCert msp/signcerts/Admin\@org1.example.com-cert.pem \
    --MSP Org1MSP \
    --tlsCert tls/client.crt \
    --tlsKey tls/client.key \
    --configFile discover_config.yaml \
    saveConfig
```

After the command finishes, the local `discover_config.yaml` file contains the following settings.

```yaml
version: 0
tlsconfig:
  certpath: /etc/hyperledger/fabric/crypto-config/peerOrganizations/org1.example.com/users/Admin@org1.example.com/tls/client.crt
  keypath: /etc/hyperledger/fabric/crypto-config/peerOrganizations/org1.example.com/users/Admin@org1.example.com/tls/client.key
  peercacertpath: /etc/hyperledger/fabric/crypto-config/peerOrganizations/org1.example.com/users/Admin@org1.example.com/tls/ca.crt
  timeout: 0s
signerconfig:
  mspid: Org1MSP
  identitypath: /etc/hyperledger/fabric/crypto-config/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp/signcerts/Admin@org1.example.com-cert.pem
  keypath: /etc/hyperledger/fabric/crypto-config/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp/keystore/f76cf3c92dac81103c82d5490c417ac0123c279f93213f65947d8cc69e11fbc5_sk
```

To reuse these settings without entering them manually, specify `--configFile discover_config.yaml`.

You can also write the configuration file by hand, but generating it with saveConfig is faster and easier.
