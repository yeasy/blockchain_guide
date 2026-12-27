## Architecture

*Fabric has retained the core transaction model introduced in 1.x. Later releases refined the components and their implementation. For changes to chaincode lifecycle management in 2.x and 3.x, see [The Chaincode Lifecycle](../10_fabric_op/chaincode_v2.md).*

In an **order–execute** architecture, as used by Bitcoin and Ethereum, validating nodes process transactions in an agreed order. Repeating the computation at each node can limit throughput. The results must also be deterministic. A local clock or an independent random draw could produce different results at different nodes.

Fabric separates these tasks into three phases, **execute**, **order**, and **validate**. Designated peers simulate a transaction before the network agrees on its place in a block.

Four groups of components support this model. Clients propose transactions, peers execute and validate them, orderers establish their sequence, and membership services verify identities. Policies determine what each identity may do.

### Core Components and Their Roles

A single peer can perform several roles. For example, it can endorse proposals, host the Gateway service, and commit blocks.

#### 1. Client

A client application initiates transactions for a user. Since Fabric v2.4, applications can use the Fabric Gateway API for Go, Java, or Node.js to connect to a trusted peer. The Gateway coordinates endorsement, submission, and commit status checks. The client performs four steps.
* Construct and sign a proposal, then send it to the Gateway.
* Specify the target endorsing organizations when necessary. By default, the Gateway uses the discovery service and endorsement policies to select suitable endorsing peers.
* Receive the prepared transaction envelope from the Gateway, sign it, and submit it to the ordering service through the Gateway.
* Check the commit status to see whether the peer marked the transaction valid. Applications can also subscribe to chaincode events.

#### 2. Peer

Peers maintain the ledger, which consists of a blockchain and a world state database. They can also run smart contracts, called **chaincode**. Two roles matter during transaction processing.

* **Endorsing peer (endorser)**
  An endorser checks the proposal and the client’s permissions, then simulates the chaincode, often in an isolated Docker container. The simulation produces a **read-write set** without changing the ledger. The peer signs a response that includes this set and sends it back to the Gateway or client.
* **Committing peer (committer)**
  Every peer that joins a channel commits blocks for that channel. It obtains blocks from the ordering service or through gossip, verifies endorsements, and checks for version conflicts. The peer records the entire block in its local history. Only valid transactions update the world state.

#### 3. Orderer

Orderers agree on a **transaction order for each channel**. They check each submitter’s write permission and the message size, sequence transactions, and package them into blocks. They do not run chaincode or maintain the world state.

By default, authorized peers retrieve blocks directly through the `Deliver` service. An organization can instead designate leader peers to fetch blocks and distribute them internally through gossip.

The ordering service supports pluggable consensus. Raft is crash fault tolerant (CFT). Fabric v3.0, released in September 2024, added **Byzantine fault-tolerant (BFT) ordering**. A cluster of at least `3f + 1` orderers can tolerate up to `f` Byzantine faults. This option is useful when different organizations operate the orderers.

#### 4. Membership and Access Management (Fabric CA)

In a typical Fabric network, peers, orderers, and clients identify themselves with X.509 certificates. **Fabric CA** registers participants and issues enrollment certificates (ECerts) and TLS certificates. Enrollment certificates establish identity, while TLS certificates secure connections.

A **membership service provider (MSP)** defines how Fabric validates an identity and determines its organization and role. Policies use that information to authorize operations.

### Transaction Flow in Detail

The diagram follows a transaction from the client’s proposal to the ledger update.

![Endorsing peers first simulate the transaction and sign the result. The ordering service then orders transactions into a block. Finally, all peers validate the block and update the ledger.](_images/transaction_flow.svg)

The numbers match the steps below, and light blue marks the step that changes the ledger. A trusted Gateway peer coordinates endorsement and submission on behalf of the client. “All peers” means every peer on the channel, including the Gateway and endorsing peers.

#### Phase 1. Execution and Endorsement

1. **Initiate a proposal**. The client constructs a transaction proposal that specifies the name of the chaincode to invoke and the function arguments, then signs it with the private key associated with its identity. Modern applications typically send the proposal to a trusted Gateway peer. The Gateway determines which endorsing peers are required and selects them based on chaincode, private data collection, and state-based endorsement policies.
2. **Simulate execution**. When an endorsing peer receives the proposal, it first verifies the client’s signature and permissions. It then **simulates execution** of the specified chaincode logic against the current ledger state.
3. **Build the read-write set.** The peer records the keys and versions read during simulation and the final values the chaincode proposes to write. The ledger remains unchanged.
4. **Endorse the result.** The peer signs the proposal response payload, which includes the read-write set, and sends the response to the Gateway.

#### Phase 2. Assembly and Ordering

5. **Assemble the transaction.** The Gateway collects matching responses from enough peers to satisfy the endorsement policy. It combines the proposal, simulation results, and signatures in a transaction envelope and returns it to the client for signing. In the legacy workflow, the client collects the endorsements itself.
6. **Submit for ordering**. After signing, the client typically sends the complete transaction to the ordering service through the Gateway.
7. **Order transactions and cut blocks.** Orderers agree on a sequence for the channel and group transactions into blocks. Every peer on that channel sees the same sequence.

#### Phase 3. Validation and Commit

8. **Deliver blocks**. Peers pull new blocks from the ordering service through the Deliver service and begin the commit process. Since Fabric v2.2, every peer does this directly by default. Having leader peers pull blocks and distribute them through gossip is an optional configuration.
9. **Validate the transactions.** The peer performs two checks for each chaincode transaction.
   - Check that the signatures satisfy the applicable endorsement policies. Peers can verify independent endorsements in parallel.
   - Compare the versions in the read set with the state after all preceding valid transactions, including earlier transactions in the same block. A mismatch indicates that a value changed after simulation. This is the **multiversion concurrency control (MVCC)** check.
10. **Commit the block.** The peer marks each transaction valid or invalid and appends the entire block to the blockchain. **Only valid write sets update the world state.**
11. **Send event notifications**. Peers generate events to notify the client that the transaction was successfully recorded or failed validation.

### World State and Ledger Storage

A peer maintains a separate ledger for each channel it joins. Each ledger has two components.

1. **Underlying blockchain (blockchain log)**
   The append-only block log, typically stored on disk, records valid and invalid transactions. An authorized peer with the full history can rebuild the public world state by replaying valid updates.

2. **World state database**
   This key-value database stores the latest values produced by valid transactions. Chaincode queries usually read it directly. Fabric supports LevelDB, the default, and CouchDB, which also supports JSON selector queries.

Keeping the two stores separate preserves an audit trail while allowing applications to query current values without replaying the chain.
