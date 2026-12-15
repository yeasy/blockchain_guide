## Frequently Asked Questions

### General Questions

**Q: Who invented blockchain, and what are its defining features?**

A: Bitcoin’s inventor, writing under the pseudonym Satoshi Nakamoto, first proposed the ideas behind blockchain in the Bitcoin white paper as the core technology supporting the Bitcoin network. Blockchain has since evolved beyond the Bitcoin project into a general-purpose foundation for distributed recordkeeping. Its defining features include decentralization and cryptographic security.

**Q: How are blockchain and Bitcoin related?**

A: Bitcoin is a digital cash application built on blockchain technology. The Bitcoin network was the first to put blockchain technology into practice and demonstrate that it worked. Since its launch in 2009, Bitcoin has served users worldwide and continues to operate without centralized management.

**Q: How are blockchains and distributed databases related?**

A: They serve very different purposes. Distributed databases manage data for applications that require high availability and scalability. Blockchains give multiple parties a trustworthy mechanism for keeping records and carrying out contracts without a central intermediary. The two technologies can work together.

**Q: What types of blockchains are there?**

A: By degree of openness, blockchain deployments fall into three categories: public, consortium, and private blockchains. By function, they include digital currency blockchains designed primarily to support digital currencies (such as Bitcoin), general-purpose blockchains that support smart contracts (such as Ethereum), and distributed ledger platforms designed for complex business applications (such as Hyperledger).

**Q: How does a blockchain ensure that no one acts maliciously?**

A: In Bitcoin, for example, nodes first validate blocks and transactions, then select the valid chain with the most cumulative work. When honest miners control a majority of the computing power, the probability that a chain reorganization will reverse a transaction decreases as confirmations accumulate. Proof of work also increases the resources required for a reorganization.

**Q: How should I design smart contracts for a blockchain?**

A: Smart contracts are applications. A monolithic architecture uses one complex, full-featured contract for a specific business application. A microservices architecture gives each contract a single responsibility and lets multiple contracts call one another to form an application. The choice ultimately depends on the business application. For flexibility, divide the application code among several smart contracts where appropriate and keep each contract as reusable as possible.

**Q: How can I view the contents of a PEM certificate?**

A: To decode and display the certificate, run `openssl x509 -noout -text -in <ca_file>`. To quickly extract the public key certified by the certificate, run `openssl x509 -noout -pubkey -in <ca_file>`.

**Q: How can I generate a public key from a private key?**

A: It depends on the cryptographic algorithm. For elliptic curve cryptography, generate the public key with `openssl ec -pubout -outform PEM -in <private_key>`.

**Q: How can I check whether a root certificate signed a certificate?**

A: Given the root certificate file <root_cafile> and the certificate file to verify <ca_to_verify>, run `openssl verify -CAfile <root_cafile> <ca_to_verify>`.

**Q: Why are collisions so rare when a hash function maps text of arbitrary length to a fixed-length digest?**

A: Hash functions such as SHA-1 can map text of any length to a relatively short, fixed-length digest. In theory, mapping a larger set to a smaller one guarantees collisions. This follows from the pigeonhole principle, regardless of the distribution of the input data.

Random collisions are extremely rare in practice for two reasons. First, the output space is enormous. SHA-1 has 2^160 possible outputs, and SHA-256 has 2^256. Second, a well-designed hash function distributes inputs as evenly as possible across the output space. By the birthday bound, finding a random collision takes on the order of 2^(n/2) attempts, or about 2^128 for SHA-256. That far exceeds the computing power available in practice.

A collision found by chance differs from one constructed deliberately. A weakness in the algorithm can let an attacker construct a collision at a cost far below the birthday bound. In 2017, the SHAttered project demonstrated a practical SHA-1 collision with a computational complexity of about 2^63.1 (see “Hash Algorithms and Digital Digests”). SHA-1 is therefore no longer suitable for applications that require collision resistance.

### Bitcoin and Ethereum

**Q: Why does Bitcoin produce only one block every 10 minutes? Couldn’t it produce blocks faster?**

A: The main consideration is fairness. Once a miner finds a new block, the news must spread throughout the global Bitcoin network. Nearby miners hear about it first and start the next round of computation. Miners farther away hear later. In the worst case, the delay can reach tens of seconds. The block interval must be long enough to give miners as equal a start as possible. Too long an interval, however, makes users wait too long for “final” transaction confirmation. About 10 minutes currently appears to be a reasonable compromise. Storage costs also matter. Ordinary nodes with modest storage capacity should be able to help maintain the network.

**Q: Why does Bitcoin limit block size? Couldn’t blocks be larger?**

A: This is another trade-off. With the average block interval fixed at 10 minutes, larger blocks can increase transaction throughput. They also raise validation costs for nodes and rapidly increase the cost of storing the entire blockchain. Under the original 1 MB limit, the network could record `1 MB/(10*60)=1.7 KB` of transaction data per second. A typical transaction takes up `0.2 ~ 1 KB`.

The “1 MB per block” limit predates SegWit. When SegWit went live in August 2017, the consensus rules switched to a block weight limit of 4,000,000 weight units. The base size, which excludes witness data, remains limited to roughly 1 MB, so actual blocks can exceed 1 MB (see “Basic Principles and Design”).

The Bitcoin community debated scaling for years. Several proposals to increase block size directly failed to gain consensus, and some designers chose to fork the chain. SegWit, which indirectly increases capacity by separating witness data, ultimately won acceptance and went live.

**Q: How are the Ethereum and Bitcoin networks related?**

A: Ethereum’s blockchain structure derives from Bitcoin’s and follows the same design principles. Ethereum also introduced many design improvements, including support for more flexible smart contracts. On September 15, 2022, Ethereum switched from PoW to PoS through The Merge. It no longer relies on proof-of-work mining to produce blocks.

### The Hyperledger Project

**Q: How does Hyperledger differ from traditional public blockchains?**

A: Hyperledger is currently the world’s largest open-source consortium blockchain project. Consortium participants can readily agree on a baseline level of trust. Enterprises also place a high priority on managing permissions for parties that access the ledger, auditing activity, and transmitting data securely and reliably. Hyperledger introduced a new architecture and design to address these complex business network requirements. It became the first open-source project in this field to see large-scale deployment and validation in enterprise settings.

**Q: Blockchains began as public networks. Why are consortium blockchains now more widely used in many settings?**

A: Before blockchain, people often relied on centralized trust mechanisms to work together. If the central mechanism failed, collaboration came to a halt. Blockchain can establish trust without an intermediary. On a public blockchain, anyone can participate in oversight, which can maximize trust. The trade-offs include low performance and limited scalability. At internet scale in particular, many technical challenges remain difficult to solve.

Consortium blockchains strike a balance between these approaches. In a multiparty consensus model, the system as a whole becomes more trustworthy as the number of independent participants grows. At the same time, the consortium’s trust assumptions allow it to use higher-performance consensus mechanisms and support permission management. Both are pressing needs for enterprises.

**Q: Why might a node using a BFT consensus algorithm fail to synchronize after going offline and rejoining the network?**

A: This can result from the design of certain algorithms. When the offline node rejoins the network, its view is ahead of those of the other nodes. Under normal conditions, the other nodes do not change views, so their transactions and blocks do not synchronize to the returning node. There are two possible solutions. One is to force the other nodes to change views, for example by having them go offline as well or enforcing a view change after a set interval. The other is to wait until the network produces enough additional blocks to trigger state catch-up.

**Q: How does Hyperledger Fabric provide security and privacy?**

A: Fabric uses channels to isolate ledgers and chaincode. Endorsement policies specify which organizations must endorse a transaction. When only certain organizations on a channel should see particular data, use [private data collections](https://hyperledger-fabric.readthedocs.io/en/latest/private-data/private-data.html#transaction-flow-with-private-data). The client sends sensitive data to endorsing peers in the proposal’s `transient` field. The endorsing peers then use gossip to distribute the data to authorized peers according to the collection policy. The transaction that reaches the ordering service contains the public read/write set and hashes of the private data. It contains no plaintext private data. Channel permissions and collection policies control who can see the data, and TLS protects it in transit.

In practice, nodes themselves also need protection against attacks. Firewalls and intrusion detection systems (IDSs) can help protect them. Auditing and analytics systems can also detect and respond to suspicious behavior.
