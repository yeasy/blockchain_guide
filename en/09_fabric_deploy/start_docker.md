## Running a Fabric Network in Containers

This exercise starts a Fabric 3.1.4 Raft test network. Three orderers and four peers from two organizations join `businesschannel`. In [The Chaincode Lifecycle](../10_fabric_op/chaincode_v2.md), you deploy `exp02` and verify that both organizations report the same balances.

### Preparing the Test Environment

Use an ARM64 Docker environment, such as Docker on Apple silicon. The external chaincode container in this example is pinned to `linux/arm64`. The host requires Git, curl, GNU Make, Python 3.10 or later, and Docker Compose 2.24.4 or later with support for `!override`. The upstream scripts also call `docker-compose`, so first verify that this command points to a working installation of Compose.

```bash
docker version
docker compose version
docker-compose version
```

Verify that the `Server` section of `docker version` shows `OS/Arch: linux/arm64`.

This exercise uses publicly available demo identities and fixed container names. Use an isolated test environment and make sure no other Fabric containers use the same ports or names. The configuration binds published ports to the host’s loopback address. It also has every peer receive blocks directly from the ordering service. Calls to the orderers’ administration APIs use HTTP on the local host. Connections between nodes use TLS for transaction traffic. The peer containers mount the Docker socket, so this configuration is suitable only for a controlled test environment.

### Starting the Nodes

In a new working directory, clone the [companion examples](https://github.com/yeasy/docker-compose-files/tree/e9003ad54ef000d39f9c9c0e8d154dbc0e4d5e32/hyperledger_fabric/v3.1.4) and check out the commit tested for this section. The example includes demo identities for both organizations and the channel’s genesis block.

```bash
git clone https://github.com/yeasy/docker-compose-files.git
cd docker-compose-files
git checkout --detach e9003ad54ef000d39f9c9c0e8d154dbc0e4d5e32
cd hyperledger_fabric/v3.1.4

curl -fsSL https://raw.githubusercontent.com/yeasy/blockchain_guide/master/09_fabric_deploy/compose-loopback.yaml -o compose-loopback.yaml
export COMPOSE_PROJECT_NAME=blockchain-guide-fabric
export NETWORK=blockchain-guide-fabric
docker network create "$NETWORK"
docker compose -f docker-compose-2orgs-4peers-raft.yaml -f compose-loopback.yaml up -d --wait --wait-timeout 120
docker compose -f docker-compose-2orgs-4peers-raft.yaml -f compose-loopback.yaml ps
```

The output should list three orderers, four peers, and one `fabric-cli` container. Keep the same directory and terminal session for the remaining commands. They use the same Compose project and network. The exercise starts Compose directly because the upstream `make start` target first runs `make clean`, which can remove other Fabric containers by image name in the current Docker environment.

### Creating the Channel and Joining the Nodes

The following commands create the channel only after all three orderer administration endpoints respond. If a request fails, check the orderer on the port shown in the error.

```bash
(
  set -e
  for port in 9443 10443 11443; do
    curl -fsS --retry 12 --retry-delay 1 --retry-all-errors \
      "http://127.0.0.1:$port/participation/v1/channels" >/dev/null || {
        echo "Orderer on port $port is not ready" >&2
        exit 1
      }
  done

  make -j1 channel_test
  sleep 5   # Wait for the orderers to elect a Raft leader
  make -j1 update_anchors
  make -j1 test_channel_list test_channel_getinfo
)
```

`channel_test` uses the Channel Participation API to join all three orderers to `businesschannel`, then joins the four peers. Check each orderer with the commands below. Each response should list `businesschannel` in the `channels` field.

```bash
(
  for port in 9443 10443 11443; do
    curl -fsS "http://127.0.0.1:$port/participation/v1/channels" || exit 1
    printf '\n'
  done
)
```

Next, follow [Chaincode Lifecycle in Chapter 10](../10_fabric_op/chaincode_v2.md) to approve and commit the chaincode definition, transfer funds, and query the balances.

### Stopping the Test Network

After completing Chapter 10, run the following commands in the same directory and terminal session. The `--volumes` option deletes the test ledgers for this Compose project so you can start from the initial state next time.

```bash
docker compose -f docker-compose-ccaas.yaml down --volumes
docker compose -f docker-compose-2orgs-4peers-raft.yaml -f compose-loopback.yaml down --volumes
docker network rm "$NETWORK"
```

### Optional Exercises

- This Raft exercise uses pregenerated identities. To examine the Fabric CA HTTPS service, see the [Fabric 2.5 CA configuration in the same example repository](https://github.com/yeasy/docker-compose-files/blob/e9003ad54ef000d39f9c9c0e8d154dbc0e4d5e32/hyperledger_fabric/v2.5.0/base-raft.yaml). That directory pins Fabric CA to version 1.5.24, which is released separately from Fabric.
- To try CA registration, CouchDB, or BFT ordering, set up a separate test environment and follow the [official Fabric test network instructions](https://hyperledger-fabric.readthedocs.io/en/latest/test_network.html) for the corresponding version. The official example uses `fabric-samples`. Its `network.sh` script and the Compose project in this section manage separate environments.
