## Frequently Asked Questions

### General Questions

**Q: Who invented blockchain, and what are its defining features?**

A: The technique of linking data in chronological order with hashes goes back to the timestamping scheme that Haber and Stornetta proposed in 1990. In 2008, an author using the pseudonym Satoshi Nakamoto combined it with peer-to-peer networking, proof of work, and other techniques in the Bitcoin white paper. The result is what we now call blockchain. It has since grown beyond Bitcoin into a general-purpose technology for distributed recordkeeping. Its defining features include decentralization and resistance to tampering.

**Q: How are blockchain and Bitcoin related?**

A: Bitcoin is a digital cash application built on blockchain technology, and it was the first to put that technology into practice on a large scale. The Bitcoin network launched in 2009 and has operated without centralized management ever since.

**Q: How are blockchains and distributed databases related?**

A: They serve different purposes. Distributed databases manage data for applications that require high availability and scalability. Blockchains give multiple parties a trustworthy mechanism for keeping records and carrying out contracts without a central intermediary. The two can be used together.

**Q: What types of blockchains are there?**

A: By degree of openness, blockchain deployments fall into three categories: public, consortium, and private blockchains. By function, they include digital currency blockchains designed primarily to support digital currencies (such as Bitcoin), general-purpose blockchains that support smart contracts (such as Ethereum), and distributed ledger platforms designed for complex business applications (such as Hyperledger Fabric).

**Q: How does a blockchain guard against malicious behavior?**

A: In Bitcoin, for example, nodes first validate blocks and transactions, then select the valid chain with the most cumulative work. When honest miners control a majority of the computing power, the probability that a chain reorganization will reverse a transaction decreases as confirmations accumulate. Proof of work also increases the resources required for a reorganization.

**Q: How should I design smart contracts for a blockchain?**

A: Smart contracts are applications. In a monolithic architecture, one contract implements everything the application does. In a microservices architecture, several single-purpose contracts call one another. The right choice depends on the application. Splitting up contracts can make them easier to reuse and upgrade, but calls between contracts add execution overhead and widen the scope of security audits.

**Q: How can I view the contents of a PEM certificate?**

A: To display the full contents of a certificate, run `openssl x509 -noout -text -in <cert_file>`. To extract only its public key, run `openssl x509 -noout -pubkey -in <cert_file>`.

**Q: How can I generate a public key from a private key?**

A: Run `openssl pkey -pubout -in <private_key>`. The command works with RSA, elliptic curve, Ed25519, and other types of private keys.

**Q: How can I check whether a root certificate issued a given certificate?**

A: Run `openssl verify -CAfile <root_cafile> <cert_to_verify>`. If an intermediate CA issued the certificate, also supply the intermediate certificate with `-untrusted <intermediate_cafile>`.

**Q: Why are collisions so rare when a hash function maps text of arbitrary length to a fixed-length digest?**

A: A hash function maps a larger set to a smaller one, so by the pigeonhole principle, collisions must exist in theory.

Random collisions are extremely rare in practice for two reasons. First, the output space is enormous. SHA-1 has 2^160 possible outputs, and SHA-256 has 2^256. Second, a well-designed hash function distributes inputs as evenly as possible across the output space. By the birthday bound, finding a random collision takes on the order of 2^(n/2) attempts, or about 2^128 for SHA-256. That far exceeds the computing power available in practice.

If an algorithm has a weakness, however, an attacker can construct a collision at a cost far below the birthday bound. In 2017, for example, the SHAttered project produced an actual SHA-1 collision with about 2^63.1 computations (see “Hash Functions and Message Digests”). SHA-1 should no longer be used where collision resistance is required.

### Bitcoin and Ethereum

**Q: Why does Bitcoin produce a block only every 10 minutes on average? Couldn’t it be faster?**

A: The interval is a compromise between confirmation speed and network stability. A new block takes time to reach the whole network. The shorter the interval, the more likely miners are to find a competing block before they receive the latest one. More forks follow, which wastes computing power, weakens security, and favors large miners with better network connections. If the interval is too long, users wait longer for confirmations.

**Q: Why does Bitcoin limit block size? Couldn’t blocks be larger?**

A: This is another compromise. Blocks arrive every 10 minutes on average, so larger blocks would increase transaction throughput. They would also cost more for nodes to transmit, validate, and store, making it harder for ordinary users to run full nodes. Under the original 1 MB limit, the network could record about 1.7 KB of transaction data per second on average. A transaction typically takes up 0.2–1 KB, so that amounts to a few transactions per second.

The “1 MB per block” limit predates SegWit. Since SegWit was activated in August 2017, the consensus rules have limited block weight to 4,000,000 weight units. The part of a block that excludes witness data is still limited to roughly 1 MB, so actual blocks can exceed 1 MB (see “How Bitcoin Works”).

The Bitcoin community debated scaling for years. Several proposals to increase the block size directly failed to gain consensus, and some of their supporters chose to fork the chain. SegWit was eventually activated and increased capacity indirectly.

**Q: How are Ethereum and Bitcoin related?**

A: Ethereum is a separate blockchain network. It borrowed Bitcoin’s blockchain structure and peer-to-peer networking, but its design differs considerably. Ethereum uses an account model, while Bitcoin uses a UTXO model. Ethereum also supports Turing-complete smart contracts. It originally used PoW as well, then switched to PoS on September 15, 2022, through The Merge, and no longer relies on mining to produce blocks.

### The Hyperledger Project

**Q: How does Hyperledger differ from traditional public blockchains?**

A: Hyperledger is a group of open-source projects for enterprise use. The Linux Foundation launched it in 2015, and it became part of LF Decentralized Trust in 2024. One of its projects, Fabric, is used mainly for consortium blockchains. Participants are known to one another and share a baseline level of trust, so Fabric can use faster consensus mechanisms. It also provides permission management, auditing, data isolation, and other features that enterprises need. Public blockchains let anyone join without permission under a pseudonym, and they usually rely on token incentives to keep the network running.

**Q: Blockchains began as public networks. Why do many enterprises choose consortium blockchains?**

A: On a public blockchain, anyone can take part and oversee the network, and no single institution is in control. However, performance is limited, data is usually visible to everyone, and it is hard to control who participates and what they can do.

A consortium blockchain is maintained by a group of known institutions. It can use faster consensus mechanisms and supports permission management and data isolation, which suits collaboration between enterprises. The price is a narrower basis for trust: how trustworthy the system is depends on how many participants there are and how independent they are.

**Q: Why might a node using a BFT consensus algorithm fail to synchronize after going offline and rejoining the network?**

A: It depends on the implementation. In the PBFT implementation in Fabric 0.6, for example, a disconnected node may request a view change when requests time out. When it rejoins, its view number may be ahead of the others. The other nodes are working normally and do not change views to match, so for a time the returning node cannot take part in consensus or receive new transactions and blocks. There are two solutions. One is to have the other nodes change views too, for example by configuring periodic automatic view changes. The other is to wait until the network has produced enough blocks to trigger state transfer on the returning node.

**Q: How does Hyperledger Fabric provide security and privacy?**

A: Fabric uses channels to isolate ledgers and chaincode. Endorsement policies specify which organizations must endorse a transaction. When only certain organizations on a channel should see particular data, use [private data collections](https://hyperledger-fabric.readthedocs.io/en/latest/private-data/private-data.html#transaction-flow-with-private-data). The client sends sensitive data to endorsing peers in the proposal’s `transient` field. The endorsing peers then use gossip to distribute the data to authorized peers according to the collection policy. The transaction that reaches the ordering service contains the public read/write set and hashes of the private data. It contains no plaintext private data. Channel permissions and collection policies control who can see the data, and TLS protects it in transit.

In a real deployment, the nodes themselves also need protection, such as firewalls and intrusion detection systems (IDSs), along with auditing and analytics systems that detect suspicious behavior.
