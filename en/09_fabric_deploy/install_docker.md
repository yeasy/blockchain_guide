## Configuring Containers

The container deployment in this chapter uses Docker and Docker Compose.

Before starting [the container exercise](start_docker.md), check that Docker can run the ARM64 images and that Compose meets the version requirement.

## 1. Install Docker

On Linux, follow the [Docker Engine installation guide](https://docs.docker.com/engine/install/) to select your distribution and the official package repository. On macOS or Windows, you can use [Docker Desktop](https://www.docker.com/products/docker-desktop).

Docker Engine 29 and later require Fabric 2.5.15, Fabric 3.1.4, or a later patch release in either series.

## 2. Install Docker Compose

Docker Desktop includes Compose. On Linux, follow the [Compose plugin installation guide](https://docs.docker.com/compose/install/linux/) to set up `docker compose`. The exercise requires Compose 2.24.4 or later for `!override` support. The chaincode scripts also call `docker-compose`. Both commands must run a compatible version of Compose. One option is the [standalone installation](https://docs.docker.com/compose/install/standalone/).

```bash
docker version
docker compose version
docker-compose version
```

For this exercise, check that the `Server` section of `docker version` reports `OS/Arch: linux/arm64`.

## 3. Core Fabric Images

Most Fabric deployments run nodes in containers. The table lists the core images.

| Image name | Description |
| :--- | :--- |
| `hyperledger/fabric-peer` | A peer that maintains the ledger, validates transactions, and invokes chaincode. |
| `hyperledger/fabric-orderer` | An ordering node that sequences transactions and groups them into blocks. |
| `hyperledger/fabric-tools` | A command-line environment that includes `peer`, `osnadmin`, `configtxgen`, and other tools. It is published for Fabric 1.x and 2.x. Stable 3.x releases no longer include it, so use the release binaries instead. |
| `hyperledger/fabric-ccenv` | The build environment for Go chaincode. Java and Node.js chaincode use `fabric-javaenv` and `fabric-nodeenv`, respectively. |
| `hyperledger/fabric-baseos` | The base image for running Go chaincode. |
| `hyperledger/fabric-ca` | A certificate authority (CA) service for identity management. |
| `couchdb` | An optional peer state database that supports rich queries. |

**Choosing a state database**:
*   **LevelDB (preferred)**. The default state database runs inside the peer. Its performance and simpler administration make it a good choice for workloads that require only key-based access.
*   **CouchDB**. Choose CouchDB for rich queries that filter JSON documents by multiple attributes.

**Note**: Fabric deprecated the Kafka and ZooKeeper images used in earlier releases in 2.x and removed them in 3.x. Prefer Raft for new networks. If you need Byzantine fault tolerance, consider the BFT ordering service in Fabric 3.x.

## 4. Get the Images

The [accompanying Compose exercise](start_docker.md) pulls the Fabric 3.1.4 node images specified in the configuration and builds the external chaincode image when you deploy `exp02`. The upstream `install-fabric.sh` script downloads the images required for Fabric’s official test network.

You can also pull specific image versions manually:

```bash
# Example using Fabric 2.5 LTS and the separately released Fabric CA
export FABRIC_VERSION=2.5.17
export CA_VERSION=1.5.24

# Pull the images
docker pull hyperledger/fabric-peer:$FABRIC_VERSION
docker pull hyperledger/fabric-orderer:$FABRIC_VERSION
docker pull hyperledger/fabric-tools:$FABRIC_VERSION
docker pull hyperledger/fabric-ccenv:$FABRIC_VERSION
docker pull hyperledger/fabric-baseos:$FABRIC_VERSION
docker pull hyperledger/fabric-ca:$CA_VERSION
```

## 5. Image Tags

Fabric images are available with several tags:
*   `2.5.17`. A specific patch release. In production, pin all nodes to the same patch release.
*   `2.5`. A recent patch in this release series. When a peer builds chaincode, it looks for `fabric-ccenv` and `fabric-baseos` by their two-digit version tags. Prepare images with these tags in advance for offline environments.
*   `latest`. This tag can change between pulls and does not always refer to the highest version. After the release of 3.1.5, for example, it still pointed to 2.5.x. Do not use it in production.

Images for Fabric 2.5 and later support amd64 and arm64. Docker normally selects the appropriate image from the manifest list.

Make sure the image versions in your `docker-compose.yaml` file match the versions you downloaded. Otherwise, startup may fail or pull the images again.
