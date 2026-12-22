## 智能合约安全开发最佳实践

智能合约部署后难以修改，又往往控制着大量资金，安全要求高于一般软件。本节按设计、编码、测试、审计、部署后五个阶段介绍常用做法。代码示例使用 OpenZeppelin Contracts v5 和 Hardhat 3。

### 1. 设计阶段最佳实践

#### 1.1 最小化复杂度原则

**核心理念**：代码越简单，越容易审计和验证。

**实践建议**：
- 单一职责：每个合约只负责一个核心功能
- 模块化设计：将复杂逻辑拆分为多个独立的小合约
- 避免过度优化：可读性和安全性优先于 Gas 优化

例如，下面的合约只负责质押记账，奖励、治理等功能由其他合约承担：

```solidity
pragma solidity ^0.8.24;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";

contract StakingModule is ReentrancyGuard {
    using SafeERC20 for IERC20;

    IERC20 public immutable token;
    mapping(address => uint256) public stakes;

    constructor(IERC20 token_) {
        token = token_;
    }

    function stake(uint256 amount) external nonReentrant {
        require(amount > 0, "Zero amount");                        // Checks
        stakes[msg.sender] += amount;                              // Effects
        token.safeTransferFrom(msg.sender, address(this), amount); // Interactions
    }

    function unstake(uint256 amount) external nonReentrant {
        require(amount > 0, "Zero amount");
        require(stakes[msg.sender] >= amount, "Insufficient stake");
        stakes[msg.sender] -= amount;
        token.safeTransfer(msg.sender, amount);
    }
}
```

该合约假定代币按转账金额足额到账。收取转账税的代币应按转账前后的余额差额记账；余额会自动调整（rebasing）的代币应按份额记账，或不予支持。

#### 1.2 状态机设计

**核心理念**：为合约定义明确的状态转换规则，防止进入非法状态。

```solidity
pragma solidity ^0.8.24;

contract SafeAuction {
    enum State { Created, Active, Settled }

    State public state = State.Created;
    address public immutable seller;
    uint256 public endTime;
    address public highestBidder;
    uint256 public highestBid;
    mapping(address => uint256) public pendingWithdrawals;

    constructor() {
        seller = msg.sender;
    }

    modifier atState(State expected) {
        require(state == expected, "Invalid state");
        _;
    }

    function startAuction() external atState(State.Created) {
        require(msg.sender == seller, "Not seller");
        state = State.Active;
        endTime = block.timestamp + 7 days;
    }

    function placeBid() external payable atState(State.Active) {
        require(block.timestamp < endTime, "Auction has ended");
        require(msg.value > highestBid, "Bid too low");
        // 只记账，由收款人自行提取，避免其拒绝收款而阻塞拍卖
        pendingWithdrawals[highestBidder] += highestBid;
        highestBidder = msg.sender;
        highestBid = msg.value;
    }

    function withdraw() external {
        uint256 amount = pendingWithdrawals[msg.sender];
        require(amount > 0, "Nothing to withdraw");
        pendingWithdrawals[msg.sender] = 0;
        (bool success, ) = msg.sender.call{value: amount}("");
        require(success, "Withdrawal failed");
    }

    function settle() external atState(State.Active) {
        require(block.timestamp >= endTime, "Auction not ended");
        state = State.Settled;
        pendingWithdrawals[seller] += highestBid;
    }
}
```

#### 1.3 明确定义业务规则和约束

在代码中写明所有约束条件，作为后续审计的依据。注释中的每条约束都应有对应的实现。

```solidity
pragma solidity ^0.8.24;

/**
 * @title CappedVault
 * @notice 以太币保管合约
 * @dev 业务约束：
 *  1. 每次最多提取账户余额的 50%，因此无法一次提空
 *  2. 同一账户两次提取至少间隔 1 天
 */
contract CappedVault {
    uint256 public constant MAX_WITHDRAWAL_PERCENT = 50;
    uint256 public constant WITHDRAWAL_COOLDOWN = 1 days;

    mapping(address => uint256) public balances;
    mapping(address => uint256) public lastWithdrawal;

    function deposit() external payable {
        balances[msg.sender] += msg.value;
    }

    function withdraw(uint256 amount) external {
        require(block.timestamp >= lastWithdrawal[msg.sender] + WITHDRAWAL_COOLDOWN,
                "Too frequent withdrawals");
        require(amount <= balances[msg.sender] * MAX_WITHDRAWAL_PERCENT / 100,
                "Exceeds max withdrawal limit");

        lastWithdrawal[msg.sender] = block.timestamp;
        balances[msg.sender] -= amount;
        (bool success, ) = msg.sender.call{value: amount}("");
        require(success, "Transfer failed");
    }
}
```

### 2. 编码阶段最佳实践

#### 2.1 Checks-Effects-Interactions 模式

先检查条件，再更新状态，最后执行外部交互，是防止重入攻击的标准写法，前面几个示例均采用这一顺序。重入的原理及修复前后的代码见[智能合约漏洞](smart_contract_vulns.md)。

#### 2.2 使用重入锁

如果多个函数共享状态，或外部调用难以放到最后，可在 CEI 之外再加重入锁：

```solidity
pragma solidity ^0.8.24;

import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";

contract GuardedVault is ReentrancyGuard {
    mapping(address => uint256) public balances;

    function deposit() external payable nonReentrant {
        balances[msg.sender] += msg.value;
    }

    function transfer(address to, uint256 amount) external nonReentrant {
        balances[msg.sender] -= amount; // 余额不足时因下溢检查而回滚
        balances[to] += amount;
    }

    function withdraw(uint256 amount) external nonReentrant {
        balances[msg.sender] -= amount;
        (bool success, ) = msg.sender.call{value: amount}("");
        require(success, "Transfer failed");
    }
}
```

重入锁只保护加了修饰符的函数，漏掉 `transfer` 这类共享余额的函数，攻击者仍可能在回调中利用。它也不保护 view 函数：如果合约在状态更新完之前就发起外部调用，其他协议在回调期间读取，可能得到中间状态（只读重入）。上例先更新余额再转账，读取 `balances` 不受影响。标记为 `nonReentrant` 的函数之间不能互相调用。在支持瞬态存储（EIP-1153）的链上，可改用 `ReentrancyGuardTransient`，OpenZeppelin 计划在 v6 中以它取代 `ReentrancyGuard`。

#### 2.3 显式处理低级调用的返回值

```solidity
pragma solidity ^0.8.24;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";

contract PaymentExample {
    using SafeERC20 for IERC20;

    // 不良做法：忽略返回值，转账失败时仍继续执行
    function payUnchecked(address to) external payable {
        to.call{value: msg.value}("");
    }

    // 正确做法：检查返回值
    function pay(address to) external payable {
        (bool success, ) = to.call{value: msg.value}("");
        require(success, "Transfer failed");
    }

    // ERC-20 转账使用 SafeERC20，兼容不返回 bool 的代币，失败时回滚
    function payToken(IERC20 token, address to, uint256 amount) external {
        token.safeTransferFrom(msg.sender, to, amount);
    }
}
```

调用没有代码的地址时，`call` 也会[返回 true](https://docs.soliditylang.org/en/v0.8.39/control-structures.html)。如果目标应为合约，还需先检查其代码是否存在。

#### 2.4 使用自定义错误表达失败原因

Solidity 0.8.4 引入的自定义错误可以携带参数，便于测试断言，部署和回滚时的 [Gas 开销也低于字符串](https://soliditylang.org/blog/2021/04/21/custom-errors/)。以 1.2 节的拍卖合约为例，可将两处 `require` 改写为：

```solidity
error InvalidState(State expected, State actual);
error BidTooLow(uint256 highestBid, uint256 bid);

modifier atState(State expected) {
    if (state != expected) revert InvalidState(expected, state);
    _;
}

function placeBid() external payable atState(State.Active) {
    if (msg.value <= highestBid) revert BidTooLow(highestBid, msg.value);
    // 其余逻辑不变
}
```

测试时断言具体的错误类型和参数：

```typescript
await auction.startAuction();
await expect(auction.placeBid({ value: 0 }))
    .to.be.revertedWithCustomError(auction, "BidTooLow")
    .withArgs(0, 0);
```

#### 2.5 正确使用 block.timestamp

时间戳适合表达以小时或天计的期限，如 1.2 节的拍卖截止时间。它可以预测，不能充当随机源，也不宜用于秒级精度的判断。

```solidity
pragma solidity ^0.8.24;

contract TimestampUsage {
    uint256 public lastRewardTime = block.timestamp;

    // 不良做法：结果可以提前算出
    function drawLottery() external view returns (uint256) {
        return uint256(keccak256(abi.encode(block.timestamp, msg.sender))) % 100;
    }

    // 合理做法：以天计的间隔，数秒误差不影响结果
    function grantReward() external {
        require(block.timestamp >= lastRewardTime + 1 days, "Too early");
        lastRewardTime = block.timestamp;
        // 发放奖励
    }
}
```

#### 2.6 严格的权限控制

```solidity
pragma solidity ^0.8.24;

import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";
import {AccessControl} from "@openzeppelin/contracts/access/AccessControl.sol";

// 简单场景：使用 Ownable
contract SimpleAccess is Ownable {
    constructor(address initialOwner) Ownable(initialOwner) {}

    function criticalFunction() public onlyOwner {
        // 仅拥有者可调用
    }
}

// 复杂场景：使用 AccessControl 划分角色
contract ComplexAccess is AccessControl {
    bytes32 public constant TREASURER_ROLE = keccak256("TREASURER_ROLE");
    bytes32 public constant MODERATOR_ROLE = keccak256("MODERATOR_ROLE");

    constructor(address admin, address treasurer, address moderator) {
        _grantRole(DEFAULT_ADMIN_ROLE, admin); // 可授予和撤销其他角色
        _grantRole(TREASURER_ROLE, treasurer);
        _grantRole(MODERATOR_ROLE, moderator);
    }

    function withdraw() public onlyRole(TREASURER_ROLE) {
        // 仅资金管理员可调用
    }

    function moderate() public onlyRole(MODERATOR_ROLE) {
        // 仅审核员可调用
    }
}
```

拥有者和管理员宜由多签合约担任。转移所有权可使用 `Ownable2Step`，新拥有者须主动接受，避免误转到无法操作的地址。

### 3. 测试阶段最佳实践

#### 3.1 全面的单元测试

测试应覆盖正常流程、状态转换、权限和边界条件。以下测试针对 1.2 节的 `SafeAuction`：

```typescript
// test/SafeAuction.test.ts
import { expect } from "chai";
import { network } from "hardhat";

const { ethers, networkHelpers } = await network.create();

async function deployAuction() {
    const [, bidder1, bidder2] = await ethers.getSigners();
    const auction = await ethers.deployContract("SafeAuction");
    return { auction, bidder1, bidder2 };
}

async function startAuction() {
    const context = await deployAuction();
    await context.auction.startAuction();
    return context;
}

describe("SafeAuction", function () {
    it("开始前不能出价", async function () {
        const { auction, bidder1 } = await networkHelpers.loadFixture(deployAuction);
        await expect(auction.connect(bidder1).placeBid({ value: 1 }))
            .to.be.revertedWith("Invalid state");
    });

    it("只有卖方可以开始拍卖", async function () {
        const { auction, bidder1 } = await networkHelpers.loadFixture(deployAuction);
        await expect(auction.connect(bidder1).startAuction())
            .to.be.revertedWith("Not seller");
    });

    it("拒绝不高于当前最高价的出价", async function () {
        const { auction, bidder1 } = await networkHelpers.loadFixture(startAuction);
        await expect(auction.connect(bidder1).placeBid({ value: 0 }))
            .to.be.revertedWith("Bid too low");
    });

    it("被超过的出价者可以取回资金", async function () {
        const { auction, bidder1, bidder2 } = await networkHelpers.loadFixture(startAuction);
        await auction.connect(bidder1).placeBid({ value: 100 });
        await auction.connect(bidder2).placeBid({ value: 200 });
        await expect(auction.connect(bidder1).withdraw())
            .to.changeEtherBalance(ethers, bidder1, 100);
    });

    it("到期后不能出价，可以结算", async function () {
        const { auction, bidder1 } = await networkHelpers.loadFixture(startAuction);
        await networkHelpers.time.increase(7 * 24 * 60 * 60);
        await expect(auction.connect(bidder1).placeBid({ value: 1 }))
            .to.be.revertedWith("Auction has ended");
        await auction.settle();
        expect(await auction.state()).to.equal(2); // Settled
    });
});
```

重入攻击的测试写法见[智能合约安全审计工具](security_tools.md)。

#### 3.2 覆盖率目标

`npx hardhat test --coverage` 会在终端输出覆盖率，并在 `coverage` 目录生成 HTML 报告。可要求行覆盖率和语句覆盖率均在 90% 以上。Hardhat 3 不统计分支覆盖率，需要时可用 Foundry 的 `forge coverage`。覆盖率只说明代码执行过，不说明断言充分，关键属性仍需模糊测试或不变量测试检验。

### 4. 审计阶段最佳实践

#### 4.1 内部审计清单

```markdown
### 安全性检查
- [ ] 没有重入漏洞（使用 CEI 模式或重入锁）
- [ ] 算术运算使用 Solidity 0.8.0+ 的内置检查；`unchecked` 块和缩小位宽的类型转换已逐一确认
- [ ] 每个 public/external 函数允许谁调用均已确认
- [ ] 外部调用都检查返回值
- [ ] 没有依赖 tx.origin 进行认证
- [ ] 没有用区块变量生成随机数
- [ ] 预言机数据已验证（多源、TWAP、时效等）

### 代码质量
- [ ] 没有未使用的变量或函数
- [ ] 关键操作均触发事件，供链下索引和监控
- [ ] 常量已标记为 constant/immutable
- [ ] 编译器和依赖库没有影响本合约的已知漏洞
- [ ] 复杂逻辑有清晰的注释

### 功能验证
- [ ] 所有业务规则已在代码中实现
- [ ] 状态转换符合预期
- [ ] 边界条件处理正确
- [ ] Gas 优化不影响安全性
```

#### 4.2 自动化审计

Slither、Mythril、Echidna 等工具的命令和适用范围见[智能合约安全审计工具](security_tools.md)。

### 5. 部署后最佳实践

#### 5.1 合约验证

公开并验证源码，用户才能核对链上字节码与源码是否一致：

```bash
# 需先在 hardhat.config.ts 中配置 mainnet 网络和 Etherscan API 密钥，构建配置须与部署时一致
npx hardhat verify --network mainnet --build-profile production --constructor-args-path constructor-args.ts 0xContractAddress
```

#### 5.2 监控和告警

合约应为关键操作触发事件，例如在 1.2 节的合约中加入：

```solidity
event BidPlaced(address indexed bidder, uint256 amount);

// 在 placeBid 末尾
emit BidPlaced(msg.sender, msg.value);
```

链下程序读取事件并判断是否异常，阈值可随时调整，不必升级合约：

```python
import time
from web3 import Web3

w3 = Web3(Web3.HTTPProvider("http://localhost:8545"))
auction = w3.eth.contract(address=CONTRACT_ADDRESS, abi=CONTRACT_ABI)
THRESHOLD = Web3.to_wei(1000, "ether")

def monitor(from_block):
    while True:
        latest = w3.eth.block_number
        if latest >= from_block:
            events = auction.events.BidPlaced().get_logs(from_block=from_block, to_block=latest)
            for event in events:
                if event["args"]["amount"] > THRESHOLD:
                    print(f"区块 {event['blockNumber']} 出现大额出价")  # 发送告警
            from_block = latest + 1
        time.sleep(12)
```

脚本读取最新区块，告警及时，但最新区块可能因重组被替换。需要最终结果时，应改读 `finalized` 区块。

#### 5.3 升级机制

以下 UUPS 示例适用于 OpenZeppelin Contracts 5.5 及以上版本。`_disableInitializers()` 禁止直接初始化实现合约，避免其被他人接管。

```solidity
pragma solidity ^0.8.24;

import {OwnableUpgradeable} from "@openzeppelin/contracts-upgradeable/access/OwnableUpgradeable.sol";
import {Initializable} from "@openzeppelin/contracts/proxy/utils/Initializable.sol";
import {UUPSUpgradeable} from "@openzeppelin/contracts/proxy/utils/UUPSUpgradeable.sol";

contract UpgradeableAuction is Initializable, OwnableUpgradeable, UUPSUpgradeable {
    /// @custom:oz-upgrades-unsafe-allow constructor
    constructor() {
        _disableInitializers();
    }

    function initialize(address initialOwner) external initializer {
        __Ownable_init(initialOwner);
    }

    // 仅拥有者可以升级
    function _authorizeUpgrade(address) internal override onlyOwner {}
}
```

部署代理时应在同一笔交易中调用 `initialize`，以免被他人抢先初始化。升级前用 OpenZeppelin Upgrades 插件校验存储布局，升级权限宜由多签和时间锁共同控制。

### 6. 常见漏洞快速参考表

| 漏洞 | 表现 | 防护措施 | 工具检测 |
|------|------|--------|---------|
| 重入 | 同一笔余额被重复提取 | CEI 模式、重入锁 | Slither、Mythril |
| 整数溢出 | 余额回绕为极大值或归零 | Solidity 0.8.0+，慎用 `unchecked` | Mythril |
| 权限缺失 | 任何人可调用关键函数 | `onlyOwner`、`AccessControl` | Slither 可发现部分情形，其余靠人工审查 |
| 忽略外部调用失败 | 状态不一致 | 检查返回值、SafeERC20 | Slither、Mythril |
| 时间戳依赖 | 随机结果可预测 | 可验证随机函数，时间条件留出误差 | Slither、Mythril |
| 闪电贷相关操纵 | 预言机价格或流动性被瞬时扭曲 | 多源预言机、TWAP、价格影响限制、熔断 | 属性测试、链上监控 |
| 抢先交易 | 交易被插队 | 批量拍卖、承诺-揭示（commit-reveal） | 链上分析 |

### 7. 资源与工具链

**参考资料**：
- [OpenZeppelin Contracts](https://docs.openzeppelin.com/contracts/5.x/)：经审计的合约库及文档
- [Solidity 安全注意事项](https://docs.soliditylang.org/en/latest/security-considerations.html)：官方文档中的安全说明
- OWASP、EEA 等机构的分类和验收标准：见[智能合约安全审计工具](security_tools.md)

**工具**：
- Hardhat：JavaScript/TypeScript 开发和测试框架
- Foundry：用 Rust 编写的开发工具链，支持以 Solidity 编写测试
- Truffle：[Consensys 于 2023 年 9 月宣布停止维护](https://consensys.com/blog/consensys-announces-the-sunset-of-truffle-and-ganache-and-new-hardhat)，仓库已归档，存量项目应迁移到 Hardhat 或 Foundry
- Etherscan API：查询链上数据
