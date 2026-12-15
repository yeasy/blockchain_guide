## Tools and Resources

### Clients and Development Libraries

The Ethereum community provides clients written in several languages that support the standard JSON-RPC protocol. Since the Merge, a mainnet node typically runs both an execution client and a consensus client.

**Execution clients:**
*   [Geth (go-ethereum)](https://github.com/ethereum/go-ethereum): Written in Go. The most widely used client.
*   [Nethermind](https://github.com/NethermindEth/nethermind): A high-performance client written in C#.
*   [Besu](https://github.com/besu-eth/besu): Written in Java. An LF Decentralized Trust (formerly Hyperledger) project suited to enterprise applications.
*   [Erigon](https://github.com/erigontech/erigon): Written in Go, with a focus on storage efficiency and synchronization speed.

**Consensus clients:**
*   [Prysm](https://github.com/OffchainLabs/prysm): Written in Go.
*   [Lighthouse](https://github.com/sigp/lighthouse): Written in Rust.
*   [Teku](https://github.com/Consensys-Incorporated/teku): Written in Java.

**Development libraries:**
*   [ethers.js](https://docs.ethers.org/v6/): A lightweight, full-featured JavaScript/TypeScript library. The current v6 API uses modern interfaces such as `bigint` and `ethers.parseEther()`.
*   [web3.js](https://github.com/web3/web3.js): A long-established JavaScript library common in legacy projects.
*   [viem](https://github.com/wevm/viem): A newer TypeScript library focused on performance.

### Ethereum Wallets

Ethereum wallets let users manage accounts, sign transactions, and interact with decentralized applications.

*   [MetaMask](https://metamask.io/): A widely used browser extension that supports Ethereum and other EVM-compatible networks.
*   [Rabby Wallet](https://rabby.io/): A wallet for DeFi users that simulates transactions and checks for risks.
*   [Frame](https://frame.sh/): A desktop wallet focused on privacy and a native macOS experience.

### Development Frameworks and IDEs

The Ethereum development toolchain has changed considerably.

*   [Hardhat](https://hardhat.org/): A widely used Ethereum development environment with support for TypeScript, Solidity tests, Hardhat Network, local debugging, and an ecosystem of plugins.
*   [Foundry](https://getfoundry.sh/): A high-performance development framework written in Rust. It includes Forge, Cast, Anvil, and Chisel and is well suited to writing tests directly in Solidity and scripting workflows.
*   [Remix](https://remix.ethereum.org): A browser-based IDE that requires no installation. It works well for rapid prototyping and teaching.
*   [Ganache](https://archive.trufflesuite.com/ganache/): Truffle and Ganache have been discontinued. Their code and documentation remain available in archives. For new projects, prefer Hardhat Network or Foundry’s Anvil.

### Local Test Chains

*   [Hardhat Network](https://hardhat.org/docs/guides/hardhat-node): Hardhat’s built-in local development chain. Run `npx hardhat node` to expose a JSON-RPC endpoint. It integrates well with Hardhat tests, debugging, forking, and scripts.
*   [Anvil](https://getfoundry.sh/anvil/overview): Foundry’s fast local Ethereum node. It works well as a standalone local chain, for testing on forks, and with Forge and Cast.

### Online Resources

*   [Etherscan](https://etherscan.io/): The leading block explorer for viewing all on-chain transactions, contract code, and account state.
*   [DefiLlama](https://defillama.com/): The most comprehensive platform for tracking DeFi TVL and analyzing DeFi data.
*   [Dune Analytics](https://dune.com/): A powerful platform for visualizing and analyzing on-chain data, with an extensive collection of community-contributed dashboards.
