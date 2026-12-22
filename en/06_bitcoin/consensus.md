## Consensus

The Bitcoin network is completely open, and anyone can join anonymously. The stability of its consensus protocol and its resistance to attack are therefore critical.

The Bitcoin blockchain uses proof of work (PoW) to reach consensus. Cynthia Dwork and Moni Naor first proposed the core idea in their 1993 paper “Pricing via Processing or Combatting Junk Mail.” In 1997, Adam Back presented a concrete implementation based on SHA-1 in [Hashcash](http://www.hashcash.org/). In 1998, Wei Dai’s [B-money](http://www.weidai.com/bmoney.txt) proposed creating money by solving computational problems.

Other common mechanisms include PoS and DPoS. All of them rely on economic incentives to influence participants’ behavior. For a comparison, see [Consensus Algorithms](../04_distributed_system/algorithms.md).

### Proof of Work

Miners look for inputs that make the block header hash fall at or below the target, as the section on mining explains. Finding a qualifying hash typically takes many attempts, but verifying it requires little work. A solution provides statistical evidence of the work expended.

Miners broadcast their blocks, and full nodes verify them. If two valid blocks extend the same parent, the chain temporarily forks. Each node follows the valid branch with the most cumulative work.

A miner’s chance of finding the next block depends on its share of the network’s hash rate. A participant with a sustained majority can generally extend its own valid branch faster than the rest of the network. This is the basis of a *51% attack*.

Competing in PoW incurs substantial costs for hardware, electricity, maintenance, and other expenses. For anyone who fails to be the first to find a valid nonce, those expenses become sunk costs. Anyone attempting to disrupt the network faces the same costs.

A supermarket checkout illustrates why miners tend to converge on one branch.

![A newcomer joins line A, which represents more waiting time. In the same way, miners extend branch A, which has more cumulative work.](_images/pow.svg)

Suppose shoppers must form one line at the checkout. If a second line splits off, the manager honors the line whose shoppers have spent the most time waiting in total. Everyone else has to queue again. The newcomer in the figure chooses line A, which represents more waiting time. Miners face a similar incentive to extend the valid branch with the most cumulative work.

The rule favoring the chain with the most cumulative work improves resistance to attack at the cost of wasting computation on blocks that never become part of the active chain. Some proposals make use of those blocks to increase transaction throughput. The GHOST protocol (“Secure high-rate transaction processing in bitcoin”) chooses branches by the work in their subtrees. Conflux (“Scaling Nakamoto Consensus to Thousands of Transactions per Second”) organizes blocks as a directed acyclic graph.

### Proof of Stake

The Bitcoin community was already discussing proof of stake (PoS) in 2011. In August 2012, Sunny King and Scott Nadal published the PPCoin white paper and went on to launch [Peercoin](https://www.peercoin.net/), which used PoW for initial issuance and PoS to secure the network.

In a typical PoS system, participants commit tokens as collateral. The stake influences who can propose or vote on blocks. Honest participants can earn rewards and transaction fees. Some protocol violations can cost them part of their stake, a penalty known as *slashing*. This approach avoids the computational race of proof of work.

The relevant thresholds depend on the protocol. Byzantine fault-tolerant systems such as Tendermint assume that less than one-third of voting power is faulty. In Ethereum’s Gasper protocol, finalizing conflicting checkpoints would require at least one-third of the stake to violate rules that carry slashing penalties.

Finalization requires votes representing at least two-thirds of the stake. If more than one-third stops voting, finalization stalls. Ethereum’s *inactivity leak* gradually reduces the effective weight of inactive validators, allowing the active validators to regain a two-thirds majority.

In delegated proof of stake (DPoS), stakeholders elect a smaller group of delegates to produce blocks on their behalf.

In August 2017, Aggelos Kiayias and colleagues presented the paper [“Ouroboros: A Provably Secure Proof-of-Stake Blockchain Protocol”](https://eprint.iacr.org/2016/889) at the CRYPTO conference. The authors describe Ouroboros as the first PoS blockchain protocol with rigorous security guarantees. They also prove that honest behavior is an approximate Nash equilibrium under its reward mechanism.
