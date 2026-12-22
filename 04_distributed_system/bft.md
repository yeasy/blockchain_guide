## 拜占庭问题与算法

拜占庭问题（Byzantine Problem）又叫拜占庭将军问题（Byzantine Generals Problem），讨论的是在少数节点可能作恶（例如伪造消息）的情况下，如何达成共识。能够应对这种情况的共识算法称为拜占庭容错（Byzantine Fault Tolerance，BFT）算法。

### 两将军问题

拜占庭问题提出之前，学术界已经注意到不可靠通信带来的困难。1975 年的论文《Some constraints and tradeoffs in the design of network communications》讨论了类似的情形，Jim Gray 在 1978 年将其表述为两将军问题：两个将军必须同时进攻才能取胜，只能通过信使约定，而信使可能在途中丢失，怎样保证双方行动一致？

答案是无法保证。假设存在可行的协议，取其中消息数最少的一个。它的最后一条消息丢失后，双方仍须行动一致，说明这条消息是多余的，与“消息数最少”矛盾。

两将军问题的困难来自消息丢失。FLP 不可能原理的前提则不同，它假设消息可靠送达，但系统完全异步，并且允许一个进程崩溃。

### 拜占庭问题

拜占庭问题由 Leslie Lamport、Robert Shostak 和 Marshall Pease 在 1982 年的论文《[The Byzantine Generals Problem](https://lamport.azurewebsites.net/pubs/byz.pdf)》中提出。拜占庭军队的几位将军率部驻扎在敌城之外，只能通过信使商定共同的作战计划。其中可能有叛徒，他们会向不同的将军发送不同的消息，试图干扰其他人达成一致。将军对应系统中的节点，叛徒对应拜占庭节点。

论文将问题归结为一名司令向其他副官下达命令，并要求满足两个条件：所有忠诚的副官执行相同的命令；如果司令是忠诚的，忠诚的副官都执行他下达的命令。论文还假设消息缺失可以被检测出来，因此讨论的是同步系统。

如果系统中的节点都由同一机构管理，通常不需要考虑拜占庭错误。但在允许匿名参与的系统（如比特币）中，或者欺诈可能造成巨大损失时（如金融系统），就必须防范。

### 问题的解决

设节点总数为 N，叛徒数为 F。如果消息不带签名（论文称为“口头消息”），只有当 N >= 3F + 1 时，问题才有解。三位作者在 1980 年的论文《Reaching Agreement in the Presence of Faults》中已经证明了这一界限。

先看 N = 3，F = 1 时为什么无解。假设副官甲是忠诚的，他从司令处收到“进攻”，又听副官乙说“司令给我的命令是撤退”。这时有两种可能：

* 司令忠诚，副官乙是叛徒，谎报了命令。甲必须执行“进攻”；
* 司令是叛徒，对甲说“进攻”，对乙说“撤退”，副官乙只是如实转述。

两种情况下，甲收到的消息完全相同，只能作出同样的选择，即“进攻”。同理，在第二种情况下，副官乙会选择“撤退”。两名忠诚的副官行动不一致，问题无解。

更一般地，如果 N <= 3F 时有解，就可以让三位将军各自模拟至多 F 个节点，从而得到三位将军容忍一个叛徒的方案，与上面的结论矛盾。

当 N >= 3F + 1 时，1982 年的论文给出了递归的解法：每个副官把收到的命令转告其他副官，再对各方转述的结果取多数，逐层递归以识别谎言。这一算法需要 F + 1 轮消息交换。

如果消息带有无法伪造的签名，叛徒就不能篡改别人的命令。此时在同步系统中，无论有多少叛徒，忠诚的将军都能达成一致。

实际网络的延迟往往没有已知的上界。在[部分同步系统](https://groups.csail.mit.edu/tds/papers/Lynch/jacm88.pdf)中，即使有签名，仍然需要 N >= 3F + 1。原因是节点无法区分对方是故障还是响应较慢，只能在收到 N - F 个应答后就作出决定。没有应答的 F 个可能都是忠诚节点，而应答者中可能混有 F 个叛徒。要让忠诚节点仍占多数，就需要 (N - F) - F > F，即 N > 3F。因此，至少要有 4 个节点，才能容忍 1 个拜占庭节点。

### 拜占庭容错算法

早期的拜占庭容错算法大多假设系统是同步的，或者运行过慢。后续的代表性工作包括《Optimal Asynchronous Byzantine Agreement》（1992 年）、《Fully Polynomial Byzantine Agreement for n>3t Processors in t+1 Rounds》（1998 年）等。

1999 年，Miguel Castro 和 Barbara Liskov 在论文《[Practical Byzantine Fault Tolerance](https://css.csail.mit.edu/6.824/2014/papers/castro-practicalbft.pdf)》中提出实用拜占庭容错算法（PBFT），可以在互联网这样的异步环境中实际使用，后来的许多 BFT 算法都以它为基础。要容忍 f 个拜占庭副本，PBFT 至少需要 3f+1 个副本。它的安全性不依赖时间假设；存活性则要求消息延迟不会无限增长，这样视图切换最终能够选出正常的主节点。

PBFT 采用数字签名、消息认证码和摘要来防止消息被伪造或篡改。算法的基本过程如下：

* 副本按编号轮流担任主节点。同一主节点任职的时期称为一个视图（View），视图编号对副本总数取模，就是该视图主节点的编号。
* 客户端将请求 `<REQUEST,operation,timestamp,client>` 发送给主节点，由主节点在所有副本之间发起共识。如果客户端迟迟没有收到应答，就向所有副本广播请求，从节点会将其转交给主节点。
* 各副本执行请求后，将结果 `<REPLY,view,timestamp,client,id_node,response>` 直接返回给客户端。客户端收到至少 f+1 个来自不同副本的相同结果后，即可采信。

共识过程包括三个阶段：预准备（Pre-Prepare）、准备（Prepare）和提交（Commit）。预准备和准备阶段确保同一视图内的请求顺序一致，准备和提交阶段确保已提交的请求在不同视图之间顺序一致。

* 预准备阶段：主节点为请求分配序号 n，向各从节点发送经过签名的预准备消息 `<<PRE-PREPARE,view,n,digest>,message>`。其中 message 是客户端的请求，digest 是它的摘要。请求本身可以通过其他方式传送。
* 准备阶段：从节点检查预准备消息的签名、视图、序号和摘要。如果合法，就向其他副本发送准备消息 `<PREPARE,view,n,digest,id>` 并签名。节点拥有合法的预准备消息，并集齐来自不同从节点的 2f 个匹配的准备消息（从节点自己发出的也计入）后，就进入已准备状态。这说明包括主节点在内的 2f+1 个副本都认可了这一序号分配。
* 提交阶段：进入已准备状态的节点广播提交消息 `<COMMIT,view,n,digest,id>` 并签名。节点集齐来自不同副本（可以包括自己）的 2f+1 个匹配的提交消息，并且已经执行完所有序号更小的请求后，就可以执行该请求。

下图以 4 个节点（f = 1）为例，从节点 3 发生故障，没有发送消息，其余三个节点仍能完成共识。

![PBFT 的三个阶段：4 个节点中有 1 个故障时，请求仍能执行](_images/pbft_phases.svg)

正常情况下，处理每个请求的消息数随副本数的平方增长。与只处理崩溃故障的 Raft 相比，PBFT 不假设主节点可靠，因此增加了副本之间的准备和提交交互。如果主节点作恶或停止响应，副本在超时后切换视图，更换主节点。PBFT 还通过检查点（checkpoint）机制同步节点状态，并清理本地日志。

### 新的解决思路

PBFT 的通信量随节点数的平方增长，参与者也需要事先确定，难以直接用于大规模的公有链。后续工作从不同方向加以改进。

2014 年，斯坦福大学的 Christopher Copeland 和 Hongxia Zhong 在《Tangaroa: a byzantine fault tolerant raft》中提出，在 Raft 算法的基础上借鉴 PBFT 的签名、恶意领导者检测、选举校验等机制，以容忍拜占庭错误。Kadena 早期的共识实现受到了它的启发。不过，[后来的分析](https://arxiv.org/abs/1707.01873)指出，Tangaroa 既不能保证安全性，也不能保证存活性。

2017 年，康奈尔大学的 Rafael Pass 和 Elaine Shi 在论文《The Sleepy Model of Consensus》中研究了大量节点可能随时离线的场景，给出的协议只要求在线节点中诚实者占多数。

同年，MIT 计算机科学与人工智能实验室（CSAIL）的 Yossi Gilad 和 Silvio Micali 等人在论文《[Algorand: Scaling Byzantine Agreements for Cryptocurrencies](https://people.csail.mit.edu/nickolai/papers/gilad-algorand-eprint.pdf)》中提出拜占庭共识协议 BA\*。它利用可验证随机函数（Verifiable Random Function，VRF），按账户余额加权，随机抽选少量用户来提议区块和投票，避免全网直接参与共识。论文的实验结果显示，其吞吐量达到比特币的 125 倍。

2018 年，清华大学的 Chenxing Li 等人在论文《[Scaling Nakamoto Consensus to Thousands of Transactions per Second](https://arxiv.org/abs/1805.03870)》中提出 Conflux 协议。它面向公有链，用有向无环图组织并发产生的区块，并采用 GHOST 规则选择主链。在最多 2 万个全节点的实验中，其吞吐量相当于每秒约 6400 笔比特币交易。

2019 年正式发表的 [HotStuff](https://arxiv.org/abs/1803.05069) 由康奈尔大学和 VMware Research 的 Maofan Yin 等人提出。它由主节点收集投票，并用门限签名合并，将每次决定的通信量从 PBFT 的 O(n²) 降低到 O(n)，更换主节点时也保持线性；同时，网络恢复稳定后，共识的速度只取决于实际延迟。Facebook 的 Libra 项目（后更名为 Diem，2022 年出售资产并终止）采用了以 HotStuff 为基础的共识。Aptos 使用的 AptosBFT 则借鉴了 HotStuff 的改进版本 [Jolteon](https://arxiv.org/abs/2106.10362)，后者允许更换主节点时使用平方级通信量，以减少正常情况下的延迟。

另一类算法让多个验证者并行提议区块，再根据区块之间的有向无环图确定顺序，例如 [Narwhal 和 Tusk](https://arxiv.org/abs/2105.11827)、Bullshark，以及 Sui 采用的 [Mysticeti](https://docs.sui.io/develop/sui-architecture/consensus)。

比特币则采用工作量证明（Proof of Work，PoW），从两个角度应对大规模场景下的拜占庭容错问题。首先，工作量证明提高了提出区块的成本，限制了区块的平均产生速率。其次，节点在已验证的有效链中选择累计工作量最大的链，提供概率性的最终性。诚实算力占多数时，交易被撤回的概率会随确认数增加而下降。

### Tendermint BFT

Tendermint 由 Jae Kwon 在 2014 年提出，是最早应用于区块链的 BFT 共识算法之一。它借鉴了 PBFT 的核心思想，并针对区块链场景作了调整：

* **确定性最终性**：区块一旦提交即为最终结果，无需等待后续区块确认；
* **轮流提议**：验证者按投票权加权轮流提议区块；
* **应用区块链接口（ABCI）**：将共识引擎与应用逻辑解耦，开发者可以用任意编程语言编写应用；
* **容错能力**：能容忍投票权合计少于 1/3 的拜占庭验证者。

其最初的实现 Tendermint Core 已由分支项目 [CometBFT](https://github.com/cometbft/cometbft) 接续，后者是 Cosmos 生态的主要共识引擎。

### 共识算法对比

| 算法 | 容错类型 | 可容忍的故障比例 | 每次决定的通信量 | 最终性 | 代表应用 |
|------|---------|-------------|-----------|--------|---------|
| Paxos/Raft | 崩溃容错 | 节点数 < 1/2 | O(n) | 确定性 | etcd、Hyperledger Fabric |
| PBFT | 拜占庭容错 | 节点数 < 1/3 | O(n²)，换主 O(n³) | 确定性 | Hyperledger Fabric 0.6（3.0 起可选用[同源的 SmartBFT](https://hyperledger-fabric.readthedocs.io/en/latest/orderer/ordering_service.html)） |
| Tendermint | 拜占庭容错 | 投票权 < 1/3 | O(n²) | 确定性 | Cosmos |
| HotStuff | 拜占庭容错 | 节点数 < 1/3 | O(n) | 确定性 | Diem（已终止） |
| Nakamoto（PoW） | 拜占庭容错 | 算力 < 1/2 | 全网广播区块 | 概率性 | Bitcoin |
| Gasper（PoS） | 拜占庭容错 | 质押权益 < 1/3 | 全网广播区块和投票 | 先概率性，后确定性 | Ethereum |

*注：PBFT、Tendermint 和 HotStuff 的通信量[以传输的签名或消息认证码数量计](https://arxiv.org/abs/1803.05069)，其中 HotStuff 使用门限签名。PoW 的容错比例以网络延迟远小于出块间隔为前提。*
