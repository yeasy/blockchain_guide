## 跨链协议与互操作性

以太坊、Solana、Polkadot、Cosmos 等网络各有账本、共识和执行环境，一条链上的合约无法直接读取另一条链的状态。跨链协议负责把一条链上的事件证明给另一条链，再据此转移资产或调用合约。

### 1. 跨链的核心问题

#### 1.1 三个关键维度

**（1）资产转移**

资产通常以三种方式到达目标链：

- **锁定和铸造（Lock-and-Mint）**：在源链锁定原资产，在目标链铸造等额的包装资产。包装资产的价值取决于锁定资产是否安全，桥被攻破后可能失去支持。
- **销毁和铸造（Burn-and-Mint）**：发行人在多条链上原生发行同一资产，转移时在源链销毁、在目标链铸造，例如 USDC 使用的 [CCTP](https://developers.circle.com/cctp)。它不产生包装资产，但要信任发行人。
- **流动性池**：协议在各链预先存放资产，用户在源链存入，从目标链的池中取出。到账较快，但受目标链池子余量限制。

锁定和铸造的流程如下：

```text
步骤 1: 用户把 1 WETH 转入以太坊上的桥合约，资产被锁定
步骤 2: 跨链协议确认锁定交易已达到要求的最终性
步骤 3: 目标链上的合约验证消息，铸造 1 个包装 WETH
步骤 4: 用户赎回时，先在目标链销毁包装 WETH，再在以太坊解锁
```

**（2）消息传递**

跨链应用还需要传递任意消息，例如在一条链上投票、在另一条链上执行。两条链之间没有共同的事务，源链交易成功后，目标链的执行仍可能延迟或失败。应用必须自行处理超时、重试、退款和重复投递。

**（3）状态验证**

目标链如何相信源链的事件确实发生过，决定了协议的安全性。常见方式有三类：

| 验证方式 | 做法 | 主要信任假设 |
|----------|------|--------------|
| 外部验证者 | 一组链外节点观察源链并签名 | 达到门槛数量的节点不会串通或同时失守 |
| 轻客户端 | 目标链验证源链的区块头、共识签名和状态证明 | 源链共识安全，且轻客户端实现正确 |
| 本地验证 | 交易双方各自核对对方链上的状态，如哈希时间锁 | 双方在时限内在线，且两条链能及时确认交易 |

轻客户端不重新执行源链交易，因此不能发现源链验证者共同确认的无效状态。

### 2. 跨链方案分类

#### 2.1 桥接方案（Bridge）

桥在两条链上部署合约，由中继者传递消息，由验证者或证明系统判断消息真伪。采用外部验证者时，流程如下：

```text
1. 用户在源链存入资产，桥合约记录事件
2. 验证者各自观察源链，等待最终性后签名
3. 中继者收集签名，提交到目标链
4. 目标链合约检查签名人、门槛、目标地址和是否已经执行
5. 检查通过后，铸造或释放资产
```

**典型项目**：

- **Wormhole**：由 [19 个守护者节点](https://wormhole.com/docs/protocol/infrastructure/guardians/)观察各链，消息须有其中 13 个签名。
- **LayerZero V2**：每条链部署端点（Endpoint）合约，应用[自行选择去中心化验证网络（DVN）及其门槛](https://docs.layerzero.network/v2/concepts/modular-security/security-stack-dvns)，由执行器（Executor）在目标链投递消息。安全性取决于应用的配置。
- **Stargate**：建在 LayerZero V2 上的[流动性协议](https://docs.layerzero.network/v2/concepts/applications/stargate-finance)，在多条链上共用流动性池，转移 USDC、USDT 和 ETH 等资产。
- **Chainlink CCIP**：由预言机网络验证和执行跨链消息，代币发行方可以为每条通道设置[速率限制](https://docs.chain.link/ccip/evm/concepts/cross-chain-token/rate-limits/overview)。

Rollup 与以太坊之间的官方桥属于另一类：提款由主链合约根据欺诈证明或有效性证明确认，不依赖独立的桥验证者。

#### 2.2 中继链方案（Relay Chain）

Polkadot 的中继链验证者检查各平行链的区块，使平行链共享同一套安全保障，不必各自组织验证者。

```mermaid
flowchart LR
    V[中继链验证者] --> R[中继链：最终性与共享安全]
    R --- A[平行链 A]
    R --- B[平行链 B]
    A -- "XCM 消息" --> B
```

XCM 是消息格式，描述“转移资产”“支付费用”“执行调用”等指令，[消息由下列方式传输](https://developers.polkadot.com/wiki/learn/learn-xcm-transport/)：

- **VMP**：在中继链和平行链之间传递。
- **XCMP**：在平行链之间直接传递，中继链只保存消息的哈希等元数据，仍在开发中。
- **HRMP**：XCMP 完成前的替代方案，接口相同，但完整消息存放在中继链，资源消耗较大。

XCM 消息是异步的，发送链不会等待目标链执行，也没有跨链回滚。应用要用通知、资产暂存或补偿操作处理失败。共享安全只覆盖同一中继链下的平行链，与以太坊等外部网络互通仍需要桥。

#### 2.3 状态通道和侧链

**状态通道（State Channels）** 让固定的参与者在链下交换签名状态，只在开启、关闭或发生争议时上链。它扩展的是同一条链的交易能力，本身不负责跨链。

```text
步骤 1: Alice 和 Bob 各存入 100 ETH，状态为 100/100
步骤 2: 链下支付 10 ETH 给 Bob，双方签名确认新状态 90/110
步骤 3: 链下支付 5 ETH 给 Alice，双方签名确认新状态 95/105
步骤 4: 任一方提交最新状态；争议期内，对方可以用更新的状态反驳
步骤 5: 合约按最终状态分配资金
```

比特币的闪电网络用哈希时间锁把多个支付通道连接起来，使没有直接通道的双方也能付款。通道的限制是资金须预先锁定，参与者还要在线监控，或委托他人监控。

**侧链（Sidechains）** 有自己的验证者集合，通过双向桥与主链相连，安全性不由主链保证。Polygon PoS 由[权益证明验证者](https://docs.polygon.technology/pos/overview)确认区块，并定期向以太坊提交检查点；[Gnosis Chain](https://docs.gnosis.io/about/) 则是有独立质押代币的 EVM 网络。

#### 2.4 哈希时间锁协议（HTLC）

HTLC 用同一个哈希值锁定两条链上的资产。Alice 用 BTC 换取 Bob 的 ETH，流程如下：

```text
步骤 1: Alice 生成 32 字节随机数 r，计算 h = SHA256(r)
步骤 2: Alice 在比特币上锁定 BTC：Bob 出示 r 可领取，24 小时后可退回 Alice
步骤 3: Bob 确认后，在以太坊上锁定 ETH：Alice 出示 r 可领取，12 小时后可退回 Bob
步骤 4: Alice 用 r 领取 ETH，r 随交易公开
步骤 5: Bob 用公开的 r 领取 BTC
```

知道 r 的 Alice 先领取，所以 Bob 一侧的期限必须更短，给 Bob 留出领取 BTC 的时间。只要双方及时操作，且两条链都能正常确认交易，就不会出现一方得到两份资产的情况。如果 Bob 在 r 公开后没有及时领取，Alice 仍可取回 BTC，Bob 会遭受损失。Alice 也可以选择不完成交易，使 Bob 的资金被占用到超时，因此实际系统常要求押金或采用较短的时限。

以下合约演示以太坊一侧的锁定，仅供教学：

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

contract AtomicSwap {
    bytes32 public immutable hashlock;
    uint256 public immutable timelock;
    address payable public immutable sender;
    address payable public immutable recipient;
    bool public settled;

    event Redeemed(bytes32 preimage);

    constructor(bytes32 _hashlock, uint256 _timelock, address payable _recipient) payable {
        require(msg.value > 0, "No value locked");
        require(_timelock > block.timestamp, "Timelock must be future");
        hashlock = _hashlock;
        timelock = _timelock;
        sender = payable(msg.sender);
        recipient = _recipient;
    }

    // 接收方在到期前用原像领取；bytes32 固定了原像长度，
    // 比特币一侧的脚本也要检查长度为 32 字节
    function redeem(bytes32 preimage) external {
        require(!settled, "Already settled");
        require(block.timestamp < timelock, "Swap expired");
        require(sha256(abi.encodePacked(preimage)) == hashlock, "Wrong preimage");
        settled = true;
        emit Redeemed(preimage);
        (bool ok, ) = recipient.call{value: address(this).balance}("");
        require(ok, "Transfer failed");
    }

    // 到期后退回给锁定资金的一方
    function refund() external {
        require(!settled, "Already settled");
        require(block.timestamp >= timelock, "Too early");
        settled = true;
        (bool ok, ) = sender.call{value: address(this).balance}("");
        require(ok, "Transfer failed");
    }
}
```

### 3. 主流跨链项目对比

| 项目 | 类型 | 消息验证 | 适用场景 | 主要风险 |
|------|------|----------|----------|----------|
| **Polkadot XCM** | 中继链 | 中继链验证者提供共享安全 | 平行链之间的消息和资产转移 | 范围限于同一中继链，异步失败须自行处理 |
| **Cosmos IBC** | 轻客户端协议 | 目标链上的轻客户端 | Cosmos 生态，[IBC v2](https://ibcprotocol.dev/) 已扩展到以太坊 | 轻客户端过期或实现错误，源链共识失守 |
| **Wormhole** | 消息桥 | 19 个守护者中的 13 个签名 | 以太坊、Solana 等异构链 | 守护者密钥和合约漏洞 |
| **LayerZero V2** | 消息协议 | 应用选择的 DVN 组合 | 全链代币和跨链应用 | DVN 配置不当或相互关联 |
| **Chainlink CCIP** | 消息与代币协议 | 预言机网络 | 代币跨链和机构应用 | 依赖预言机网络和代币池权限 |
| **Stargate** | 流动性协议 | LayerZero V2 | 原生稳定币和 ETH 转移 | 池子余量不足，继承底层消息风险 |

### 4. 跨链安全事件及教训

桥合约集中保管资产，或拥有铸币权限，一次验证失败就可能损失全部资金。以下事件的失误环节各不相同：

| 事件 | 金额 | 直接原因 |
|------|------|----------|
| Poly Network（2021 年） | 约 6.1 亿美元，大部分后来归还 | 跨链调用可触及管理合约，攻击者[借此替换了验证者公钥](https://kudelskisecurity.com/research/the-poly-network-hack-explained) |
| Wormhole（2022 年） | 约 3.2 亿美元 | Solana 合约[没有核对指令系统账户的地址](https://kudelskisecurity.com/research/quick-analysis-of-the-wormhole-attack)，攻击者用假账户绕过签名检查 |
| Ronin（2022 年） | 约 6.2 亿美元 | 9 个验证者中 5 个的签名能力被攻击者掌握 |
| KelpDAO（2026 年） | 约 2.92 亿美元 | 只配置一个 DVN，且其数据源被篡改 |

#### 4.1 Ronin Bridge 案例分析

攻击者以[虚假的工作机会](https://www.theblock.co/news/regulation/2022-07-06-how-a-fake-job-offer-took-down-the-worlds-most-popular-crypto-game-156038)诱使 Sky Mavis 的一名工程师打开带有间谍软件的文件，进入内部系统，控制了该公司的 4 个验证者。Axie DAO 曾在 2021 年 11 月授权 Sky Mavis 代为签名，当年 12 月停用后没有撤销授权，攻击者由此取得第 5 个签名，达到 5/9 的门槛，转走 173,600 ETH 和 2,550 万 USDC。项目方没有监控大额流出，数天后才发现。

问题主要在密钥和权限管理：名义上有 9 个验证者，实际上一家公司就能取得足够的签名。事后 Ronin 增加了验证者，并在 2025 年 4 月[完成向 Chainlink CCIP 的迁移](https://blog.roninchain.com/p/the-ronin-bridge-chainlink-ccip-migration)。

#### 4.2 KelpDAO 案例分析

2026 年 4 月 18 日，KelpDAO 使用 LayerZero 的跨链桥被转走 116,500 枚 rsETH。按 [LayerZero 的事件报告](https://layerzero.network/blog/layerzero-labs-kelpdao-incident-report)，攻击者先以社会工程手段取得一名 LayerZero Labs 开发者的会话密钥，进入其 RPC 云环境，篡改了两个内部 RPC 节点，再对外部 RPC 服务商发动拒绝服务攻击，使 DVN 只能依赖被篡改的节点，为一条并不存在的源链消息签名。KelpDAO 只要求这一个 DVN 确认，没有第二个验证方可以发现错误。

LayerZero 起初归因于 KelpDAO 只配置了一个 DVN，[KelpDAO 则认为](https://cointelegraph.com/news/kelp-dao-to-migrate-rseth-to-chainlink-as-it-continues-to-blame-layerzero-infrastructure-failure)问题出在 LayerZero 的基础设施，随后宣布改用 Chainlink CCIP。2026 年 5 月，LayerZero [承认](https://www.theblock.co/news/ecosystems/2026-05-09-layerzero-issues-public-apology-for-kelp-dao-exploit-response-admits-fault-in-single-verifier-setup-400629)不应让自己的 DVN 单独验证高价值交易，此后不再为只有一个验证方的通道签名。对应用开发者来说，应当核对实际生效的验证者数量和它们的数据来源，不能只看协议名称。被盗的 rsETH 又被存入借贷协议作抵押，说明包装资产的风险会传到其他协议。

#### 4.3 设计要点与示例

- **验证**：门槛应超过验证者总数的三分之二，验证者在运营者、云服务和 RPC 来源上相互独立。
- **消息绑定**：签名应包含源链、目标链、目标合约和唯一序号，防止跨链或重复使用。
- **最终性**：等源链交易达到足够的最终性后再签名，防止区块重组使源链交易失效。
- **限额与暂停**：按资产设置速率限制，对大额转账增加延迟，监控锁定量与铸造量是否一致。
- **权限**：升级、换验证者和铸币权限分开管理，停用的授权立即撤销。
- **应用设计**：清算、预言机更新等有时限的操作不要依赖跨链消息及时到达，并为失败消息准备重试和退款流程。

以下合约演示消息验证的基本检查，依赖 OpenZeppelin 5.x，未包含验证者轮换、限额和暂停，不能直接用于生产：

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import {ECDSA} from "@openzeppelin/contracts/utils/cryptography/ECDSA.sol";
import {EIP712} from "@openzeppelin/contracts/utils/cryptography/EIP712.sol";

interface IMessageHandler {
    function handleMessage(uint256 srcChainId, bytes32 srcSender, bytes calldata payload) external;
}

contract MessageReceiver is EIP712 {
    struct Message {
        uint256 srcChainId;
        bytes32 srcSender;
        uint256 nonce;
        bytes payload;
    }

    bytes32 private constant MESSAGE_TYPEHASH =
        keccak256("Message(uint256 srcChainId,bytes32 srcSender,uint256 nonce,bytes payload)");

    IMessageHandler public immutable handler;
    uint256 public immutable threshold;
    mapping(address => bool) public isValidator;
    mapping(bytes32 => bool) public processed;

    constructor(IMessageHandler _handler, address[] memory validators, uint256 _threshold)
        EIP712("MessageReceiver", "1")
    {
        require(_threshold * 3 > validators.length * 2, "Threshold too low");
        require(_threshold <= validators.length, "Threshold too high");
        for (uint256 i = 0; i < validators.length; i++) {
            require(validators[i] != address(0) && !isValidator[validators[i]], "Bad validator");
            isValidator[validators[i]] = true;
        }
        handler = _handler;
        threshold = _threshold;
    }

    // 签名按签名人地址升序排列，便于排除重复签名
    function deliver(Message calldata m, bytes[] calldata signatures) external {
        // EIP-712 域包含本链 chainId 和本合约地址，签名不能用于其他链或合约
        bytes32 digest = _hashTypedDataV4(
            keccak256(
                abi.encode(MESSAGE_TYPEHASH, m.srcChainId, m.srcSender, m.nonce, keccak256(m.payload))
            )
        );
        require(!processed[digest], "Already processed");
        require(signatures.length >= threshold, "Not enough signatures");

        address last = address(0);
        for (uint256 i = 0; i < signatures.length; i++) {
            address signer = ECDSA.recover(digest, signatures[i]);
            require(signer > last && isValidator[signer], "Bad signer");
            last = signer;
        }

        processed[digest] = true; // 先记录，再调用外部合约
        handler.handleMessage(m.srcChainId, m.srcSender, m.payload);
    }
}
```

处理合约还要核对调用者是 `MessageReceiver`，并确认 `srcChainId` 和 `srcSender` 属于可信的源链合约。目标合约在部署时固定，不由消息指定，可以避免攻击者借桥的身份调用任意合约，Poly Network 事件正是这种情况。

### 5. 跨链的未来方向

**零知识轻客户端**：在以太坊上直接验证另一条链的大量共识签名，费用很高。零知识证明可以把验证过程压缩成一个较小的证明，IBC v2 与以太坊的连接就[采用这种方式](https://cosmos.network/blog/ibc-eureka-technical-walkthrough)。它减少了对外部签名者的依赖，但电路、轻客户端和合约升级权限仍需要审计，所用曲线的安全强度也要评估，见[零知识证明](../05_crypto/zkp.md)。

**意图与求解者**：用户签名说明想在目标链得到什么，由求解者先行垫付，再从源链取回资金。用户到账更快，等待最终性的风险由求解者承担。[ERC-7683](https://eips.ethereum.org/EIPS/eip-7683) 正在为这类协议定义通用接口，目前仍是草案。

**跨链 MEV**：同时参与多条链排序的机构可以利用链间价差和消息延迟获利。应用可以设置最低成交量、价格上限和有效期，并避免公开暴露大额订单。

### 总结

选择跨链方案时，先弄清谁来证明源链事件，再看失败时损失由谁承担。需要重点比较：

- **安全性**：验证方式、门槛、验证者的独立性和升级权限；
- **资产形式**：原生资产、包装资产还是流动性池中的资产；
- **延迟与成本**：源链最终性、证明费用和目标链执行费用；
- **失败处理**：超时、重试、退款和限额是否明确。
