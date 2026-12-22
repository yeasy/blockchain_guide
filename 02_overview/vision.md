## 趋势与展望

关于区块链技术发展趋势的争论，自其诞生之日起就从未停息。现代计算技术的演变史或许能提供一些启发。

![现代计算技术的演变史，笔者于某次技术交流会中提出](_images/computing_history.png)

以云计算为代表的现代计算技术，其发展历史上有若干重要的时间点和事件：

* 1969 - ARPANET（Advanced Research Projects Agency Network）：现代互联网的前身，由美国高级研究计划署（Advanced Research Projects Agency）资助建设，早期使用 NCP 协议，难以连接不同类型的计算机网络；
* 1974 - TCP：Vint Cerf（温顿·瑟夫）与 Robert E. Kahn（罗伯特·卡恩）发表《A Protocol for Packet Network Intercommunication》，奠定后来 TCP/IP 协议族的基础；
* 1983 - Internet：ARPANET 在 1983 年 1 月 1 日切换到 TCP/IP，现代互联网由此进入统一协议阶段；
* 1989 - WWW：早期互联网的应用主要包括 Telnet、FTP、Email 等。Tim Berners-Lee（蒂姆·伯纳斯-李）提出的万维网（World Wide Web）推动了互联网的普及和业务的快速扩张；
* 1999 - Salesforce：Salesforce 成立，开始通过互联网提供企业级软件服务；
* 2006 - AWS EC2：亚马逊推出弹性计算云 EC2，按需提供计算资源，成为云计算服务的代表；
* 2013 - Cognitive：以 IBM Watson 为代表的认知计算开始进入商业领域；
* 2023 - GenAI：2022 年 11 月发布的 ChatGPT 带动生成式 AI 爆发，通用型 AI 应用进入大众视野；通用人工智能（AGI）仍是研究和产业界持续争论的远期目标。

从这段历史中，可以看出三点规律。

首先，**技术发展往往一波接着一波。** 上述事件的间隔从 5 年到 10 年不等。一项技术若不能持续突破，就可能被新的技术取代。自比特币网络 2009 年 1 月上线以来，区块链技术先后经历了 2017 年的 ICO 狂潮、2020 年的 DeFi Summer 和 2024 年 Layer 2 网络的快速增长。

其次，**最早出现的未必能成功。** 创新如果过早推出，缺乏合适的环境，也难以成长。例如，1989 年成立的 DigiCash 很早就提供电子现金，却在 1998 年破产，创始人 David Chaum 后来[认为](https://en.wikipedia.org/wiki/DigiCash)，它进入市场时，电子商务还没有与互联网充分融合。技术创新必须立足于需求，过早过晚都会错失良机。

最后，**事物的发展往往是延续的、长期的。** 新生事物大多不是凭空而生，往往是解决了前人未能解决的问题，或是遇到了新的场景。目前，区块链技术正尝试与 **AI（智能体经济）**、**DePIN（去中心化物理基础设施）** 和 **RWA（现实世界资产）** 等方向结合。

![坚持还是放弃？](_images/near_dream.jpg)

目前，区块链在金融相关领域的应用相对成熟，其他方向大多仍处于初步实践阶段。即使在金融领域，从验证到生产也需要较长时间。2018 年 3 月，环球同业银行金融电讯协会（Society for Worldwide Interbank Financial Telecommunication，SWIFT）公布了基于 Hyperledger Fabric 1.0 的 Nostro 账户对账概念验证（PoC）结果。34 家银行参与的这项验证表明，分布式账本可以满足自动化实时流动性监控和对账所需的部分业务功能；但报告同时指出，要支撑大规模、任务关键型的全球金融基础设施，还需要解决实时流动性报告、标准接口、通道规模和技术成熟度等前提条件。2026 年 7 月，SWIFT [推出基于区块链的共享账本](https://www.theblock.co/post/407687/swift-launches-blockchain-ledger-for-tokenized-deposit-pilot-with-17-banks)，供 17 家银行试点代币化存款的跨境支付，最终结算仍通过现有系统完成。

标准化组织也在制定分布式账本相关的标准和规范，包括：

* 国际电信联盟电信标准化部门（ITU Telecommunication Standardization Sector，ITU-T）于 2017 年 5 月成立[分布式账本技术焦点组](https://www.itu.int/en/ITU-T/focusgroups/dlt/Pages/default.aspx)，研究术语、架构、应用和监管等问题。焦点组于 2019 年 8 月结束，提交了 8 份成果文件，后续标准工作由各研究组承担；
* 国际标准化组织（International Organization for Standardization，ISO）的 TC 307 技术委员会负责区块链和分布式账本标准，已发布术语（ISO 22739）、参考架构（ISO 23257）等标准；
* 电气电子工程师协会（IEEE）于 2020 年发布 IEEE 2418.2，规范区块链系统的数据格式；
* 互联网研究任务组（Internet Research Task Force，IRTF）的 [DINRG 研究组](https://www.irtf.org/dinrg.html)早期关注去中心化基础设施中的信任管理、身份管理、命名和资源发现等问题，现在主要研究互联网的集中化问题；
* 万维网联盟（World Wide Web Consortium，W3C）于 2022 年 7 月发布[去中心化标识符（DID）1.0](https://www.w3.org/TR/did-1.0/) 正式推荐标准。早年成立的区块链社区组和 Interledger Payments 社区组则已先后关闭。

不少科技企业也推出了分布式账本相关的产品或方案。这些方案多数依托云计算，以节约开发成本、方便用户使用账本服务为主要目标。分布式账本技术自身较为复杂，正确使用仍有较高的门槛。

部分企业应用已经投入生产。Polkadot、Cosmos 等项目的跨链技术也使原本孤立的区块链网络可以交换数据和资产，但不同体系之间的通用互操作仍有待解决。
