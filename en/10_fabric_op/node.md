## Managing Nodes

Fabric assigns distinct responsibilities to peers, orderers, and certificate authorities.

### Node Types

#### Peers

Peers have three main responsibilities.
*   **Ledger storage**. Maintain the blockchain and world state database for each channel the peer joins.
*   **Endorsement**. Simulate transaction proposals by executing chaincode and sign the results.
*   **Validation and commitment**. Validate transactions, commit blocks, and apply valid changes to the world state.

Peers can serve the following roles:
*   **Endorsing peer (endorser)**: Executes chaincode and signs the results to endorse them.
*   **Committing peer (committer)**: Validates transactions and writes blocks to the ledger. All peers are committers.
*   **Anchor peer**: Enables peers in different organizations to discover one another through the gossip protocol.

#### Orderers

Orderers sequence transactions and generate blocks:
*   Receive transactions from clients.
*   Establish a consistent transaction order for each channel.
*   Package transactions into blocks and distribute them to peers.

Fabric 2.5 LTS commonly uses Raft consensus. Fabric 3.x also supports Byzantine fault-tolerant (BFT) ordering and removes support for Kafka.

#### CA Nodes

Certificate authority (CA) nodes manage identities:
*   Issue digital certificates to network participants.
*   Register identities, and renew and revoke certificates.

### Common Administrative Tasks

#### Checking Node Status

Run the following commands in the [lab directory](../09_fabric_deploy/start_docker.md). After you [install exp02](chaincode_v2.md), the second command should display the package ID for that chaincode.

```bash
make -j1 test_channel_getinfo
make -j1 test_cc_queryinstalled
```

#### Managing Node Logs

```bash
docker logs --tail 80 peer0.org1.example.com
```

To change the log level at runtime, use the [operations service’s `/logspec` endpoint](operation.md). Send the request from a network that can reach the operations endpoint.

#### Managing Orderer Clusters

Raft and BFT orderer clusters support adding and removing nodes dynamically. To add or remove an orderer, update the channel’s consenter list through a [channel configuration update](channel.md), and run `osnadmin channel join` or `osnadmin channel remove` so that the orderer joins or leaves the channel.

For production deployment, backup, and certificate management, see [Operational Best Practices](best_practice.md).
