# 区块链技术指南

理解分布式记账，从比特币和以太坊读到企业级 Fabric 应用。

**[在线阅读](https://baohua.ai/books/blockchain_guide/)** · [English edition](https://baohua.ai/books/blockchain_guide/en/) · [GitBook 阅读](https://yeasy.gitbook.io/blockchain_guide) · [全书目录](https://github.com/yeasy/blockchain_guide/blob/master/SUMMARY.md) · [下载 PDF](https://github.com/yeasy/blockchain_guide/releases/latest) · [进阶阅读](#jin-jie-yue-du)

## 从哪里开始

- **[先搞懂基本原理](02_overview/README.md)** · 从分布式记账读到[比特币如何完成交易](06_bitcoin/design.md)。
- **[想写智能合约](07_ethereum/smart_contract_labs.md)** · 了解[以太坊的核心概念](07_ethereum/concept.md)，再用 Remix 部署并调用合约。
- **[想搭建企业联盟链](09_fabric_deploy/start_docker.md)** · 启动 Fabric 网络，[部署链码并验证跨组织转账](10_fabric_op/chaincode_v2.md)。

## 关于本书

本书面向想了解区块链原理与实际应用的读者。没有技术背景的读者可以先读基本概念和应用场景，开发者可以从以太坊或 Fabric 的章节开始。

<img src="_images/open-source-cover.jpg" width="150" alt="《区块链技术指南》开源版封面">

<a name="zheng-shi-chu-ban"></a>
<a name="jin-jie-yue-du"></a>

## 进阶阅读

**《区块链原理、设计与应用》第 2 版**

正式出版，部分主题有更深入的讲解。

[京东图书](https://item.jd.com/12935394.html) · [豆瓣电子书](https://read.douban.com/ebook/156307759/) · 机械工业出版社 · [第 2 版勘误](https://github.com/yeasy/blockchain_guide/wiki/%E3%80%8A%E5%8C%BA%E5%9D%97%E9%93%BE%E5%8E%9F%E7%90%86%E3%80%81%E8%AE%BE%E8%AE%A1%E4%B8%8E%E5%BA%94%E7%94%A8%E3%80%8B2%E7%89%88%E5%8B%98%E8%AF%AF%E8%A1%A8)

<img src="_images/blockchain_book2.png" width="165" alt="《区块链原理、设计与应用》第 2 版封面">

<details>

<summary>全书结构</summary>

- **基础与应用（第 1–3 章）** · 介绍区块链的起源、定义和关键挑战，并从[典型应用场景](https://yeasy.gitbook.io/blockchain_guide/03_scenario)考察金融、溯源、政务和失败案例。
- **核心机制（第 4–5 章）** · 学习[分布式系统核心技术](https://yeasy.gitbook.io/blockchain_guide/04_distributed_system)中的一致性和共识，再读[密码学与区块链安全](https://yeasy.gitbook.io/blockchain_guide/05_crypto)。
- **公链与企业实践（第 6–12 章）** · 探索比特币、以太坊和 Web3，从[超级账本](https://yeasy.gitbook.io/blockchain_guide/08_hyperledger)了解 Fabric 的权限、通道和背书机制，并练习链码开发。
- **架构与前沿（第 13–15 章）** · 读完基础和核心机制后，从 [Fabric 架构与设计](https://yeasy.gitbook.io/blockchain_guide/13_fabric_design)了解高可用、高性能账本的设计，再读[区块链服务平台](https://yeasy.gitbook.io/blockchain_guide/14_baas)和[前沿趋势](https://yeasy.gitbook.io/blockchain_guide/15_frontiers)。

</details>

## 学习路线图

```mermaid
graph LR
    Start[区块链学习入口] --> Ch1[第1章：区块链的诞生]

    Ch1 --> Role1["技术入门者<br/>第1-3章 → 第6章"]
    Ch1 --> Role2["以太坊开发者<br/>第1-2章 → 第7章 → 第12章"]
    Ch1 --> Role3["企业级应用者<br/>第1-2章 → 第8-11章 → 第13章"]
    Ch1 --> Role4["架构师<br/>第1-5章 → 第13-15章"]

    Role1 --> End1["掌握基础概念"]
    Role2 --> End2["智能合约开发"]
    Role3 --> End3["搭建企业方案"]
    Role4 --> End4["系统设计与创新"]
```

<details>

<summary>本地预览与 PDF 预览版</summary>

使用 [mdPress](https://github.com/yeasy/mdpress) 在仓库根目录启动本地预览，再打开 `http://localhost:9000`。

```bash
brew install --cask yeasy/tap/mdpress-cli
mdpress-cli serve
```

[默认分支 PDF 预览版](https://github.com/yeasy/blockchain_guide/releases/download/preview-pdf/blockchain_guide.pdf)随主线更新，正式版本以发布页为准。

</details>

## 延伸阅读

<details>

<summary>系列图书</summary>

| 书名 | 与本书的关系 |
|------|------------|
| [《Docker 从入门到实践》](https://baohua.ai/books/docker_practice/) | 区块链节点的容器化部署与运维实践 |
| [《大模型安全权威指南》](https://baohua.ai/books/ai_security_guide/) | 密码学、安全攻防与区块链安全共通 |
| [《智能体 AI 权威指南》](https://baohua.ai/books/agentic_ai_guide/) | AI 智能体与区块链结合的前沿探索 |
| [《零基础学 AI》](https://baohua.ai/books/ai_beginner_guide/) | AI 基础入门，理解 AI + Web3 融合趋势 |

</details>

## 反馈与贡献

欢迎 [参与维护项目](contribute.md)。

* [修订记录](revision.md)
* [贡献者名单](https://github.com/yeasy/blockchain_guide/graphs/contributors)

<details>

<summary>读者交流与支持</summary>

区块链技术讨论 QQ 群

* QQ 群  IV：364824846（可加）
* QQ 群 III：414919574（已满）
* QQ 群  II：523889325（已满）
* QQ 群   I：335626996（已满）

感谢支持本书，欢迎请作者喝一杯咖啡。

<img src="_images/coffee.jpeg" width="160" alt="请作者喝咖啡的二维码">

[查看《区块链技术指南》的 Star History](https://star-history.com/#yeasy/blockchain_guide&Date)。

</details>

## 许可证

本书采用 [CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/) 许可证。

您可以自由分享和演绎，但需署名、非商业使用、相同方式共享。
