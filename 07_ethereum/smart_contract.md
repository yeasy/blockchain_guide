## 使用智能合约

本节用 Hardhat 的本地模拟网络演示合约的编写、编译、部署和调用，完成后可以方便地切换到 Sepolia 等测试网。“合并”之后，Geth 需要配合共识层客户端才能运行，旧教程中用 Geth 控制台挖矿并部署合约的流程已不适用。

### 初始化项目

先安装 Node.js 22.13.0 或更高版本，然后用本例所需的 Viem 模板创建 Hardhat 3 项目。

```bash
mkdir hardhat-example
cd hardhat-example
npx hardhat@3 --init --template node-test-runner-viem
npx hardhat test
```

生成的项目包含 `contracts/`、`test/`、`ignition/modules/` 目录和 `hardhat.config.ts` 等文件。

### 创建合约

新建 `contracts/TestContract.sol`。

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

contract TestContract {
    function multiply(uint256 a) public pure returns (uint256) {
        return a * 7;
    }
}
```

编译合约。

```bash
npx hardhat compile
```

Hardhat 会根据项目配置下载并调用相应版本的 Solidity 编译器，生成字节码和 ABI。

### 本地部署

使用 Hardhat Ignition 描述部署过程。新建 `ignition/modules/TestContract.ts`。

```typescript
import { buildModule } from "@nomicfoundation/hardhat-ignition/modules";

export default buildModule("TestContractModule", (m) => {
  const testContract = m.contract("TestContract");

  return { testContract };
});
```

在临时的模拟网络中验证部署：

```bash
npx hardhat ignition deploy ignition/modules/TestContract.ts
```

如需持续运行的本地 JSON-RPC 节点，先在一个终端启动：

```bash
npx hardhat node
```

再在另一个终端部署到该节点：

```bash
npx hardhat ignition deploy ignition/modules/TestContract.ts --network localhost
```

输出中会给出合约地址。切换到 Sepolia 等测试网时，应在 `hardhat.config.ts` 中配置 RPC URL 和部署账户，并把私钥放在环境变量或 Hardhat 配置变量中，不要写入代码仓库。

### 调用合约

调试时可以用 Hardhat 控制台在模拟网络中部署并调用合约。

```bash
npx hardhat console
```

```javascript
> const { viem } = await network.create()
> const c = await viem.deployContract("TestContract")
> await c.read.multiply([10n])
70n
```

合约部署到本地节点或测试网后，前端、脚本或命令行工具都可以通过合约地址和 ABI 调用它。例如使用 Foundry 的 `cast`：

```bash
cast call <CONTRACT_ADDRESS> "multiply(uint256)(uint256)" 10 --rpc-url http://127.0.0.1:8545
```

### 使用 Geth 私有网络的场景

如需测试多节点之间执行层与共识层的行为，可按 Geth 官方文档[用 Kurtosis 搭建私有网络](https://geth.ethereum.org/docs/fundamentals/kurtosis)。Geth 私有网络需要同时启动执行客户端和共识客户端，旧教程中的挖矿或单客户端 PoA 方案已不适用。
