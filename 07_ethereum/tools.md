## 相关工具

### 客户端和开发库

以太坊客户端由多个团队分别用不同语言实现，都支持标准的 JSON-RPC 协议。合并后，主网节点由执行层客户端（Execution Client）和共识层客户端（Consensus Client）共同组成。

**执行层客户端（Execution Client）：**
*   [Geth (go-ethereum)](https://github.com/ethereum/go-ethereum)：Go 语言实现，使用最广泛；
*   [Nethermind](https://github.com/NethermindEth/nethermind)：C# 语言实现；
*   [Besu](https://github.com/besu-eth/besu)：Java 语言实现，LF Decentralized Trust（原 Hyperledger）项目之一，也可用于许可链；
*   [Erigon](https://github.com/erigontech/erigon)：Go 语言实现，注重存储效率和同步速度；
*   [Reth](https://github.com/paradigmxyz/reth)：Rust 语言实现，采用模块化设计。

**共识层客户端（Consensus Client）：**
*   [Prysm](https://github.com/OffchainLabs/prysm)：Go 语言实现；
*   [Lighthouse](https://github.com/sigp/lighthouse)：Rust 语言实现；
*   [Teku](https://github.com/Consensys-Incorporated/teku)：Java 语言实现。

**开发库：**
*   [ethers.js](https://docs.ethers.org/v6/)：轻量的 JavaScript/TypeScript 库，v6 用原生 `bigint` 表示大整数；
*   [web3.js](https://github.com/web3/web3.js)：早期的 JavaScript 库，仓库已于 2025 年 3 月归档，仅见于旧项目；
*   [viem](https://github.com/wevm/viem)：较新的 TypeScript 库，注重类型安全和性能。

### 以太坊钱包

钱包用于管理账户、签名交易，并与去中心化应用交互。

*   [MetaMask](https://metamask.io/)：使用广泛的浏览器插件钱包，支持以太坊和其他 EVM 兼容链。
*   [Rabby Wallet](https://rabby.io/)：面向 DeFi 用户，签名前可模拟交易并提示风险。
*   [Frame](https://github.com/floating/frame)：桌面钱包，仓库已于 2026 年 10 月归档，新用户不宜选用。

### 开发框架与 IDE

*   [Hardhat](https://hardhat.org/)：主流的以太坊开发环境，内置模拟网络，支持用 TypeScript 和 Solidity 编写测试，可通过插件扩展。
*   [Foundry](https://getfoundry.sh/)：用 Rust 编写的开发框架，包含 Forge、Cast、Anvil 和 Chisel，编译和测试速度快，适合直接用 Solidity 编写测试和脚本。
*   [Remix](https://remix.ethereum.org)：基于浏览器的 IDE，无需安装，适合原型开发和教学。
*   [Ganache](https://archive.trufflesuite.com/ganache/)：与 Truffle 一起停止维护，代码和文档仅作归档；新项目可改用 Hardhat 或 Foundry Anvil。

### 本地测试链

*   [Hardhat 模拟网络](https://hardhat.org/docs/guides/hardhat-node)：运行 `npx hardhat node` 即可启动独立的本地节点并提供 JSON-RPC 接口，便于与 Hardhat 的测试和脚本配合。
*   [Anvil](https://www.getfoundry.sh/anvil)：Foundry 提供的本地节点，可从主网分叉（fork）状态进行测试，便于与 Forge、Cast 配合。

### 网站资源

*   [Etherscan](https://etherscan.io/)：使用广泛的区块浏览器，可查看链上交易、合约代码和账户状态。
*   [DefiLlama](https://defillama.com/)：DeFi 数据平台，可查看各协议和各条链的总锁仓价值（TVL）。
*   [Dune](https://dune.com/)：链上数据分析平台，可用 SQL 查询数据并制作看板，社区也共享了大量看板。
