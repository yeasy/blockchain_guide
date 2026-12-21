## 智能合约开发实验指南

本章在本地测试链上完成智能合约的开发、部署和交互，无需真实的以太币。实验 5 末尾另设公开测试网选做步骤，需要联网并准备测试代币。

### 实验 0：搭建开发环境

#### 0.1 使用 Remix IDE（无需本地安装）

在浏览器中打开 [Remix IDE](https://remix.ethereum.org) 即可开始，无需安装。

**优点**：
- 无需安装，打开浏览器即可
- 内置编译器和调试器
- 支持直接连接本地区块链和测试网

**创建第一个合约**：

1. 打开 Remix IDE
2. 在左侧文件面板中，点击 “+” 创建新文件
3. 命名为 `HelloWorld.sol`
4. 输入以下代码：

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract HelloWorld {
    string public message = "Hello, Blockchain!";

    function updateMessage(string memory newMessage) public {
        message = newMessage;
    }

    function getMessage() public view returns (string memory) {
        return message;
    }
}
```

5. 点击左侧 “Solidity Compiler” 图标（看起来像一个积木）
6. 选择编译器版本 `0.8.0` 或以上
7. 点击 “Compile HelloWorld.sol”
8. 编译成功后，打开 [Deploy & Run](https://remix-ide.readthedocs.io/en/latest/run.html)，在环境列表中选择 **Remix VM**，选中合约 `HelloWorld`，点击 **Deploy**。这一步只在浏览器内运行。
9. 展开已部署的合约实例，点击 `getMessage`，应返回 `Hello, Blockchain!`。
10. 在 `updateMessage` 旁输入 `"Hello, Remix!"`，点击该按钮。交易完成后再次点击 `getMessage`，应返回 `Hello, Remix!`。

浏览器实验到此结束。后续实验使用本地的 Hardhat 环境。

#### 0.2 Hardhat 本地开发环境搭建

Hardhat 是以太坊开发的主流框架，提供测试、调试、部署和本地链模拟能力。本实验使用 Hardhat 3 的 TypeScript + Mocha + ethers.js 工具链。

先运行 `node --version`。根据 [Hardhat 的 Node.js 支持说明](https://hardhat.org/docs/reference/nodejs-support)，Hardhat 3 支持 Node.js 22.13.0 起的 22.x，以及后续仍受维护的偶数主版本。

**安装步骤**：

```bash
# 创建项目目录
mkdir ethereum-learning
cd ethereum-learning

# 在空目录中用 Hardhat 3 初始化项目
npx hardhat@3 --init --template mocha-ethers
```

**项目结构**：

```text
ethereum-learning/
├── contracts/
│   ├── Counter.sol           # 示例合约
│   └── Counter.t.sol         # Solidity 测试（可选）
├── ignition/
│   └── modules/
│       └── Counter.ts        # Hardhat Ignition 部署模块
├── test/
│   └── Counter.ts            # TypeScript 测试文件
├── scripts/
│   └── send-op-tx.ts         # 模板自带的示例脚本
├── hardhat.config.ts         # Hardhat 配置
└── package.json
```

#### 0.3 验证环境

```bash

# 编译合约
npx hardhat compile

# 运行测试
npx hardhat test
```

如果以上命令都成功执行，恭喜！开发环境已搭建完成。

### 实验 1：部署和调用简单合约

**目标**：理解合约的基本结构、部署过程和状态查询。

**合约代码** (`contracts/SimpleStorage.sol`)：

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract SimpleStorage {
    // 状态变量：永久存储在区块链上
    uint256 public storedValue;

    // 事件：用于链外应用监听
    event ValueChanged(uint256 indexed newValue, address indexed changer);

    // 函数：修改状态（花费 Gas）
    function setValue(uint256 newValue) public {
        storedValue = newValue;
        emit ValueChanged(newValue, msg.sender);
    }

    // 函数：查询状态（不花费 Gas）
    function getValue() public view returns (uint256) {
        return storedValue;
    }

    // 函数：计算但不修改状态
    function add(uint256 a, uint256 b) public pure returns (uint256) {
        return a + b;
    }
}
```

**编写测试** (`test/SimpleStorage.test.ts`)：

```typescript
import { expect } from "chai";
import { network } from "hardhat";

describe("SimpleStorage", function () {
    let ethers: any;
    let storage: any;
    let owner: any;

    // 在每个测试前执行
    beforeEach(async function () {
        ({ ethers } = await network.create());
        [owner] = await ethers.getSigners();
        storage = await ethers.deployContract("SimpleStorage");
        await storage.waitForDeployment();
    });

    describe("初始状态", function () {
        it("初始值应该为 0", async function () {
            expect(await storage.getValue()).to.equal(0n);
        });

        it("storedValue 应该可以直接访问", async function () {
            expect(await storage.storedValue()).to.equal(0n);
        });
    });

    describe("setValue 函数", function () {
        it("应该能够设置新值", async function () {
            await storage.setValue(42);
            expect(await storage.getValue()).to.equal(42n);
        });

        it("应该发出 ValueChanged 事件", async function () {
            // 监听事件
            await expect(storage.setValue(100))
                .to.emit(storage, "ValueChanged")
                .withArgs(100n, owner.address);
        });

        it("每次设置都应该覆盖旧值", async function () {
            await storage.setValue(10);
            expect(await storage.getValue()).to.equal(10n);

            await storage.setValue(20);
            expect(await storage.getValue()).to.equal(20n);
        });
    });

    describe("add 函数", function () {
        it("应该正确相加", async function () {
            expect(await storage.add(5, 3)).to.equal(8n);
        });

        it("应该处理大数字", async function () {
            const big = 10n ** 18n;
            expect(await storage.add(big, big)).to.equal(big * 2n);
        });
    });

    describe("Gas 消耗分析", function () {
        it("setValue 是一个状态修改交易", async function () {
            const tx = await storage.setValue(50);
            const receipt = await tx.wait();
            if (receipt === null) throw new Error("交易未确认");
            console.log("setValue Gas 消耗:", receipt.gasUsed.toString());
            expect(receipt.gasUsed > 0n).to.equal(true);
        });

        it("getValue 是一个只读调用", async function () {
            // 不会消耗任何 Gas
            const result = await storage.getValue();
            expect(result).to.equal(0n);
        });
    });
});
```

**运行测试**：

```bash
npx hardhat test test/SimpleStorage.test.ts
```

**预期输出**：

```text
SimpleStorage
  初始状态
    ✓ 初始值应该为 0
    ✓ storedValue 应该可以直接访问
  setValue 函数
    ✓ 应该能够设置新值
    ✓ 应该发出 ValueChanged 事件
    ✓ 每次设置都应该覆盖旧值
  add 函数
    ✓ 应该正确相加
    ✓ 应该处理大数字
  Gas 消耗分析
    setValue Gas 消耗: <本次回执的 gasUsed>
    ✓ setValue 是一个状态修改交易
    ✓ getValue 是一个只读调用

9 passing
```

### 实验 2：代币合约（ERC-20）

**目标**：理解标准合约接口、代币的基本操作（转账、授权）。

实际项目应优先使用 OpenZeppelin Contracts v5 的 `ERC20` 实现，而不是从零手写完整标准。v5 示例通常从 `@openzeppelin/contracts/token/ERC20/ERC20.sol` 导入，在派生合约中定义供应机制，例如：

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {ERC20} from "@openzeppelin/contracts/token/ERC20/ERC20.sol";

contract MyToken is ERC20 {
    constructor(uint256 initialSupply) ERC20("Simple Token", "STK") {
        _mint(msg.sender, initialSupply * 10 ** decimals());
    }
}
```

下面的 `SimpleToken` 是教学用最小实现，用来展示 ERC-20 的核心状态和事件；生产代码不要直接复用。

**合约代码** (`contracts/SimpleToken.sol`)：

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract SimpleToken {
    string public name = "Simple Token";
    string public symbol = "STK";
    uint8 public decimals = 18;
    uint256 public totalSupply;

    // 账户余额
    mapping(address => uint256) public balanceOf;

    // 授权额度: owner => spender => amount
    mapping(address => mapping(address => uint256)) public allowance;

    // 事件
    event Transfer(address indexed from, address indexed to, uint256 value);
    event Approval(address indexed owner, address indexed spender, uint256 value);

    // 构造函数：初始化代币供应
    constructor(uint256 initialSupply) {
        totalSupply = initialSupply * 10 ** uint256(decimals);
        balanceOf[msg.sender] = totalSupply;
    }

    // 转账函数
    function transfer(address to, uint256 value) public returns (bool) {
        require(to != address(0), "Invalid address");
        require(balanceOf[msg.sender] >= value, "Insufficient balance");

        balanceOf[msg.sender] -= value;
        balanceOf[to] += value;

        emit Transfer(msg.sender, to, value);
        return true;
    }

    // 授权函数：允许 spender 花费你的代币
    function approve(address spender, uint256 value) public returns (bool) {
        allowance[msg.sender][spender] = value;
        emit Approval(msg.sender, spender, value);
        return true;
    }

    // 代理转账：spender 转账 owner 的代币
    function transferFrom(address from, address to, uint256 value) public returns (bool) {
        require(from != address(0), "Invalid address");
        require(to != address(0), "Invalid address");
        require(balanceOf[from] >= value, "Insufficient balance");
        require(allowance[from][msg.sender] >= value, "Insufficient allowance");

        balanceOf[from] -= value;
        balanceOf[to] += value;
        allowance[from][msg.sender] -= value;

        emit Transfer(from, to, value);
        return true;
    }
}
```

**测试代码** (`test/SimpleToken.test.ts`)：

```typescript
import { expect } from "chai";
import { network } from "hardhat";

describe("SimpleToken", function () {
    let ethers: any;
    let token: any;
    let owner: any, alice: any, bob: any;

    beforeEach(async function () {
        ({ ethers } = await network.create());
        [owner, alice, bob] = await ethers.getSigners();

        token = await ethers.deployContract("SimpleToken", [1000]); // 初始供应 1000 tokens
        await token.waitForDeployment();
    });

    describe("初始化", function () {
        it("应该有正确的总供应", async function () {
            const expected = ethers.parseEther("1000");
            expect(await token.totalSupply()).to.equal(expected);
        });

        it("拥有者应该获得所有初始代币", async function () {
            const balance = await token.balanceOf(owner.address);
            expect(balance).to.equal(await token.totalSupply());
        });
    });

    describe("转账", function () {
        it("应该能够转账代币", async function () {
            const amount = ethers.parseEther("100");
            await token.transfer(alice.address, amount);

            expect(await token.balanceOf(alice.address)).to.equal(amount);
            expect(await token.balanceOf(owner.address)).to.equal(
                ethers.parseEther("900")
            );
        });

        it("应该发出 Transfer 事件", async function () {
            const amount = ethers.parseEther("50");
            await expect(token.transfer(bob.address, amount))
                .to.emit(token, "Transfer")
                .withArgs(owner.address, bob.address, amount);
        });

        it("不应该允许转账超过余额", async function () {
            const tooMuch = ethers.parseEther("2000");
            await expect(
                token.transfer(alice.address, tooMuch)
            ).to.be.revertedWith("Insufficient balance");
        });
    });

    describe("授权和代理转账", function () {
        it("应该能够授权", async function () {
            const amount = ethers.parseEther("100");
            await token.approve(alice.address, amount);

            expect(await token.allowance(owner.address, alice.address)).to.equal(amount);
        });

        it("应该能够进行代理转账", async function () {
            const amount = ethers.parseEther("100");

            // owner 授权 alice 花费 100 tokens
            await token.approve(alice.address, amount);

            // alice 代表 owner 转账给 bob
            await token.connect(alice).transferFrom(owner.address, bob.address, amount);

            expect(await token.balanceOf(bob.address)).to.equal(amount);
            expect(await token.allowance(owner.address, alice.address)).to.equal(0n);
        });

        it("不应该允许转账超过授权额度", async function () {
            const approved = ethers.parseEther("50");
            const attempted = ethers.parseEther("100");

            await token.approve(alice.address, approved);

            await expect(
                token.connect(alice).transferFrom(owner.address, bob.address, attempted)
            ).to.be.revertedWith("Insufficient allowance");
        });
    });
});
```

**运行测试**：

```bash
npx hardhat test test/SimpleToken.test.ts
```

### 实验 3：使用 Hardhat Network 或 Anvil 搭建本地测试网

Ganache 及其旧 CLI 已经 sunset，不再作为新项目的默认本地链。新项目优先使用 Hardhat Network；如果需要独立的高性能本地节点，可使用 Foundry Anvil。

**Hardhat Network（推荐默认选择）**：

```bash
# 在终端 1 的项目根目录启动本地 JSON-RPC 节点
npx hardhat node
```

保持这个终端运行。实验 4、5 都在终端 2 的同一项目目录中操作，使用节点预置的测试账户和余额。`--network localhost` 让两个脚本连接同一个 [Hardhat 本地节点](https://hardhat.org/docs/guides/hardhat-node)；如果重启节点，需要重新部署合约再交互。

Hardhat Network 的特点：
- 默认提供 20 个测试账户，每个账户有充足测试 ETH
- 和 Hardhat 测试、调试、stack trace、console.log 深度集成
- 支持主网 fork、快照、时间调整等测试辅助能力

**Foundry Anvil（可选的独立本地节点）**：

```bash
# 安装 Foundry 后，启动 Anvil
anvil
```

若选择 Anvil，请用它代替本节的 Hardhat 节点，两者默认都监听 8545 端口。需要从远程链状态开始实验时，再给 Anvil 传入 `--fork-url` 与自己的 RPC 地址。

Anvil 的特点：
- 启动快，适合和 Foundry/Forge/Cast 一起使用
- 默认提供 10 个测试账户，每个账户有 10000 ETH
- 默认 RPC 地址通常为 `http://127.0.0.1:8545`
- 支持 fork、固定区块、自动出块和间隔出块

保持 Anvil 运行，终端 2 可以直接执行实验 4、5 的 `--network localhost` 命令，无需改动模板里的编译器配置。

### 实验 4：在本地节点部署合约

确认实验 3 的本地节点保持运行。在终端 2 进入包含 `hardhat.config.ts` 的项目根目录，使用实验 1 的 `contracts/SimpleStorage.sol`。

**部署脚本** (`scripts/deploy.ts`)：

```typescript
import fs from "node:fs";
import { network } from "hardhat";

console.log("部署开始...");

const { ethers } = await network.create();

// 部署
const storage = await ethers.deployContract("SimpleStorage");
await storage.waitForDeployment();

const address = await storage.getAddress();
console.log(`SimpleStorage 已部署到: ${address}`);

// 按链 ID 保存地址，供同一条链上的交互脚本读取
const { chainId } = await ethers.provider.getNetwork();
fs.writeFileSync(
    `deployed-${chainId}.json`,
    JSON.stringify({ SimpleStorage: address }, null, 2)
);
```

**执行部署**：

```bash
npx hardhat run scripts/deploy.ts --network localhost
```

脚本输出合约地址，并将地址写入项目根目录的 `deployed-31337.json`（本地节点默认链 ID 为 31337），供下一实验读取。

### 实验 5：与合约交互

**创建交互脚本** (`scripts/interact.ts`)：

```typescript
import fs from "node:fs";
import { network } from "hardhat";

const { ethers } = await network.create();
const { chainId } = await ethers.provider.getNetwork();
const deployment = JSON.parse(fs.readFileSync(`deployed-${chainId}.json`, "utf8"));
const contractAddress = deployment.SimpleStorage;
const [signer] = await ethers.getSigners();
console.log(`使用账户: ${signer.address}`);

// 连接到部署的合约
const storage = await ethers.getContractAt("SimpleStorage", contractAddress, signer);

// 查询初始值
let value = await storage.getValue();
console.log(`初始值: ${value}`);

// 设置新值（这会触发交易）
console.log("\n正在设置新值为 42...");
const tx = await storage.setValue(42);
console.log(`交易哈希: ${tx.hash}`);

// 等待交易确认
const receipt = await tx.wait();
if (receipt === null) throw new Error("交易未确认");
console.log(`交易已确认，区块号: ${receipt.blockNumber}`);

// 查询新值
value = await storage.getValue();
console.log(`新值: ${value}`);

// 添加数字
const result = await storage.add(10, 20);
console.log(`\n10 + 20 = ${result}`);
```

**执行交互**：

```bash
npx hardhat run scripts/interact.ts --network localhost
```

首次部署后，应依次看到初始值 `0`、新值 `42` 和加法结果 `30`。在同一节点上再次运行交互脚本时，初始值将是上次写入的 `42`。

#### 选做：在公开测试网部署、交互和验证

**选择测试网**：

- **Sepolia**（推荐）：以太坊应用和智能合约开发的默认测试网
- **Hoodi**：验证者、质押和协议升级测试网，不是普通 DApp 的默认选择
- **Polygon Amoy**：Polygon PoS 当前测试网，替代旧 Polygon PoS 测试网

**仅为选定的网络获取测试代币**：

```bash
# 访问 Sepolia 水龙头
# https://sepoliafaucet.com
# https://www.alchemy.com/faucets/ethereum-sepolia

# Polygon Amoy 测试 POL 可使用 Polygon 文档列出的第三方水龙头
# https://docs.polygon.technology/tools/gas/matic-faucet/
```

Mocha + ethers 模板的 `hardhat.config.ts` 已包含 `sepolia` 网络，通过 `SEPOLIA_RPC_URL` 和 `SEPOLIA_PRIVATE_KEY` 读取连接地址和签名账户。保留项目现有的编译器和构建配置。若改用 Polygon Amoy，在同一 `networks` 对象中增添一个 HTTP 网络，将 `chainId` 设为 `80002`，并为其单独配置 RPC 地址和测试账户。

以下以 Sepolia 为例。准备一个专用于测试网的账户，在水龙头领取测试 ETH。按提示录入该测试账户的配置：

```bash
npx hardhat keystore set SEPOLIA_RPC_URL
npx hardhat keystore set SEPOLIA_PRIVATE_KEY
```

在项目根目录依次运行以下命令。两个脚本都选择 Sepolia，按该网络的链 ID 保存和读取合约地址。

```bash
npx hardhat run scripts/deploy.ts --network sepolia --build-profile production
npx hardhat run scripts/interact.ts --network sepolia
```

如需在 Etherscan 上验证公开源码，在模板的 `hardhat.config.ts` 中为 `defineConfig` 添加 `verify` 字段：

```diff
 export default defineConfig({
+  verify: { etherscan: { apiKey: configVariable("ETHERSCAN_API_KEY") } },
```

先用 keystore 保存 Etherscan API key，再把 `CONTRACT_ADDRESS` 替换为上一步部署输出的地址。验证时使用与部署相同的构建配置。

```bash
npx hardhat keystore set ETHERSCAN_API_KEY
npx hardhat verify --network sepolia --build-profile production CONTRACT_ADDRESS
```

### 实验 6：Gas 优化分析

**合约优化前后对比**：

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

// 不优化的版本
contract Unoptimized {
    uint256 public counter;

    function increment() public {
        counter = counter + 1;  // SLOAD + ADD（带溢出检查）+ SSTORE
    }
}

// 优化的版本
contract Optimized {
    uint256 public counter;

    function increment() public {
        unchecked {  // 0.8.0 起默认检查，如果确定不溢出可禁用
            ++counter;  // 省下的是溢出检查，不是 SLOAD：对状态变量而言 ++counter 与 counter+1 生成的读写次数相同
        }
    }
}
```

**测试脚本分析 Gas**：

```typescript
import { network } from "hardhat";

describe("Gas 优化", function () {
    it("对比 ++ 和 +1", async function () {
        const { ethers } = await network.create();

        const unopt = await ethers.deployContract("Unoptimized");
        const opt = await ethers.deployContract("Optimized");
        await unopt.waitForDeployment();
        await opt.waitForDeployment();

        const tx1 = await unopt.increment();
        const receipt1 = await tx1.wait();
        if (receipt1 === null) throw new Error("交易未确认");
        const gas1 = receipt1.gasUsed;

        const tx2 = await opt.increment();
        const receipt2 = await tx2.wait();
        if (receipt2 === null) throw new Error("交易未确认");
        const gas2 = receipt2.gasUsed;

        const saved = gas1 - gas2;
        const percent = Number(saved * 10000n / gas1) / 100;

        console.log(`counter+1: ${gas1} gas`);
        console.log(`++counter: ${gas2} gas`);
        console.log(`节省: ${saved} gas (${percent.toFixed(2)}%)`);
    });
});
```

### 总结

通过以上实验，你应该掌握了：

1. ✓ Remix 和 Hardhat 开发环境配置
2. ✓ 基本合约编写和编译
3. ✓ 单元测试的编写和运行
4. ✓ 合约部署到本地和测试网
5. ✓ 与合约的交互和事件监听
6. ✓ Gas 优化和性能分析

**下一步建议**：
- 学习高级 Solidity 特性（继承、接口、库）
- 阅读和分析现有项目的合约代码
- 参与 Hackathon，实现真实项目
- 进行代码审计，学习安全最佳实践

运行实验时，请以本地测试断言、交易回执和合约读数核对结果。
