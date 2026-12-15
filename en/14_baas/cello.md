## Building a Blockchain Service with Hyperledger Cello

A BaaS platform can spare developers and operators much of the manual work of provisioning networks. Hyperledger Cello illustrates how an organization can provide that service on its own infrastructure.

![An operator uses Cello to manage the infrastructure that hosts users’ blockchain networks](_images/cello.png)

Cello is an open-source platform for managing blockchain networks across several types of infrastructure.

> **Version note (May 16, 2026).** This section describes the architecture and historical use of Cello. Before deploying it, check the official repository and release notes for compatible Fabric versions, image names, commands, and port mappings. The examples span several releases.

The name refers to the strings of a cello, each representing a blockchain under management.

### Basic Architecture and Features

In January 2017, the IBM engineering team I led contributed Cello to Hyperledger. Written primarily in Python and JavaScript, Cello combines network deployment, runtime management, and data analysis.

![Cello user and operations dashboards call REST APIs for orchestration, logging, monitoring, and analytics. Backends include Docker, Swarm, and Kubernetes.](_images/cello_arch.png)

Cello supports the following operations.

* Manage the entire blockchain lifecycle, including creation, configuration, use, health checks, and deletion.
* Use various types of infrastructure as underlying resource pools, including bare-metal servers, virtual machines, and container clouds (Docker, Swarm, Kubernetes).
* Support multiple blockchain platforms and custom configurations, with a current focus on Hyperledger Fabric.
* Monitor and analyze the operational health of blockchain networks and smart contracts.
* Integrate third-party blockchain platforms, schedulers, monitoring systems, and driver agents through pluggable interfaces.

The example below uses a pool of Docker hosts.

### Preparing the Environment

This deployment uses a master node and several worker nodes.

The master creates and removes blockchain clusters on the workers. In the example configuration, it serves the web dashboard on port `8081` and the REST API on port `8080`. A worker can run several clusters on a Docker host or a Swarm cluster.

Each node can run on a Linux server or virtual machine, for example one running Ubuntu 22.04.

![An early Cello master controls Docker and Swarm workers](_images/cello_deployment_topo.png)

*The diagram shows an earlier configuration with the dashboard on port `8080` and the REST server on `80`. The container listing below uses `8081` and `8080`, respectively. The worker port `2375` in the diagram is for a legacy setup and must remain private.*

Size the master and workers for the expected load. As a starting point, the example allocates at least 8 CPUs, 16 GB of memory, and 100 GB of disk space to a worker hosting ten blockchain clusters.

### Downloading the Cello Source Code

Clone the Cello repository from GitHub and enter the project directory.

```sh
$ git clone https://github.com/hyperledger-cello/cello.git && cd cello
```

### Configuring Worker Nodes

#### Installing and Configuring Docker

Check the Docker documentation for a supported version of Docker Engine or Docker Desktop. Early Cello instructions specified Docker 1.12 or later, an obsolete baseline. Prefer a package repository or an enterprise mirror. The `get.docker.com` script shown here is intended for development and testing.

```sh
$ curl -fsSL https://get.docker.com -o get-docker.sh
$ sudo sh get-docker.sh --dry-run
```

For a local experiment, review the dry-run output before deciding whether to install. For a long-lived deployment, use Docker’s official apt or yum repository instructions. Access to a rootful Docker daemon effectively grants root access to the host. Keep unauthenticated port `2375` off public interfaces. Prefer a Docker context over SSH. If direct remote API access is necessary, require TLS authentication on port `2376` and restrict source addresses.

```sh
$ docker context create cello-worker --docker "host=ssh://cello@worker.example.com"
$ docker --context cello-worker ps
```

If a legacy Cello component accepts only a Daemon URL, configure the worker to listen only on its loopback address. Forward the port through an SSH tunnel or an internal network proxy to avoid listening on a public interface:

```sh
$ ssh -L 127.0.0.1:2375:127.0.0.1:2375 cello@worker.example.com
```

#### Downloading Docker Images

Early Cello releases used this command to download images for Fabric v1.0. Check the available image versions against the Fabric and Cello documentation before planning a new deployment.

```sh
$ cd scripts/worker_node_setup && bash download_images.sh
```

#### Configuring the Firewall

The example enables IPv4 forwarding on the worker host for container networking.

```sh
$ sysctl -w net.ipv4.ip_forward=1
```

Check the host’s `iptables` rules and allow only the Fabric service ports the deployment needs. The example uses ports in the range `7050–10000`. Keep unauthenticated Docker port `2375` private. For remote Docker API access on `2376`, require TLS authentication and restrict traffic to trusted sources.

### Configuring the Master Node

#### Preparing the Environment and Starting Services

With Docker Compose V2 installed, set the local storage path and start the services on the master.

```sh
$ export CELLO_STORAGE_PATH=$(pwd)/cello
$ make local
```

To build the Docker images locally, use the `docker` target.

```sh
$ make docker
```

The `start` target launches `cello-agent-docker`, `postgres`, `cello-api-engine`, and `cello-dashboard`.

```sh
$ make start
```

Check that the four containers are running and that the port mappings match the configuration. If a service fails to start, inspect its logs.

```sh
CONTAINER ID   IMAGE                            COMMAND                  CREATED         STATUS         PORTS                                                                                  NAMES
81e6459965ec   hyperledger/cello-agent-docker   "gunicorn server:app…"   4 seconds ago   Up 2 seconds   127.0.0.1:5001->5001/tcp                    cello.docker.agent
04367ab6bd5e   postgres:16.4                    "docker-entrypoint.s…"   4 seconds ago   Up 2 seconds   127.0.0.1:5432->5432/tcp                    cello-postgres
29b56a279893   hyperledger/cello-api-engine     "/bin/sh -c 'bash /e…"   4 seconds ago   Up 2 seconds   127.0.0.1:8080->8080/tcp                    cello-api-engine
a272a06d8280   hyperledger/cello-dashboard      "bash -c 'nginx -g '…"   4 seconds ago   Up 2 seconds   127.0.0.1:8081->8081/tcp                    cello-dashboard
```

#### Managing Platform Services

Run `make stop` to stop the services.

The `clean` target stops and removes the containers for this deployment.

```sh
$ make clean
```

The `help` target lists the available commands.

```sh
$ make help
```

### Managing Blockchains with Cello

The following screenshots show an earlier version of the Cello administration dashboard.

In the example deployment, the dashboard listens on `localhost:8081`. The example credentials `admin:pass` are for isolated local testing. Change them at first sign-in, before allowing access from a shared network.

![Cello system overview showing working hosts, active chains, and released chains](_images/cello_dashboard.png)

The navigation menu groups tasks by resource and status.

| Page |  Function |
| --- |  --- |
| Overview |  Shows the overall system status |
| System Status |  Displays selected statistics |
| Hosts |  Manages all hosts (worker nodes) |
| Active Chains |  Manages all chains in the resource pool |
| Inused Chains |  Manages chains currently assigned to users |
| Release History | Lists chains that users have released |

#### Hosts Page

The **Hosts** page lists worker nodes, their status, the number of chains on each host, and the host’s capacity. A gray background marks a host excluded from automatic assignment.

![Hosts page](_images/cello_dashboard_hosts.png)

Open a host’s Action drop-down menu to access the following options.

* Fillup: Start additional blockchains until the host reaches its limit.
* Clean: Remove all chains on the host that are not assigned to users.
* Config: Change host settings such as the name and maximum number of chains.
* Reset: Reset the host. This option is available only when no chains on the host are assigned to users.
* Delete: Remove the host from the resource pool.

Select **Add Host** and enter the host name, Docker daemon URL, capacity, and logging settings. The form also lets you enable automatic assignment and keep the host filled to capacity.

![Adding a host](_images/cello_dashboard_addhost.png)

#### Active Chains Page

The **Active Chains** page lists each chain’s name, type, status, health, size, and host. A gray background identifies chains already assigned to users.

![Active Chains page](_images/cello_dashboard_activechains.png)

Open a chain’s Actions drop-down menu to access the following options.

* Start: Start the chain if it is stopped.
* Stop: Stop a running chain.
* Restart: Restart the chain.
* Delete: Delete the chain.
* Release: Release an assigned chain. The system then deletes it.

If a host has spare capacity, select **Add Chain** and specify the name, host, chain size, and consensus plugin.

![Create a cluster form with fields for the host, chain size, and consensus plugin](_images/cello_dashboard_addcluster.png)

### Requesting a Chain from the User Dashboard

Users can log in to the User Dashboard to request and use chains.

![Login page](_images/cello_user_dashboard_login.png)

#### Chain List Page

The Chain List page shows all chains the user has requested.

![Chain List page](_images/cello_user_dashboard_chain_list.png)

#### Chain Details Page

The details view shows the block height, channel count, and number of chaincode installations and instantiations. It also lists recent blocks, transactions, and administrative actions.

![Chain Details page](_images/cello_user_dashboard_chain_info.png)

#### Smart Contract Templates

This page lists the smart contract code templates the user has uploaded and supports managing multiple versions.

![Smart Contract Template List page](_images/cello_user_dashboard_chain_code_template.png)

#### Template Details

The template details page shows information about a smart contract template, including lists of contract versions and deployments. Users can also deploy contracts from this page.

![Smart Contract Details page](_images/cello_user_dashboard_chain_code_template_info.png)

#### Invoking and Querying Contracts

Users can invoke and query deployed smart contracts on this page.

![Smart Contract Operations page](_images/cello_user_dashboard_chain_code_operate.png)

#### Contract Deployments

This page lists all smart contract deployments, including both successful and failed attempts.

![The Running page groups contract deployments by status, including instantiation in progress, completed deployments, and errors.](_images/cello_user_dashboard_chain_code_running.png)

### Extending Cello

Cello exposes management operations through a REST API on the master node, on port `8080` in this example. Applications can request or release chains and retrieve connection details, including service endpoints. The Cello documentation describes the available requests.

A service provider can use this API to build a custom interface or integrate network management with existing operational tools.
