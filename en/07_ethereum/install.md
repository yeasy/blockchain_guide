## Installing a Client

This section explains how to install Geth, an Ethereum client written in Go. Geth is one of the most widely used Ethereum execution clients.

*Note: Since the Merge in 2022, running a full Ethereum node requires both an execution client such as Geth and a consensus client such as Prysm or Lighthouse. Geth alone cannot sync with the network.*

## Quick Installation (Recommended)

### macOS

Install with Homebrew:

```bash
brew tap ethereum/ethereum
brew install ethereum
```

### Ubuntu/Debian

The following PPA commands apply to Ubuntu and Ubuntu-based distributions. On Debian, use the source build described below.

```bash
sudo add-apt-repository -y ppa:ethereum/ethereum
sudo apt-get update
sudo apt-get install ethereum
```

### Windows

Download the Windows installer from the [official Geth downloads page](https://geth.ethereum.org/downloads/).

### Verify the Installation

```bash
geth version

# Sample output:
# Geth
# Version: 1.17.x-stable
# ...
```

## Building from Source

Build from source if you need the latest development version or want to customize Geth.

### 1. Install Go

Download and install Go 1.25 or later from the [official Go downloads page](https://go.dev/dl/). The `go.mod` file on the `master` branch specifies go 1.25.0, and Go 1.24 has reached the end of support. When building an older stable branch, use the Go version specified in that branch’s `go.mod` file.

```bash

# Verify the installation
go version
```

*Note: Modern versions of Go use Go modules to manage dependencies. You do not need to configure GOPATH.*

### 2. Clone and Build

```bash
git clone https://github.com/ethereum/go-ethereum.git
cd go-ethereum
make geth
```

After the build finishes, the executable is available at `build/bin/geth`.

```bash
./build/bin/geth version
```

## Running a Node

Since the Merge, the execution and consensus layers must work together. For production or long-running nodes, configure both Geth and a consensus client to share the same JWT secret. Node deployment tools can also simplify setting up the two clients.

Basic commands for starting Geth:

```bash

# Connect to mainnet (requires a consensus client)
geth --http --http.api eth,net --authrpc.addr localhost --authrpc.port 8551 --authrpc.vhosts localhost --authrpc.jwtsecret /path/to/jwtsecret

# Connect to the Sepolia testnet
geth --sepolia --http --http.api eth,net --authrpc.addr localhost --authrpc.port 8551 --authrpc.vhosts localhost --authrpc.jwtsecret /path/to/jwtsecret
```

For more configuration and synchronization options, see the [official Geth documentation](https://geth.ethereum.org/docs/).
