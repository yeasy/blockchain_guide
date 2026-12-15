## Overview

Hyperledger Fabric is a distributed ledger platform designed for enterprise networks. Five design choices distinguish it from public blockchains such as Bitcoin and Ethereum.

1. **Modular components.** Organizations can choose how to handle consensus, identity, cryptography, and storage. For example, the ordering service can use Raft or a Byzantine fault-tolerant (BFT) protocol. Peers can store the current state in LevelDB or CouchDB.

2. **Permissioned membership.** Nodes and clients need an identity that the network recognizes. In a certificate-based deployment, a certificate authority (CA) issues credentials. A membership service provider (MSP) defines how to validate those credentials and establish membership. Policies restrict access to the network and its ledgers.

3. **Data isolation.** Each **channel** has a separate ledger accessible to its members. Within a channel, organizations can use private data collections to share confidential values with a smaller group.

4. **Separate transaction phases.** In an order–execute system, nodes agree on the transaction order before executing the same logic. This can limit concurrency and requires deterministic execution. Fabric 1.x introduced **execute–order–validate**.
   - **Execute.** Designated peers simulate chaincode execution and endorse the results. Independent proposals can run in parallel.
   - **Order.** The ordering service establishes a common transaction order for each channel.
   - **Validate.** Channel peers verify endorsements, check for conflicting updates in transaction order, and commit the block.

   Separating execution from consensus allows the network to distribute computation across peers.

5. **General-purpose languages.** Ethereum contracts often use Solidity. Fabric developers can write chaincode in Go, Java, or JavaScript for Node.js and reuse existing libraries.

The next section traces a transaction through these components.
