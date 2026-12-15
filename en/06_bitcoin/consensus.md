## Consensus Mechanisms

The Bitcoin network is completely open, and anyone can join anonymously. The stability of its consensus protocol and its resistance to attack are therefore critical.

The Bitcoin blockchain uses proof of work (PoW) to reach consensus. Cynthia Dwork and Moni Naor first proposed the core idea in their 1993 paper “Pricing via Processing or Combatting Junk Mail.” In 1997, Adam Back presented a concrete implementation based on SHA-1 in [Hashcash](http://www.hashcash.org/). In 1998, [B-money](http://www.weidai.com/bmoney.txt) adopted the idea in its design for a decentralized currency.

Some of the best-known consensus protocols in the Proof of X family today are PoW, PoS, and DPoS. All use economic penalties to deter malicious participation.

### Proof of Work

Bitcoin adapts the puzzle used in Hashcash. Miners vary a number called the *nonce* and other inputs until the resulting block header hash falls at or below the target. Finding a qualifying hash typically takes many attempts, but verifying it requires little work. A solution provides statistical evidence of the work expended.

Miners broadcast their blocks, and full nodes verify them. If two valid blocks extend the same parent, the chain temporarily forks. Each node follows the valid branch with the most cumulative work.

A miner’s chance of finding the next block depends on its share of the network’s hash rate. A participant with a sustained majority can generally extend its own valid branch faster than the rest of the network. This is the basis of a *51% attack*.

Competing in PoW incurs substantial costs for hardware, electricity, maintenance, and other expenses. For anyone who fails to be the first to find a valid nonce, those expenses become sunk costs. This also ensures that anyone attempting to disrupt the network faces a substantial financial cost. Some have proposed crediting a fraction of the work done by miners who find a solution later toward the next round.

A supermarket checkout illustrates why miners tend to converge on one branch.

![Two competing branches and a newcomer choosing which to extend](_images/pow.png)

Suppose shoppers must form one line at the checkout. If a second line splits off, the manager honors the line whose shoppers have spent the most time waiting in total. Everyone else has to queue again. The newcomer in yellow would choose the green line if it represents more waiting time. Miners face a similar incentive to extend the valid branch with the most cumulative work.

The rule favoring the chain with the most cumulative work improves resistance to attack at the cost of wasting computation on blocks that never become part of the active chain. Some proposed improvements build on the proof-of-work chain by introducing a tree structure to increase overall transaction throughput. Examples include the GHOST protocol (“Secure high-rate transaction processing in bitcoin”) and the Conflux algorithm (“Scaling Nakamoto Consensus to Thousands of Transactions per Second”).

### Proof of Stake

Sunny King and Scott Nadal first proposed proof of stake (PoS) in the Peercoin white paper in August 2012. They subsequently implemented it in [Peercoin](https://www.peercoin.net/) (originally called PPCoin). PoS resembles a shareholder system. The larger a participant's stake, the more likely that participant is to earn the right to record transactions and the stronger the incentive to keep the network running properly.

In a typical PoS system, participants commit tokens as collateral. The stake influences who can propose or vote on blocks. Honest participants can earn rewards and transaction fees. Some protocol violations can cost them part of their stake, a penalty known as *slashing*. This approach avoids the computational race of proof of work.

The relevant thresholds depend on the protocol. Byzantine fault-tolerant systems such as Tendermint assume that less than one-third of voting power is faulty. In Ethereum’s Gasper protocol, finalizing conflicting checkpoints would require at least one-third of the stake to violate rules that carry slashing penalties.

Finalization requires votes representing at least two-thirds of the stake. If more than one-third stops voting, finalization stalls. Ethereum’s *inactivity leak* gradually reduces the effective weight of inactive validators, allowing the active validators to regain a two-thirds majority.

In delegated proof of stake (DPoS), stakeholders elect a smaller group of delegates to produce blocks on their behalf.

In August 2017, Aggelos Kiayias and colleagues from the University of Edinburgh and the University of Connecticut proposed the Ouroboros blockchain consensus protocol in their paper “Ouroboros: A Provably Secure Proof-of-Stake Blockchain Protocol.” Under this protocol, honest behavior can constitute an approximate Nash equilibrium. Ouroboros is considered the first provably secure PoS protocol.
