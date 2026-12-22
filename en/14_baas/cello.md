## Building a Blockchain Service with Hyperledger Cello

The previous two sections covered commercial cloud services. Hyperledger Cello is an open-source alternative that lets an organization build a blockchain service platform on its own infrastructure and manage networks throughout their lifecycle. In the typical arrangement below, an operator uses Cello to create and manage several blockchains on the underlying resources, and users work with those blockchains.

![Typical use of Cello: an operator works with Cello, which creates and manages several blockchains on the underlying resources for users](_images/cello.svg)

The name refers to the strings of a cello, each representing a blockchain under management.

### Basic Architecture and Features

In January 2017, the IBM engineering team I led contributed Cello to Hyperledger. It is written primarily in Python and JavaScript. The project moved to LFDT Labs in May 2025. The diagram below shows the architecture of v1.2.0. Organizations share one server, and an agent on each node host creates nodes through Docker.

![Cello v1.2.0 architecture: the server contains the dashboard, API engine, and PostgreSQL, and the API engine sends tasks to the agent on a node host](_images/cello_arch.svg)

Cello has the following design goals.

* Manage the entire blockchain lifecycle, including creation, configuration, use, health checks, and deletion.
* Use various types of infrastructure as underlying resource pools, including bare-metal servers, virtual machines, and container clouds (Docker, Swarm, Kubernetes).
* Support multiple blockchain platforms and custom configurations, with a current focus on Hyperledger Fabric.
* Monitor and analyze the operational health of blockchain networks and smart contracts.
* Integrate third-party blockchain platforms, schedulers, monitoring systems, and driver agents through pluggable interfaces.

Releases differ in what they implement. The first example uses v1.2.0, released in October 2025, to deploy Cello on a Docker host and create a Fabric network. The section then uses the interface of an earlier release to show how Cello managed resource pools.

### Preparing the Environment

Cello v1.2.0 consists of a server and agents. Organizations share the server, which includes the dashboard, the API engine, and a PostgreSQL database. Agents run on the hosts that provide blockchain nodes and use Docker to create peers and ordering nodes.

The [setup guide](https://github.com/hyperledger-cello/cello/blob/v1.2.0/docs/setup/server.md) calls for a host with 4 CPU cores, 8 GB of memory, and 100 GB of disk space. Install git, make, Docker, and Docker Compose V2.

### Downloading the Cello Source Code

Clone v1.2.0 from the official repository. Image names, ports, and commands on the main branch may differ from those below.

```sh
$ git clone --branch v1.2.0 https://github.com/hyperledger-cello/cello.git && cd cello
```

### Starting the Services

Set the local storage path and run `make local`. The command builds the images and starts the server and an agent on the same host.

```sh
$ export CELLO_STORAGE_PATH=$(pwd)/cello
$ make local
```

Run `docker ps` to check for the following containers.

| Container | Purpose | Published host ports |
| --- | --- | --- |
| `cello-dashboard` | Web interface | 8081 |
| `cello-api-engine` | REST API | 8080 |
| `cello-postgres` | Database | 5432 |
| `cello-docker-agent` | Creates and manages blockchain nodes | 5001, 2375 |

If a container fails to start, inspect its output with `docker logs`. Once the images have been built, `make start` and `make stop` start and stop the services. `make clean` stops the services and removes the containers, and `make help` lists all commands.

Use this default configuration only for testing in an isolated environment. The ports listen on all of the host’s network addresses, and the database uses a fixed, weak password. The agent mounts the host’s Docker socket, and its API has no authentication. Anyone who can reach port `5001` can create containers on the host, which amounts to root access. Before deploying Cello on a shared network, change the default passwords and restrict access to these ports with a firewall. Only the server should be able to reach the agent port. The diagram below shows the ports and access paths when the server and agents run on separate hosts.

![Cello v1.2.0 deployment and ports: browsers reach port 8081, the API engine reaches port 5001 on each node host, and a firewall blocks other sources from the agent](_images/cello_deployment_topo.svg)

*In v1.2.0, channel creation works only when the server and agents run on the same host. See step 5 below.*

### Creating a Fabric Network

The [v1.2.0 tutorials](https://github.com/hyperledger-cello/cello/tree/v1.2.0/docs/tutorials) use the dashboard to create a Fabric network as follows.

1. **Register an organization.** Open `localhost:8081`, create the organization and its first administrator on the registration page, and log in. Name the organization like a hostname, for example `org1.cello.com`. The built-in user `admin@cello.com` belongs to no organization and can only browse.
2. **Register an agent.** Enter the agent’s URL on the agent management page. The default port is `5001`.
3. **Create nodes.** Create at least one peer and one ordering node.
4. **Create a network.** The server asks the agent to start node containers only after the nodes join a network.
5. **Create a channel.** Select the peers and ordering nodes that will join. In v1.2.0, [channel creation](https://github.com/hyperledger-cello/cello/issues/733) works only when the server and agents run on the same host.
6. **Deploy chaincode.** Package the chaincode yourself and upload it, then install, approve, and commit it. The v1.2.0 dashboard cannot invoke chaincode, so use the Fabric CLI or Gateway SDK.

### Resource Pools in Earlier Releases

Cello v0.9 and earlier used a master-worker architecture. A master managed several workers, created blockchains on them in advance, and assigned those chains to users on request. The interface below no longer applies to current releases, but it shows how a BaaS platform can manage pools of hosts and chains.

The master reached the Docker service on each worker through port `2375`. This unencrypted, unauthenticated access effectively grants root access to the host and should no longer be used. Prefer SSH for remote Docker management. If the API must be exposed, use port `2376` with mutual TLS authentication and restrict source addresses.

The administration dashboard contained the following pages.

| Page | Function |
| --- | --- |
| Overview | Shows the overall system status |
| System Status | Displays selected statistics |
| Hosts | Manages all hosts (worker nodes) |
| Active Chains | Manages all chains in the resource pool |
| Inused Chains | Manages chains currently assigned to users |
| Release History | Lists chains that users have released |

#### Hosts Page

The **Hosts** page lists worker nodes, their status, the number of chains on each host, and the host’s capacity. A gray background marks a host excluded from automatic assignment.

![Hosts page: each host has a maximum number of chains, and gray rows are excluded from automatic assignment](_images/cello_dashboard_hosts_table.png)

*The Hosts page in an early Cello release, around 2017.*

A host’s Actions drop-down menu contains the following options.

* Fillup: Start additional blockchains until the host reaches its limit.
* Clean: Remove all chains on the host that are not assigned to users.
* Config: Change host settings such as the name and maximum number of chains.
* Reset: Reset the host. This option is available only when no chains on the host are assigned to users.
* Delete: Remove the host from the resource pool.

Select **Add Host** and enter the host name, Docker daemon URL, capacity, and logging settings. The form also lets you enable automatic assignment and keep the host filled to capacity.

#### Active Chains Page

The **Active Chains** page lists each chain’s name, type, status, health, size, and host. A gray background identifies chains already assigned to users.

![Active Chains page: gray rows are chains assigned to users, and the open menu lists the available actions](_images/cello_dashboard_activechains_table.png)

*The Active Chains page in an early Cello release, around 2017.*

A chain’s Actions drop-down menu contains the following options.

* Start: Start the chain if it is stopped.
* Stop: Stop a running chain.
* Restart: Restart the chain.
* Delete: Delete the chain.
* Release: Release an assigned chain. The system then deletes it.

If a host has spare capacity, select **Add Chain** and specify the name, host, chain size, and consensus plugin.

#### User Dashboard

Users logged in to the User Dashboard to request and use chains. It contained the following pages.

| Page | Function |
| --- | --- |
| Chain List | Shows all chains the user has requested |
| Chain Details | Shows the block height, channel count, number of chaincode installations and instantiations, recent blocks, recent transactions, and operation history |
| Smart Contract Template List | Shows the smart contract code the user has uploaded and supports multiple versions |
| Smart Contract Template Details | Lists the versions and deployments of a contract and lets users deploy it |
| Smart Contract Operations | Invokes and queries deployed smart contracts |
| Running | Lists all smart contract deployments, including failed attempts |

### Extending Cello

The Cello server exposes a REST API, on port `8080` by default. In v1.2.0 it covers organizations, users, agents, networks, nodes, channels, and chaincode. The default deployment serves the API documentation at `localhost:8080/api/v1/docs/`.

A service provider can use this API to build a custom interface or integrate network management with existing operational tools.
