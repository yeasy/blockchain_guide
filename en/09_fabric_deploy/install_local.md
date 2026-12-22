## Installing Fabric

This section explains how to install the Hyperledger Fabric binaries, images, and official samples. You can start directly with [the Compose exercise in this book](start_docker.md), which includes demo identities and runs Fabric tools inside containers.

Hyperledger Fabric provides the `install-fabric.sh` script to download Docker images, binaries (`peer`, `orderer`, `configtxgen`, `osnadmin`, and others), and sample code (`fabric-samples`) as needed.

## Prerequisites

### 1. Operating System

Linux, macOS, or Windows (via WSL2).

### 2. Install Git and curl

Make sure `git` and `curl` are installed on your system. On Ubuntu, for example:

```bash
sudo apt-get install git curl
```

### 3. Install Docker

You need Docker and Docker Compose to download the images and run the test network. For installation steps and version requirements, see [Configuring Containers](install_docker.md).

## Installing with the Official Script (Recommended)

### Step 1: Create a Working Directory

```bash
mkdir -p $HOME/hyperledger
cd $HOME/hyperledger
```

### Step 2: Run the Installation Script

The following commands download the script from the official repository and then run the installation. In production or controlled environments, review the script before running it. Avoid shortened URLs and do not pipe remote scripts directly to Bash.

```bash
curl -sSLO https://raw.githubusercontent.com/hyperledger/fabric/main/scripts/install-fabric.sh
chmod +x install-fabric.sh
./install-fabric.sh docker binary samples
```

By default, the official script installs the Fabric and Fabric CA versions specified in the script. The default CA version may not be the latest patch release. To pin versions, specify them explicitly. For example, to install Fabric v2.5.17 and Fabric CA v1.5.24, run:

```bash
./install-fabric.sh --fabric-version 2.5.17 --ca-version 1.5.24 docker binary samples
```

The script performs the following steps:
1.  Clones the `fabric-samples` repository. If there is no tag matching the Fabric version, it uses the main branch.
2.  Downloads the Fabric binaries (`peer`, `orderer`, `configtxgen`, and others) to `fabric-samples/bin` and the default configuration files to `fabric-samples/config`.
3.  Downloads the Fabric CA client and server binaries to `fabric-samples/bin`.
4.  Pulls the `fabric-peer`, `fabric-orderer`, `fabric-ccenv`, `fabric-baseos`, and `fabric-ca` images. It does not pull `fabric-tools`.

### Step 3: Configure Environment Variables

Add the directory containing the downloaded binaries to `PATH`.

```bash
export PATH=$HOME/hyperledger/fabric-samples/bin:$PATH
```

Verify the installation:

```bash
peer version
```

## Building and Installing from Source (Advanced)

Build from source to develop Fabric or test unreleased changes.

### 1. Install Go

Install the Go version specified in the `go.mod` file of your target release. Fabric v2.5.17, for example, specifies Go 1.27.5, and v3.1.5 specifies Go 1.26.4.

### 2. Get the Source Code

```bash
git clone https://github.com/hyperledger/fabric.git
cd fabric
git checkout v2.5.17
```

If you do not check out a tag, you will build the development version from the main branch.

### 3. Build the Components

Use `make` to build the binaries. The results are in `build/bin`.

```bash
# Build all binaries
make native

# Or build individual binaries
make peer
make orderer
make configtxgen
```

In v2.5.17, `make all` also builds the Docker images and runs code checks, unit tests, and integration tests. You do not need it if you want only the binaries.

### 4. Install the Binaries

Move the binaries to a directory on `PATH` or add `build/bin` to `PATH`.
