## Tools and Resources

### Clients and Development Libraries

Independent teams have implemented Ethereum clients in several languages, all supporting the standard JSON-RPC protocol. Since the Merge, a mainnet node runs both an execution client and a consensus client.

**Execution clients:**
*   [Geth (go-ethereum)](https://github.com/ethereum/go-ethereum): Written in Go. The most widely used client.
*   [Nethermind](https://github.com/NethermindEth/nethermind): Written in C#.
*   [Besu](https://github.com/besu-eth/besu): Written in Java. An LF Decentralized Trust (formerly Hyperledger) project that also supports permissioned chains.
*   [Erigon](https://github.com/erigontech/erigon): Written in Go, with a focus on storage efficiency and synchronization speed.
*   [Reth](https://github.com/paradigmxyz/reth): Written in Rust, with a modular design.

**Consensus clients:**
*   [Prysm](https://github.com/OffchainLabs/prysm): Written in Go.
*   [Lighthouse](https://github.com/sigp/lighthouse): Written in Rust.
*   [Teku](https://github.com/Consensys-Incorporated/teku): Written in Java.

**Development libraries:**
*   [ethers.js](https://docs.ethers.org/v6/): A lightweight JavaScript/TypeScript library. Version 6 uses native `bigint` values for large integers.
*   [web3.js](https://github.com/web3/web3.js): An early JavaScript library. Its repository was archived in March 2025, and it now appears only in older projects.
*   [viem](https://github.com/wevm/viem): A newer TypeScript library that emphasizes type safety and performance.

### Ethereum Wallets

Ethereum wallets let users manage accounts, sign transactions, and interact with decentralized applications.

*   [MetaMask](https://metamask.io/): A widely used browser extension that supports Ethereum and other EVM-compatible networks.
*   [Rabby Wallet](https://rabby.io/): A wallet for DeFi users that simulates transactions and checks for risks.
*   [Frame](https://github.com/floating/frame): A desktop wallet. Its repository was archived in October 2026, so new users should choose another wallet.

### Development Frameworks and IDEs

*   [Hardhat](https://hardhat.org/): A widely used Ethereum development environment with built-in simulated networks, tests in TypeScript or Solidity, and plugin support.
*   [Foundry](https://getfoundry.sh/): A development framework written in Rust that includes Forge, Cast, Anvil, and Chisel. It compiles and tests quickly and is well suited to writing tests and scripts directly in Solidity.
*   [Remix](https://remix.ethereum.org): A browser-based IDE that requires no installation. It works well for prototyping and teaching.
*   [Ganache](https://archive.trufflesuite.com/ganache/): Discontinued along with Truffle. Its code and documentation remain available only as archives. For new projects, use Hardhat or Foundry’s Anvil.

### Local Test Chains

*   [Hardhat simulated networks](https://hardhat.org/docs/guides/hardhat-node): Run `npx hardhat node` to start a standalone local node with a JSON-RPC endpoint that works with Hardhat tests and scripts.
*   [Anvil](https://www.getfoundry.sh/anvil): Foundry’s local Ethereum node. It can fork mainnet state for testing and works with Forge and Cast.

### Online Resources

*   [Etherscan](https://etherscan.io/): A widely used block explorer for viewing on-chain transactions, contract code, and account state.
*   [DefiLlama](https://defillama.com/): A DeFi data platform that tracks total value locked (TVL) by protocol and by chain.
*   [Dune](https://dune.com/): A platform for querying on-chain data with SQL and building dashboards. The community shares a large collection of dashboards.
