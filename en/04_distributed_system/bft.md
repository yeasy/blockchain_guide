## The Byzantine Generals Problem and Its Algorithms

The Byzantine problem, also known as the Byzantine generals problem, asks how to reach consensus when a minority of nodes may act maliciously and messages may be forged. Byzantine fault tolerance (BFT) concerns consensus algorithms that tolerate Byzantine faults.

### The Two Generals Problem

Researchers began discussing the two generals problem as early as 1975, before the Byzantine generals problem appeared, in “Some Constraints and Tradeoffs in the Design of Network Communications.” Two generals must use messengers to agree on whether to attack or retreat, but messengers may get lost or be intercepted by the enemy, causing messages to be lost. How can the generals reach agreement? This is a classic model of how unreliable communication prevents two parties from acquiring common knowledge. Like the FLP impossibility result, it concerns the limits of consensus. The formal FLP result, however, applies to deterministic consensus in a fully asynchronous system with reliable messaging in which one process may crash.

### The Byzantine Generals Problem

Leslie Lamport and colleagues first formally presented the Byzantine generals problem in their 1982 paper “The Byzantine Generals Problem.” It uses a fictional scenario to illustrate the consensus problem in asynchronous systems. Byzantium was the capital of the ancient Eastern Roman Empire. Given the empire’s vast territory, suppose several generals guarding its borders (the nodes in a system) must exchange messages through messengers to agree on a course of action. Some generals, however, may be traitors (faulty nodes). These traitors send different messages to different generals to disrupt consensus.

The Byzantine generals problem asks how loyal generals can agree on a course of action under these conditions.

Most distributed systems rarely require Byzantine fault tolerance, but it can be important in certain settings. Examples include systems that people can easily join anonymously, such as Bitcoin, and systems where fraud can cause substantial losses, such as financial systems.

### Solving the Problem

The paper states that, given N nodes in total and F faulty nodes, a BFT algorithm can guarantee a solution to the Byzantine generals problem only when N >= 3F + 1.

Consider the case where N = 3 and F = 1.

If the proposer is loyal, it sends a proposal, but the traitor who receives it can claim to have received the opposite order. The third general, who is loyal, receives two conflicting messages and cannot tell who the traitor is. The system cannot reach agreement.

If the proposer is the traitor, it sends conflicting proposals to the other two generals. Both receive two conflicting messages and cannot tell who the traitor is. Again, the system cannot reach agreement.

More generally, suppose the proposer is loyal and proposes the value 1. From a loyal participant’s perspective, the system contains N - F messages known to carry 1 and F messages of uncertain value. These may carry either 0 or 1, assuming the traitors do their best to disrupt agreement. Agreement is possible only when N − F > F, or N > 2F.

If the proposer is a traitor, it tries to split the N - F loyal participants by sending them conflicting proposals. A loyal participant who receives 1 sees (N - F)/2 messages carrying 1 and (N - F)/2 carrying 0. A loyal participant who receives 0 sees (N - F)/2 messages carrying 0 and (N - F)/2 carrying 1.

Another F − 1 messages have uncertain values. To reach agreement, loyal participants must evaluate the messages further. They ask others what value they received from a suspected traitor and take the majority response as that participant’s message value. This process can continue recursively.

In their 1980 paper “Reaching Agreement in the Presence of Faults,” Leslie Lamport and colleagues proved that an effective Byzantine fault-tolerant algorithm exists when traitors make up no more than 1/3 of the participants. In the worst case, it requires F+1 rounds of interaction. Conversely, if traitors make up more than 1/3 of the participants, agreement cannot be guaranteed.

Could a solution exist when more than 1/3 of the participants are traitors?

Suppose there are F traitors and L loyal participants. The traitors can deliberately return incorrect results or refuse to respond. If all F traitors remain silent, the L loyal participants can obtain the correct result by majority vote. Now suppose all F traitors submit the same malicious proposal while F of the L loyal participants are offline. The remaining L - F loyal participants cannot tell whether traitors are among those responding. A majority vote must still yield the correct result. This requires L - F > F, or L > 2F. Equivalently, N - F > 2F, so the total system size N must exceed 3F.

A Byzantine fault-tolerant system needs at least 4 nodes to guarantee consensus while tolerating a fault. With 4 nodes, at most 1 can be faulty.

### Byzantine Fault-Tolerant Algorithms

Byzantine fault-tolerant algorithms address the Byzantine generals problem. They establish consensus when network communication is reliable but nodes may fail or act maliciously.

Early discussions of Byzantine fault-tolerant algorithms date back to the 1982 paper “The Byzantine Generals Problem” by Leslie Lamport and colleagues. Many refinements followed, including “Optimal Asynchronous Byzantine Agreement” (1992) and “Fully Polynomial Byzantine Agreement for n>3t Processors in t+1 Rounds” (1998). For many years, solutions to the Byzantine generals problem were either too slow or too complex. That changed with the introduction of Practical Byzantine Fault Tolerance (PBFT).

Miguel Castro and Barbara Liskov introduced PBFT in their 1999 paper “Practical Byzantine Fault Tolerance.” The algorithm builds on earlier work, particularly Paxos-related algorithms, which is why it is also known as Byzantine Paxos. It provided the first practical Byzantine fault-tolerant state machine replication scheme for asynchronous networks that could be deployed in production systems. Its message complexity is O(n²) per view, and it has since seen widespread adoption. PBFT’s contribution was practicality. The 1998 paper “Fully Polynomial Byzantine Agreement for n>3t Processors in t+1 Rounds,” cited above, had already reduced complexity to polynomial time. PBFT guarantees safety when the number of replicas n >= 3f + 1 and at most f replicas exhibit Byzantine faults. Liveness also requires partial synchrony conditions, including eventual bounds on network delays and the ability to select a nonfaulty primary during a view change.

PBFT uses cryptographic techniques, including RSA signatures, message authentication codes, and digests, to protect messages against tampering and corruption in transit.

The algorithm works as follows:

* First, the system selects a primary by rotation or at random. The period during which the same primary remains in place is called a view.
* Within a view, a client sends a request `<REQUEST,operation,timestamp,client>` to the primary. If the client sends it to a backup, the backup can forward it to the primary. The primary broadcasts the request to all backups and coordinates consensus.
* Once all nodes have processed the request, they return the result `<REPLY,view,timestamp,client,id_node,response>` to the client. The client accepts the result as final after receiving at least f+1 identical results from distinct nodes.

The primary’s broadcast protocol has three phases: Pre-Prepare, Prepare, and Commit. The pre-prepare and prepare phases ensure that requests are sent in the correct order within a view. The prepare and commit phases preserve the order of confirmed requests across views.

* Pre-prepare phase: The primary assigns a proposal number to the client’s request and sends a signed pre-prepare message `<<PRE-PREPARE,view,n,digest>,message>` to each backup. Here, n is the sequence number the primary assigns to the request, message is the client’s request, and digest is the message digest. The purpose of this step is to assign the request a sequence number and notify the other nodes. The original request can therefore be omitted from the message and distributed to backups by other means.
* Prepare phase: On receiving a pre-prepare message, a backup checks the message, including its signature, view, and sequence number. If the message is valid, the backup sends the other nodes a signed prepare message `<PREPARE,view,n,digest,id>` that includes its own id. Nodes receiving prepare messages also check their validity. Once a node has a valid pre-prepare message and 2f matching prepare messages from distinct replicas, the equivalent of 2f+1 replicas have reached the prepared state for that view, sequence number, and digest. This step confirms that a majority of nodes have agreed on the sequence number and that the local node is ready to commit.
* Commit phase: The node broadcasts a signed commit message `<COMMIT,v,n,d,id>` to tell the other nodes that proposal number n in view v has reached the commit stage. Once the node collects at least 2f+1 verified commit messages from distinct replicas, it can execute the request.

Both PBFT and Raft use a leader to simplify normal operation, but their fault models differ. Raft handles only crash faults. PBFT makes no assumption that the primary is reliable, so backups also exchange prepare, commit, and view-change messages. If the primary acts maliciously or stalls, or if the network fails to make progress for long enough, replicas change views to select a new primary and restore liveness.

Implementations also include mechanisms such as checkpoints, which synchronize node state and clear local log data, and view changes, which select a new primary. See the paper for details.

Byzantine fault-tolerant algorithms must account for adversaries that act as disruptively as possible. This often degrades consensus performance at scale.

### New Approaches

The Byzantine generals problem is difficult because proposals are inexpensive to make, so multiple proposals may coexist at any time. In large systems, the final confirmation process is also vulnerable to disruption, making consensus difficult to reach.

In their 2014 paper “Tangaroa: A Byzantine Fault Tolerant Raft,” Christopher Copeland and Hongxia Zhong of Stanford University proposed adding features from PBFT to Raft, including signatures, malicious leader detection, and election verification. Their goal was to achieve Byzantine fault tolerance while balancing ease of implementation and robustness. The paper also inspired projects such as Kadena, which developed higher-performance Byzantine fault-tolerant algorithms.

In their 2017 paper “Algorand: Scaling Byzantine Agreements for Cryptocurrencies,” Yossi Gilad, Silvio Micali, and colleagues at MIT’s Computer Science and Artificial Intelligence Laboratory (CSAIL) addressed PBFT’s poor performance with large numbers of nodes. They proposed first selecting a small group of nodes to maintain the ledger, then using a verifiable random function (VRF) to select a leader at random. This avoids involving the entire network directly in consensus, allowing Byzantine fault-tolerant algorithms to scale to larger applications while maintaining good performance (1000+ tps).

Rafael Pass and Elaine Shi of Cornell University also explored how to preserve consensus safety in dynamic environments where many nodes are offline. In their paper “The Sleepy Model of Consensus,” they proposed Sleepy Consensus, an algorithm that guarantees Byzantine agreement when more than half of the active nodes are honest.

In 2018, Chenxing Li and colleagues at Tsinghua University proposed the Conflux consensus protocol in “Scaling Nakamoto Consensus to Thousands of Transactions per Second.” Designed for public blockchains, Conflux improves on the security of the GHOST algorithm and can theoretically achieve 6000+ tps.

In 2019, Maofan Yin and colleagues at Cornell University and VMware Research proposed an improvement to PBFT in “HotStuff: BFT Consensus with Linearity and Responsiveness.” They used the primary to simplify communication, reducing communication complexity from PBFT’s O(n²) to O(n), and unified view changes with consensus operations. Facebook adopted this work in the Libra white paper. Libra was later renamed Diem. In 2022, the Diem project sold its core assets and ceased development.

Bitcoin’s network design uses a probabilistic approach based on proof of work (PoW) to address Byzantine fault tolerance at scale in two ways.

First, proof of work raises the cost of making a proposal and limits the average rate of block production. Second, nodes select the chain with the greatest cumulative work among the valid chains they have verified. This provides probabilistic finality. When honest participants control a majority of the computing power, the probability that a chain reorganization will reverse a transaction decreases as the number of confirmations grows. Many subsequent PoX algorithms also use economic incentives to constrain participant behavior.

### Tendermint BFT

Tendermint, proposed by Jae Kwon in 2014, was one of the first practical applications of BFT consensus to blockchains. It draws on the core ideas of PBFT and introduces several important optimizations for blockchains:

*   **Deterministic finality**: A block becomes final as soon as it is committed. There is no need to wait for multiple block confirmations, in contrast to the probabilistic finality of Nakamoto consensus.
*   **Round-based proposals**: Validators take turns proposing blocks in a deterministic rotation, simplifying leader election.
*   **Application Blockchain Interface (ABCI)**: The interface decouples the consensus engine from application logic, allowing developers to build blockchain applications in any programming language.
*   **Fault tolerance**: Tendermint tolerates Byzantine faults in up to 1/3 of nodes and has a communication complexity of O(n²).

Tendermint, now renamed CometBFT, is the core consensus engine of the Cosmos ecosystem and supports hundreds of application-specific blockchains.

### Comparison of Consensus Algorithms

| Algorithm | Fault Tolerance | Fraction of Faulty Nodes Tolerated | Communication Complexity | Finality | Typical Throughput | Representative Applications |
|------|---------|-------------|-----------|--------|-----------|---------|
| Paxos/Raft | Crash fault tolerance | < 1/2 | O(n) | Deterministic | 10,000+ tps | etcd, Fabric |
| PBFT | Byzantine fault tolerance | < 1/3 | O(n²) | Deterministic | 1,000-3,000 tps | Hyperledger |
| Tendermint | Byzantine fault tolerance | < 1/3 | O(n²) | Deterministic | 1,000-10,000 tps | Cosmos |
| HotStuff | Byzantine fault tolerance | < 1/3 | O(n) | Deterministic | 3,000-10,000 tps | Diem/Aptos |
| Nakamoto (PoW) | Byzantine fault tolerance | < 1/2 | O(1) broadcast | Probabilistic | 7 tps | Bitcoin |
| Gasper (PoS) | Byzantine fault tolerance | < 1/3 | O(n) | Probabilistic → deterministic | 15-30 tps | Ethereum |

*Note: Throughput figures are indicative values for typical scenarios. Actual performance depends on factors such as network size and transaction complexity.*

BFT algorithms often have limited throughput because of the demanding conditions they must handle. One option is to relax the constraints, for example by trusting the primary during normal operation and rolling back if a problem arises. Another is to use multiple independent primaries to process requests in parallel, as in DAG-based BFT protocols such as Narwhal+Tusk/Bullshark.
