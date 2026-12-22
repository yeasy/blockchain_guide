## Byzantine Fault Tolerance

The Byzantine problem, also known as the Byzantine generals problem, asks how to reach consensus when a minority of nodes may act maliciously, for example by forging messages. Consensus algorithms that can handle this are called Byzantine fault-tolerant (BFT) algorithms.

### The Two Generals Problem

Researchers had noticed the difficulties caused by unreliable communication before the Byzantine generals problem appeared. The 1975 paper “Some Constraints and Tradeoffs in the Design of Network Communications” discussed a similar situation, which Jim Gray recast in 1978 as a problem about two generals. The generals win only if they attack at the same time. They can communicate only through messengers, who may get lost on the way. How can they be sure to act together?

They cannot. Suppose workable protocols exist, and take the one with the fewest messages. If its last message is lost, the generals must still act together, so that message is unnecessary. This contradicts the assumption that the protocol uses the fewest messages.

The difficulty here comes from lost messages. The FLP impossibility theorem has different premises. It assumes that messages are delivered reliably but that the system is fully asynchronous and one process may crash.

### The Byzantine Generals Problem

Leslie Lamport, Robert Shostak, and Marshall Pease introduced the problem in their 1982 paper [“The Byzantine Generals Problem.”](https://lamport.azurewebsites.net/pubs/byz.pdf) Several generals of the Byzantine army are camped with their troops around an enemy city and can agree on a common battle plan only by messenger. Some of them may be traitors, who send different messages to different generals to keep the others from agreeing. The generals represent the nodes in a system, and the traitors represent Byzantine nodes.

The paper reduces the problem to one in which a commander sends an order to the other generals, who act as lieutenants. Two conditions must hold. All loyal lieutenants must obey the same order, and if the commander is loyal, every loyal lieutenant must obey the order the commander sends. The paper also assumes that the absence of a message can be detected, so it deals with synchronous systems.

When a single organization runs all the nodes, Byzantine faults can usually be ignored. They must be guarded against in systems that anyone can join anonymously, such as Bitcoin, and where fraud can cause substantial losses, as in financial systems.

### Solving the Problem

Let N be the total number of nodes and F the number of traitors. If messages carry no signatures (the paper calls them “oral messages”), the problem can be solved only when N >= 3F + 1. The three authors had already proved this bound in their 1980 paper “Reaching Agreement in the Presence of Faults.”

First, consider why no solution exists for N = 3 and F = 1. Suppose lieutenant A is loyal. A receives the order “attack” from the commander, but lieutenant B says, “The commander told me to retreat.” There are two possibilities:

* The commander is loyal, and lieutenant B is a traitor who lied about the order. A must attack.
* The commander is a traitor who told A to attack and B to retreat. Lieutenant B is reporting truthfully.

A receives exactly the same messages in both cases and so must make the same choice, which is to attack. By the same reasoning, lieutenant B retreats in the second case. The two loyal lieutenants act differently, so the problem has no solution.

More generally, if a solution existed for N <= 3F, each of three generals could simulate at most F nodes. That would give three generals a way to tolerate one traitor, contradicting the result above.

For N >= 3F + 1, the 1982 paper gives a recursive solution. Each lieutenant relays the order it received to the others and takes the majority of the relayed values, applying the procedure recursively to expose lies. The algorithm needs F + 1 rounds of message exchange.

If messages carry signatures that cannot be forged, traitors cannot alter other generals’ orders. In a synchronous system, the loyal generals can then reach agreement no matter how many traitors there are.

Real networks often have no known bound on delay. In a [partially synchronous system](https://groups.csail.mit.edu/tds/papers/Lynch/jacm88.pdf), N >= 3F + 1 is required even with signatures. Because a node cannot tell whether a peer has failed or is just slow, it must decide after receiving N - F replies. The F nodes that have not replied may all be loyal, while up to F of those that have replied may be traitors. For loyal nodes to remain a majority, (N - F) - F > F must hold, that is, N > 3F. At least 4 nodes are therefore needed to tolerate 1 Byzantine node.

### Byzantine Fault-Tolerant Algorithms

Most early Byzantine fault-tolerant algorithms either assumed a synchronous system or ran too slowly. Notable later work includes “Optimal Asynchronous Byzantine Agreement” (1992) and “Fully Polynomial Byzantine Agreement for n>3t Processors in t+1 Rounds” (1998).

In 1999, Miguel Castro and Barbara Liskov introduced PBFT in their paper [“Practical Byzantine Fault Tolerance.”](https://css.csail.mit.edu/6.824/2014/papers/castro-practicalbft.pdf) It is practical to use in asynchronous environments such as the internet, and many later BFT algorithms build on it. PBFT needs at least 3f+1 replicas to tolerate f Byzantine replicas. Its safety does not depend on timing assumptions. Its liveness requires that message delays not grow without limit, so that view changes eventually select a working primary.

PBFT uses digital signatures, message authentication codes, and digests to prevent messages from being forged or altered. The algorithm works as follows:

* Replicas take turns as the primary in order of their numbers. The period during which one primary serves is called a view. The view number modulo the number of replicas gives the number of the primary for that view.
* A client sends a request `<REQUEST,operation,timestamp,client>` to the primary, which starts the consensus process among all replicas. If the client does not receive a reply in time, it broadcasts the request to all replicas, and the backups relay it to the primary.
* After executing the request, each replica sends the result `<REPLY,view,timestamp,client,id_node,response>` directly to the client. The client accepts a result after receiving at least f+1 identical copies from distinct replicas.

The consensus process has three phases: Pre-Prepare, Prepare, and Commit. The pre-prepare and prepare phases ensure that requests are ordered consistently within a view. The prepare and commit phases ensure that committed requests are ordered consistently across views.

* Pre-prepare phase: The primary assigns sequence number n to the request and sends each backup a signed pre-prepare message `<<PRE-PREPARE,view,n,digest>,message>`. Here, message is the client’s request and digest is its digest. The request itself can be sent by other means.
* Prepare phase: Each backup checks the signature, view, sequence number, and digest of the pre-prepare message. If the message is valid, the backup sends the other replicas a signed prepare message `<PREPARE,view,n,digest,id>`. A node becomes prepared once it has a valid pre-prepare message and 2f matching prepare messages from distinct backups, with a backup counting its own. This shows that 2f+1 replicas, including the primary, accept the sequence number.
* Commit phase: A prepared node broadcasts a signed commit message `<COMMIT,view,n,digest,id>`. A node can execute the request once it has 2f+1 matching commit messages from distinct replicas, possibly including its own, and has executed all requests with lower sequence numbers.

The figure below shows an example with 4 nodes (f = 1). Backup 3 is faulty and sends no messages, but the other three nodes still reach consensus.

![The three phases of PBFT: a request is still executed when 1 of 4 nodes is faulty](_images/pbft_phases.svg)

In normal operation, the number of messages per request grows with the square of the number of replicas. Unlike Raft, which handles only crash faults, PBFT does not assume that the primary is reliable, so it adds prepare and commit exchanges among replicas. If the primary acts maliciously or stops responding, the replicas time out and change views to replace it. PBFT also uses checkpoints to synchronize node state and clear local log data.

### New Approaches

PBFT’s communication grows with the square of the number of nodes, and its participants must be fixed in advance, so it is hard to use directly in large public blockchains. Later work has improved on it in several ways.

In 2014, Christopher Copeland and Hongxia Zhong of Stanford University proposed “Tangaroa: A Byzantine Fault Tolerant Raft.” It adds features from PBFT to Raft, including signatures, malicious leader detection, and election verification, to tolerate Byzantine faults. It inspired Kadena’s early consensus implementations. [Later analysis](https://arxiv.org/abs/1707.01873), however, showed that Tangaroa guarantees neither safety nor liveness.

In 2017, Rafael Pass and Elaine Shi of Cornell University studied settings in which many nodes may go offline at any time in “The Sleepy Model of Consensus.” Their protocol requires only that a majority of the online nodes be honest.

In the same year, Yossi Gilad, Silvio Micali, and colleagues at MIT’s Computer Science and Artificial Intelligence Laboratory (CSAIL) presented a Byzantine agreement protocol called BA\* in [“Algorand: Scaling Byzantine Agreements for Cryptocurrencies.”](https://people.csail.mit.edu/nickolai/papers/gilad-algorand-eprint.pdf) It uses a verifiable random function (VRF) to select a small number of users at random, weighted by account balance, to propose blocks and vote. This avoids involving the entire network directly in consensus. In the paper’s experiments, throughput reached 125 times that of Bitcoin.

In 2018, Chenxing Li and colleagues at Tsinghua University proposed Conflux in [“Scaling Nakamoto Consensus to Thousands of Transactions per Second.”](https://arxiv.org/abs/1805.03870) Designed for public blockchains, it organizes concurrently produced blocks in a directed acyclic graph (DAG) and uses the GHOST rule to select the main chain. In experiments with up to 20,000 full nodes, its throughput was equivalent to about 6,400 typical Bitcoin transactions per second.

[HotStuff](https://arxiv.org/abs/1803.05069), formally published in 2019, was developed by Maofan Yin and colleagues at Cornell University and VMware Research. The primary collects votes and combines them with threshold signatures, which reduces the communication per decision from PBFT’s O(n²) to O(n). Communication stays linear even when the primary changes. Once the network stabilizes, the speed of consensus depends only on actual delays. Facebook’s Libra project, later renamed Diem, used a consensus protocol based on HotStuff. Diem sold its assets and shut down in 2022. AptosBFT, used by Aptos, draws on [Jolteon](https://arxiv.org/abs/2106.10362), a refinement of HotStuff that allows quadratic communication when the primary changes in return for lower latency in normal operation.

Another family of algorithms lets many validators propose blocks in parallel and then derives an order from the DAG that links the blocks. Examples include [Narwhal and Tusk](https://arxiv.org/abs/2105.11827), Bullshark, and [Mysticeti](https://docs.sui.io/develop/sui-architecture/consensus), which Sui uses.

Bitcoin uses proof of work (PoW) to address Byzantine fault tolerance at scale in two ways. First, PoW raises the cost of proposing a block and limits the average rate of block production. Second, nodes select the chain with the greatest cumulative work among the valid chains they have verified, which provides probabilistic finality. When honest participants control a majority of the computing power, the probability that a transaction will be reversed decreases as confirmations accumulate.

### Tendermint BFT

Tendermint, proposed by Jae Kwon in 2014, was one of the first BFT consensus algorithms applied to blockchains. It draws on the core ideas of PBFT and adapts them to blockchains:

* **Deterministic finality**: A block is final as soon as it is committed. There is no need to wait for later blocks to confirm it.
* **Rotating proposers**: Validators take turns proposing blocks, weighted by voting power.
* **Application Blockchain Interface (ABCI)**: The interface decouples the consensus engine from application logic, so developers can write applications in any programming language.
* **Fault tolerance**: Tendermint tolerates Byzantine validators that together hold less than 1/3 of the voting power.

The original implementation, Tendermint Core, has been succeeded by its fork [CometBFT](https://github.com/cometbft/cometbft), the main consensus engine of the Cosmos ecosystem.

### Comparison of Consensus Algorithms

| Algorithm | Fault Tolerance | Faulty Fraction Tolerated | Communication per Decision | Finality | Representative Applications |
|------|---------|-------------|-----------|--------|---------|
| Paxos/Raft | Crash fault tolerance | < 1/2 of nodes | O(n) | Deterministic | etcd, Hyperledger Fabric |
| PBFT | Byzantine fault tolerance | < 1/3 of nodes | O(n²), or O(n³) when the primary changes | Deterministic | Hyperledger Fabric 0.6 (since 3.0, the [related SmartBFT](https://hyperledger-fabric.readthedocs.io/en/latest/orderer/ordering_service.html) is an option) |
| Tendermint | Byzantine fault tolerance | < 1/3 of voting power | O(n²) | Deterministic | Cosmos |
| HotStuff | Byzantine fault tolerance | < 1/3 of nodes | O(n) | Deterministic | Diem (discontinued) |
| Nakamoto (PoW) | Byzantine fault tolerance | < 1/2 of computing power | Blocks broadcast to the whole network | Probabilistic | Bitcoin |
| Gasper (PoS) | Byzantine fault tolerance | < 1/3 of staked ether | Blocks and votes broadcast to the whole network | Probabilistic, then deterministic | Ethereum |

*Note: For PBFT, Tendermint, and HotStuff, communication is [measured by the number of signatures or message authentication codes transmitted](https://arxiv.org/abs/1803.05069). HotStuff uses threshold signatures. The PoW tolerance assumes that network delay is much shorter than the block interval.*
