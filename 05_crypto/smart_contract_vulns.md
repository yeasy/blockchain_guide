## 智能合约漏洞

智能合约部署后通常不可更改（除非设计了升级机制），字节码对所有人公开，部署前发现漏洞因此格外重要。以下是一些常见的智能合约漏洞。

### 1. 重入攻击（Reentrancy Attack）

重入是最著名、破坏性最大的漏洞之一。2016 年的 The DAO 事件即由此引起，[超过 360 万 ETH](https://ethereum.org/ethereum-forks/) 被转走。

**原理**：
攻击者用恶意合约调用受害合约的提款函数。如果受害合约先发送资金、后更新余额，恶意合约就可以在接收资金时触发的 `receive` 或 `fallback` 函数中再次调用提款函数，如此反复，直到受害合约的资金被取空。

**防范**：
*   **Checks-Effects-Interactions（CEI）模式**：先检查条件，再更新状态（扣除余额），最后进行外部交互（发送以太币）。
*   使用重入锁（Reentrancy Guard），并覆盖共享同一状态的所有外部函数。

```solidity
// 易受攻击的代码
function withdraw() public {
    uint balance = userBalances[msg.sender];
    require(balance > 0);
    (bool success, ) = msg.sender.call{value: balance}(""); // Interaction
    require(success);
    userBalances[msg.sender] = 0; // Effect（太迟）
}

// 修正后的代码
function withdraw() public {
    uint balance = userBalances[msg.sender];
    require(balance > 0);
    userBalances[msg.sender] = 0; // Effect
    (bool success, ) = msg.sender.call{value: balance}(""); // Interaction
    require(success);
}
```

### 2. 整数溢出与下溢（Integer Overflow/Underflow）

**原理**：
在 Solidity 0.8.0 之前，值为 255 的 `uint8` 变量加 1 后会变为 0（溢出），值为 0 的变量减 1 后会变为 255（下溢）。攻击者可借此篡改余额或绕过限制。

**防范**：
*   使用 Solidity 0.8.0 及以上版本，算术运算溢出时默认回滚。`unchecked` 块和显式类型转换（如 `uint8(x)`）不受此保护，缩小位宽时可使用 OpenZeppelin 的 `SafeCast`。
*   0.8.0 之前的遗留代码可使用 OpenZeppelin Contracts v3 及更早版本的 `SafeMath`。[v4 的 `SafeMath`](https://github.com/OpenZeppelin/openzeppelin-contracts/blob/v4.9.6/contracts/utils/math/SafeMath.sol) 依赖 0.8 的内置检查，不能用于旧编译器；v5 已将其移除。

### 3. 短地址攻击（Short Address Attack）

**原理**：
EVM 读取超出 calldata 末尾的数据时返回零。如果地址参数缺少末尾字节，后面的金额参数会前移，末尾再以零补齐，转账金额因此被放大。

**防范**：
*   使用 Solidity 0.5.0 及以上版本，其 ABI 解码器会在 [calldata 过短时回滚](https://docs.soliditylang.org/en/v0.5.0/050-breaking-changes.html)。
*   钱包和交易所在构造交易前校验地址长度。

### 4. 依赖时间戳（Timestamp Dependence）

**原理**：
在 PoW 链上，矿工可以小幅调整 `block.timestamp`。以太坊转为 PoS 后，时间戳[由时隙决定](https://github.com/ethereum/consensus-specs/blob/master/specs/bellatrix/beacon-chain.md)，提议者不能自行选择，但仍可放弃出块。两种情况下时间戳都可以预测，不能用来生成随机数或决定开奖结果。

**防范**：
*   需要随机数时，使用 Chainlink VRF v2.5 等可验证随机函数服务。
*   时间条件要能容忍误差。一些二层网络由排序器设定时间戳，[允许的偏差可达数小时](https://docs.arbitrum.io/arbitrum-essentials/arbitrum-vs-ethereum/block-numbers-and-time)。

### 5. 权限控制不当（Access Control Issues）

**原理**：
修改拥有者、铸造代币、提取资金等关键函数缺少权限修饰符（如 `onlyOwner`），任何人都可以调用。

**防范**：
*   逐一检查 public/external 函数的权限需求。
*   使用 OpenZeppelin 的 `Ownable` 或 `AccessControl`。v5 的 `Ownable` 构造函数需要显式传入 `initialOwner`。

### 6. 其他常见漏洞

*   **`tx.origin` 钓鱼**：用 `tx.origin` 而不是 `msg.sender` 鉴权时，攻击者可诱使用户调用恶意合约，再由该合约以用户的身份通过检查。
*   **未检查返回值**：`call` 等低级调用失败时返回 false 而不会回滚。如果不检查返回值，后续逻辑会继续执行。
*   **抢先交易（Front-running）**：攻击者观察内存池中的未确认交易，支付更高的优先费抢先执行自己的交易，如抢购 NFT。

### 7. DeFi 时代的新型攻击

*   **闪电贷相关攻击（Flash-Loan-Enabled Attack）**：闪电贷常被用来在单笔交易中放大资金量，进而操纵低流动性市场、预言机价格、治理投票或清算。检测交易是否使用闪电贷并不可靠，业务逻辑应能承受任意规模的临时资金：使用多源预言机或窗口足够长的时间加权平均价格（TWAP），限制单笔交易的价格影响和滑点，设置熔断或延迟机制，并用属性测试覆盖极端流动性场景。

*   **MEV（最大可提取价值）攻击**：区块构建者、验证者或搜索者通过重排、插入或审查交易获取额外价值，常见形式有三明治攻击和抢先清算，详见 [DeFi 协议与应用](../12_web3/defi.md)。以太坊验证者可通过 [MEV-Boost](https://docs.flashbots.net/flashbots-mev-boost/introduction) 实现提议者-构建者分离（PBS）。它缓解的是 MEV 带来的验证者中心化，不能阻止三明治攻击，用户仍需设置滑点上限或使用私有交易池。

*   **跨链桥攻击**：跨链桥集中锁定大量资产，且依赖链间消息验证，是高价值攻击目标。2022 年，[Ronin Bridge](https://www.chainalysis.com/blog/axie-infinity-ronin-bridge-dprk-hack-seizure/) 的 9 个验证者私钥中有 5 个被攻击者掌握，被盗 17.36 万 ETH 和 2550 万 USDC，约合 6.2 亿美元；[Wormhole](https://www.certik.com/blog/wormhole-bridge-exploit-incident-analysis) 在 Solana 上的签名验证被绕过，损失约 3.2 亿美元。可见多重签名只有在密钥独立保管、验证逻辑正确时才有效，此外还应设置提款延迟和限额。案例分析见[跨链协议与互操作性](../15_frontiers/interoperability.md)。

*   **治理攻击**：攻击者用闪电贷临时获得大量治理代币，投票通过恶意提案。2022 年 4 月，[Beanstalk](https://bean.money/blog/beanstalk-governance-exploit) 因此被盗约 7700 万美元。防范措施包括按提案前的快照计票、投票锁定期和时间锁（Timelock）。
