## Installing a Client

This section explains how to install Geth, an Ethereum client written in Go. Geth is the most widely used Ethereum execution client.

*Note: Since the Merge in 2022, running a full Ethereum node requires both an execution client such as Geth and a consensus client such as Prysm or Lighthouse. Geth alone cannot sync with the network.*

### Quick Installation (Recommended)

#### macOS

Install with Homebrew:

```bash
brew tap ethereum/ethereum
brew install ethereum
```

#### Ubuntu

Add the PPA and install Geth. On Debian, build from source as described below.

```bash
sudo add-apt-repository -y ppa:ethereum/ethereum
sudo apt-get update
sudo apt-get install ethereum
```

#### Windows

Download the Windows installer from the [official Geth downloads page](https://geth.ethereum.org/downloads/).

#### Verify the Installation

```bash
geth version

# Sample output:
# Geth
# Version: 1.17.x-stable
# ...
```

### Building from Source

Build from source if you need the latest development version or want to modify the code.

#### 1. Install Go

Download and install Go 1.25 or later from the [official Go downloads page](https://go.dev/dl/). The exact requirement appears in the `go.mod` file of the source you are building.

```bash
# Verify the installation
go version
```

*Note: Go uses Go modules to manage dependencies. You do not need to configure GOPATH.*

#### 2. Clone and Build

```bash
git clone https://github.com/ethereum/go-ethereum.git
cd go-ethereum
make geth
```

After the build finishes, the executable is available at `build/bin/geth`.

```bash
./build/bin/geth version
```

### Running a Node

A node must run both Geth and a consensus client. The two authenticate each other with the same JWT secret file.

Basic commands for starting Geth:

```bash
# Connect to mainnet (requires a consensus client)
geth --http --http.api eth,net --authrpc.addr localhost --authrpc.port 8551 --authrpc.vhosts localhost --authrpc.jwtsecret /path/to/jwtsecret

# Connect to the Sepolia testnet
geth --sepolia --http --http.api eth,net --authrpc.addr localhost --authrpc.port 8551 --authrpc.vhosts localhost --authrpc.jwtsecret /path/to/jwtsecret
```

For more configuration and synchronization options, see the [official Geth documentation](https://geth.ethereum.org/docs/).
