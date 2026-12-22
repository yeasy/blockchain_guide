## 共识机制

比特币网络完全开放，任何人都可以匿名接入，因此共识协议的稳定性和抗攻击能力十分关键。

比特币采用工作量证明（Proof of Work，PoW）达成共识。其核心思想由 Cynthia Dwork 和 Moni Naor 在 1993 年发表的论文《Pricing via Processing or Combatting Junk Mail》中提出。1997 年，Adam Back 在 [Hashcash](http://www.hashcash.org/) 中给出基于 SHA-1 的实现。1998 年，Wei Dai 的 [B-money](http://www.weidai.com/bmoney.txt) 设想通过解答计算难题来发行货币。

此外，常见的机制还有 PoS 和 DPoS。它们都依靠经济激励约束参与者的行为，不同协议的比较见[共识算法](../04_distributed_system/algorithms.md)。

### 工作量证明

矿工要找到使区块头 Hash 值不大于目标值的数值，过程见“挖矿过程”一节。寻找通常要尝试很多次，验证却很容易，因此合格的结果可以从概率上证明矿工付出了相应的工作量。

矿工广播新区块，全节点逐一验证。如果两个有效区块接在同一个父区块之后，链会暂时分叉（Fork），各节点遵循累计工作量最大的有效分支。

矿工找到下一个区块的概率取决于其算力占全网的比例。长期掌握多数算力的参与者，延长自己分支的速度通常会超过其他矿工，这就是 `51%` 攻击的由来。

参与竞争需要投入硬件、电力、维护等成本，没有率先找到结果的矿工只能承担沉没成本。恶意破坏网络的人同样要付出这些成本。

超市排队的例子可以说明，矿工为什么会收敛到同一条分支。

![新到的顾客加入累计等待时间更长的 A 队，矿工同样接在累计工作量更大的分支 A 之后继续挖矿](_images/pow.svg)

假定超市付款时只能排成一队。如果有人另排一队，管理员只认可累计等待时间最长的队伍，其他人必须重新排队。图中新到的顾客看到 A 队累计等待的时间更长，就会选择 A 队。矿工同样倾向于延长累计工作量最大的有效分支。

这一规则提高了抗攻击能力，代价是未进入该分支的区块所耗费的计算被浪费。一些改进方案设法利用这些区块，以提高交易吞吐率，如按子树的工作量选择分支的 GHOST 协议（《Secure high-rate transaction processing in bitcoin》），以及用有向无环图组织区块的 Conflux（《Scaling Nakamoto Consensus to Thousands of Transactions per Second》）。

### 权益证明

权益证明（Proof of Stake，PoS）的设想 2011 年已在比特币社区讨论。2012 年 8 月，Sunny King 和 Scott Nadal 发表 PPCoin 白皮书，随后推出 [Peercoin](https://www.peercoin.net/)，用 PoW 完成初始发行，用 PoS 维护网络安全。

在典型的 PoS 系统中，参与者质押代币，质押的多少影响提议区块和投票的机会。诚实的参与者可以获得奖励和交易费；违反某些协议规则则可能损失部分质押，这种惩罚称为罚没（Slashing）。PoS 因此不需要工作量证明那样的算力竞赛。

安全门槛取决于具体协议。Tendermint 等拜占庭容错协议假设故障的投票权少于 1/3。在以太坊的 Gasper 协议中，要让两个冲突的检查点同时被最终确定，至少 1/3 的质押必须违反罚没规则。

最终确定需要至少 2/3 的质押投票。如果超过 1/3 的质押停止投票，最终确定就会停滞。这时，以太坊的“非活跃惩罚”（Inactivity Leak）会逐步削减未投票者的质押，直到活跃方重新占到 2/3。

委托权益证明（Delegated Proof of Stake，DPoS）由持币者投票选出少数代表，代为出块。

2017 年 8 月，Aggelos Kiayias 等学者在 CRYPTO 会议上发表论文[《Ouroboros: A Provably Secure Proof-of-Stake Blockchain Protocol》](https://eprint.iacr.org/2016/889)。作者称 Ouroboros 是首个具有严格安全保证的 PoS 区块链协议，并证明在其奖励机制下，诚实行为构成近似纳什均衡。
