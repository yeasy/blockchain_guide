## Installing Fabric

This section explains how to install the Hyperledger Fabric binaries, images, and official samples. You can start directly with [the Compose exercise in this book](start_docker.md), which includes demo identities and runs Fabric tools inside containers.

Hyperledger Fabric provides the `install-fabric.sh` script to download Docker images, binaries (`peer`, `orderer`, `configtxgen`, `osnadmin`, and others), and sample code (`fabric-samples`) as needed.

## Prerequisites

### 1. Operating System

Linux (Ubuntu/CentOS), macOS, or Windows (via WSL2).

### 2. Install Git and curl

Make sure `git` and `curl` are installed on your system.
```bash
sudo apt-get install git curl
```

### 3. Install Docker

For the container-based setup, install Docker and Compose.
*   **Docker**. Use version 24.0 or later and keep security patches current.
*   **Docker Compose**: Install Docker Desktop (which includes Docker Compose) or the separate Docker Compose plugin.

## Installing with the Official Script (Recommended)

The official `install-fabric.sh` script downloads the components you select.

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

By default, the official script installs the Fabric and Fabric CA versions specified in the script. The default CA version may not be the latest patch release. To pin versions, specify them explicitly. For example, to install Fabric v2.5.16 and Fabric CA v1.5.24, run:

```bash
./install-fabric.sh --fabric-version 2.5.16 --ca-version 1.5.24 docker binary samples
```

The script performs the following steps:
1.  Clones the `fabric-samples` repository.
2.  Downloads Fabric binaries (`peer`, `orderer`, `configtxgen`, and others) to `fabric-samples/bin`.
3.  Downloads the specified version of the Hyperledger Fabric Docker images.
4.  Downloads the Fabric CA client and server binaries to `fabric-samples/bin`.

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

Build from source to develop Fabric or test changes between releases. Fabric 3.x is generally available.

### 1. Install Go

Install a Go version listed as tested in the release notes for your target Fabric version. For example, the `go.mod` files for Fabric v2.5.16 and v3.1.5 both specify Go 1.26.4.

### 2. Get the Source Code

```bash
git clone https://github.com/hyperledger/fabric.git
cd fabric
```

### 3. Build the Components

Use `make` to build the components. The resulting binaries are in `build/bin`.

```bash

# Build all components
make all

# Or build individual components
make peer
make orderer
make configtxgen
```

### 4. Install the Binaries

Move the binaries to a directory on `PATH` or add `build/bin` to `PATH`.
