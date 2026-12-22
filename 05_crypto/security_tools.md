## 智能合约安全审计工具

智能合约安全工具借助静态分析、符号执行、模糊测试等技术，帮助开发者在部署前发现漏洞。本节介绍常用工具的用法、适用场景和维护现状。

### 1. Slither

**简介**：Slither 是由 Trail of Bits 开发的静态分析框架，用 Python 编写，支持 Solidity 和 Vyper，可接入 CI、Hardhat 和 Foundry 项目。

**核心特性**：
- **速度快**：基于数据流和控制流分析，无需执行代码
- **检测器丰富**：内置约 100 个检测器，覆盖重入、未检查的返回值、未受保护的自毁等问题
- **结果分级**：按影响程度（高、中、低、信息、优化）和置信度标注结果

**使用示例**：

```bash
# 安装 Slither（需要 Python 3.10 或以上；分析单个文件时还需安装 solc）
pip install slither-analyzer

# 分析单个合约
slither contract.sol

# 在 Hardhat 或 Foundry 项目根目录分析
slither .

# 输出 JSON 报告
slither contract.sol --json results.json
```

**典型检测场景**：
```solidity
pragma solidity ^0.8.24;

contract VulnerableContract {
    mapping(address => uint256) public balances;
    uint256 public fee;
    uint256 unusedVar; // Slither：未使用的状态变量（unused-state）

    function deposit() external payable {
        balances[msg.sender] += msg.value;
    }

    function withdraw() external {
        uint256 amount = balances[msg.sender];
        require(amount > 0, "No balance");
        (bool success, ) = msg.sender.call{value: amount}("");
        require(success, "Transfer failed");
        balances[msg.sender] = 0; // Slither：外部调用之后才更新状态（reentrancy-eth）
    }

    // 任何人都能修改 fee。Slither 不会报告此类业务权限缺失，需要人工审查
    function setFee(uint256 newFee) external {
        fee = newFee;
    }
}
```

Slither 对重入问题的输出形式如下（省略文件路径和行号）：

```text
Reentrancy in VulnerableContract.withdraw():
	External calls:
	- (success,None) = msg.sender.call{value: amount}()
	State variables written after the call(s):
	- balances[msg.sender] = 0
```

### 2. Mythril

**简介**：Mythril 是 Consensys Diligence 开发的 EVM 字节码符号执行工具，可分析 Solidity 源码的编译产物或链上合约。最近一个版本 v0.24.8 发布于 2024 年 3 月，尚不支持以太坊 Cancun 升级引入的 `MCOPY` 等指令，分析新合约时需将编译目标设为 Shanghai 或更早的 EVM 版本。

**核心特性**：
- **符号执行**：把输入当作符号变量，在限定的交易数和时间内探索执行路径，并给出触发漏洞的交易序列
- **字节码分析**：没有源码也能分析
- **断言检查**：报告可被触发的 `assert` 失败，可据此验证自定义属性
- **控制流图**：用 `-g` 参数导出

**使用示例**：

```bash
# 安装 Mythril（官方支持 Python 3.7–3.10）
pip install mythril

# 分析合约源码，最多探索 3 笔交易，限时 300 秒
myth analyze contract.sol -t 3 --execution-timeout 300

# 分析主网上的合约（需要 Infura 项目 ID，也可用 --rpc 指定节点）
myth analyze -a 0x06012c8cf97bead5deae237070f9587f8e7a266d --infura-id "$INFURA_ID"

# 输出 JSON 报告，便于集成
myth analyze contract.sol -o jsonv2
```

**局限性**：
- 路径数量随合约规模迅速增长，不适合大型合约
- 涉及外部调用的场景可能误报，业务逻辑漏洞仍需人工审查

### 3. Echidna

**简介**：Echidna 是 Trail of Bits 开发的基于属性的模糊测试（Property-Based Fuzzing）工具，通过随机生成交易序列来探索合约的状态空间。

**核心特性**：
- **属性测试**：开发者定义始终应成立的属性，Echidna 尝试构造违反属性的交易序列，并自动化简
- **覆盖率引导**：保留能提高覆盖率的输入，逐步触及更深的状态
- **多合约测试**：可同时调用多个相互交互的合约

**使用示例**：

下面的 `transfer` 先缓存两个余额再写回。向自己转账时，后一次写入会覆盖前一次，余额凭空增加。

```bash
cat > Token.sol << 'EOF'
pragma solidity ^0.8.24;

contract Token {
    uint256 public constant TOTAL = 10_000;
    mapping(address => uint256) public balances;

    constructor() {
        balances[msg.sender] = TOTAL;
    }

    function transfer(address to, uint256 amount) public {
        uint256 fromBalance = balances[msg.sender];
        uint256 toBalance = balances[to];
        require(fromBalance >= amount);
        balances[msg.sender] = fromBalance - amount;
        balances[to] = toBalance + amount;
    }

    // 属性函数以 echidna_ 开头，返回 false 即为违反
    function echidna_balance_within_total() public view returns (bool) {
        return balances[msg.sender] <= TOTAL;
    }
}
EOF

# 用官方镜像运行，先选定 solc 版本
docker run --rm -v "$(pwd)":/src ghcr.io/crytic/echidna/echidna \
  bash -c "solc-select install 0.8.24 && solc-select use 0.8.24 && echidna /src/Token.sol --contract Token"
```

**局限性**：
- 测试通过不代表没有漏洞，效果取决于属性定义的质量

Foundry 的 `forge test` 也支持模糊测试和[不变量测试](https://www.getfoundry.sh/guides/invariant-testing)（以 `invariant_` 开头的函数），已使用 Foundry 的项目可直接采用。

### 4. Hardhat 与 OpenZeppelin Upgrades

**简介**：Hardhat 是开发、测试和部署框架，自身不含漏洞检测规则，Slither 和 Mythril 应作为独立的命令行、pre-commit 或 CI 步骤运行。OpenZeppelin 的 `@openzeppelin/hardhat-upgrades` 插件用于部署和升级代理合约，并校验新旧实现的存储布局是否兼容。

以下示例使用 Hardhat 3，与 Hardhat 2 的配置和断言写法不同。

```bash
# 初始化项目（需要 Node.js 22.13 或以上），选择 Mocha + Ethers 模板
npx hardhat --init

# 安装 OpenZeppelin 合约库和升级插件
npm install --save-dev @openzeppelin/contracts @openzeppelin/contracts-upgradeable @openzeppelin/hardhat-upgrades
```

```typescript
// hardhat.config.ts
import { defineConfig } from "hardhat/config";
import hardhatToolboxMochaEthers from "@nomicfoundation/hardhat-toolbox-mocha-ethers";
import hardhatUpgrades from "@openzeppelin/hardhat-upgrades";

export default defineConfig({
  plugins: [hardhatToolboxMochaEthers, hardhatUpgrades],
  solidity: "0.8.24"
});
```

```bash
# 运行测试
npx hardhat test

# 运行覆盖率分析
npx hardhat test --coverage

# 安全扫描作为独立步骤运行
slither .
myth analyze contracts/VulnerableContract.sol -o jsonv2
```

**测试示例**：

工具告警是否属实，可以编写攻击合约验证。以下合约与前文的 `VulnerableContract` 放在同一文件中：

```solidity
contract ReentrancyAttack {
    VulnerableContract private immutable target;

    constructor(VulnerableContract target_) {
        target = target_;
    }

    function attack() external payable {
        target.deposit{value: msg.value}();
        target.withdraw();
    }

    // 收到资金时再次提款，直到目标合约余额不足
    receive() external payable {
        if (address(target).balance >= msg.value) {
            target.withdraw();
        }
    }
}
```

```typescript
import { expect } from "chai";
import { network } from "hardhat";

const { ethers } = await network.create();

describe("VulnerableContract", function () {
    it("重入攻击可取走其他用户的存款", async function () {
        const [, depositor, attacker] = await ethers.getSigners();
        const target = await ethers.deployContract("VulnerableContract");
        await target.connect(depositor).deposit({ value: ethers.parseEther("5") });

        const attack = await ethers.deployContract("ReentrancyAttack", [await target.getAddress()]);
        await attack.connect(attacker).attack({ value: ethers.parseEther("1") });

        // 攻击者存入 1 ETH，取走 6 ETH
        expect(await ethers.provider.getBalance(await attack.getAddress()))
            .to.equal(ethers.parseEther("6"));
    });
});
```

按 CEI 模式修复后，第二次提款因余额为零而失败，整笔攻击交易回滚，断言应改为 `await expect(attack.attack(...)).to.revert(ethers)`。

### 5. Manticore

Manticore 是 Trail of Bits 开发的符号执行工具，支持 EVM 字节码、Linux ELF 二进制文件和 WASM。其[官方仓库](https://github.com/trailofbits/manticore)已于 2026 年 6 月归档，末个版本 0.3.7 发布于 2022 年。它只适合复现历史研究，新项目应选用仍在维护的工具。

### 6. 综合安全审计实践

实际项目通常组合使用多种工具：

```text
1. 开发阶段（每次提交）
   ├─ Hardhat 或 Foundry：单元测试和集成测试
   └─ Slither：快速识别常见漏洞

2. 深入测试阶段
   ├─ Echidna 或 Foundry：属性测试，长时间运行以寻找边界情况
   ├─ Mythril：对关键合约做符号执行
   └─ 主网分叉环境测试

3. 人工审查阶段
   ├─ 代码复审（逻辑验证、权限检查）
   └─ 设计审查（架构安全性、升级机制）

4. 上线前后
   ├─ 由独立安全公司审计
   ├─ 测试网运行
   └─ 漏洞赏金计划和链上监控
```

### 7. 工具对比表

| 工具 | 类型 | 最佳用途 | 主要局限 |
|------|------|---------|---------|
| Slither | 静态分析 | 每次提交时快速筛查 | 结果需人工甄别，难以发现业务逻辑漏洞 |
| Mythril | 符号执行 | 深入分析单个合约或链上字节码 | 耗时长，不支持较新的 EVM 指令 |
| Echidna | 模糊测试 | 检验多笔交易后仍应成立的属性 | 依赖属性定义，不能证明没有漏洞 |
| Foundry | 开发测试框架 | 用 Solidity 编写单元、模糊和不变量测试 | 同 Echidna |
| Hardhat | 开发测试框架 | 编译、测试、本地主网分叉 | 不含漏洞检测规则 |
| Manticore | 符号执行（已归档） | 复现历史结果 | 不再维护 |

另有 Securify：v1 仓库已废弃并指向 [Securify v2](https://github.com/eth-sri/securify2)，后者自 2021 年后也基本没有更新，不建议用于新项目。

### 8. 安全分类和验收基线

- **OWASP 智能合约安全项目**：[SCSVS、SCSTG 和 SCWE](https://scs.owasp.org/) 分别提供安全需求清单、测试指南和弱点枚举，适合开发、测试和验收。[Smart Contract Top 10](https://scs.owasp.org/sctop10/) 的 2026 年版把访问控制漏洞列在首位。
- **EEA EthTrust Security Levels**：定义 S、M、Q 三个安全等级及对应要求，适合审计团队与项目方约定验收标准。[现行第 3 版](https://entethalliance.org/specs/ethtrust-sl/)发布于 2025 年 3 月。
- **SWC Registry**：适合查阅历史漏洞编号、对照旧报告。[官方页面](https://swcregistry.io/)说明其内容自 2020 年后未全面更新，不应单独作为验收基线。

### 9. 最佳实践建议

1. **尽早接入**：在开发阶段就将安全检查纳入 CI/CD 流程
2. **交叉验证**：不同工具各有盲点，不要只依赖其中一种
3. **管理误报**：确认误报后记录理由，再在配置中排除
4. **使用成熟的库**：优先使用 OpenZeppelin 等经过审计的库，避免自行实现
5. **写清意图**：为复杂逻辑添加注释，便于审计者核对

工具只能减少漏洞，不能替代人工审计。
