## Network Protocols and Interactions

Fabric uses **gRPC** for remote procedure calls and **gossip** for peer discovery and data distribution.

Earlier versions relied more heavily on network-wide broadcasts. In the current architecture, peers exchange data through gossip, clients request endorsements through the Gateway, and orderers accept transactions and deliver blocks over gRPC.

### 1. How Gossip Distributes Data

Gossip helps peers discover one another, exchange service discovery metadata, and distribute private data. It can also propagate blocks and synchronize ledger state. Since Fabric v2.2, peers typically retrieve blocks directly from the ordering service.

Peers on a channel use gossip for three main purposes.

#### a. Membership Discovery (Service Discovery)

As peers join, leave, or reconnect, each peer needs an up-to-date view of the network.
- Peers periodically exchange signed liveness messages that identify the sender.
- Recipients use these messages to maintain a local view of the network. Fabric checks identities and limits the distribution of channel-specific information to authorized recipients.

#### b. Transaction and Block Data Dissemination

After an orderer packages a batch of transactions into a block, peers pull the new block through the Deliver service. In modern configurations, multiple peers or even all peers can pull blocks directly from the ordering service, reducing reliance on forwarding within the organization.
- To reduce the number of connections to the ordering service or support legacy deployments, an organization can configure one or more **leader peers** to pull blocks from the ordering service.
- Leader peers distribute new blocks within the organization over peer-to-peer (P2P) Gossip connections only when the corresponding option is enabled.
- If a peer falls behind because of network instability, it can pull missing blocks from other peers when state transfer is enabled. It can also retrieve them directly from the ordering service.

#### c. Secure Distribution of Private Data

A private data collection keeps plaintext values out of the blocks that orderers distribute. Peers use gossip to send those values directly to organizations authorized by the collection policy. Authorized peers store the private data locally. Hashes of the keys and values appear on the channel ledger so members can validate transactions and later verify disclosed data.

### 2. Gateway and Endorsement Services

Since Fabric v2.4, clients typically connect to the Gateway on a trusted peer. The Gateway uses service discovery to select endorsers and calls each peer’s `Endorser` service.

```protobuf
service Endorser {
    // The Gateway or a compatible legacy client sends a transaction proposal to the selected endorsing peer
    rpc ProcessProposal(SignedProposal) returns (ProposalResponse) {}
}
```

The `ProcessProposal` call is synchronous.
1. **Request.** The Gateway sends a `SignedProposal` with the chaincode name, function, arguments, and client signature. Legacy SDK clients can call this interface directly.
2. **Response.** After simulation, the peer returns a `ProposalResponse`. A successful endorsement includes the simulation results, the read-write set, and the peer’s signature.

Once the Gateway has matching responses that satisfy the endorsement policy, it assembles the transaction envelope and returns it to the client for signing. Legacy clients may request endorsements from several peers in parallel and assemble the envelope themselves.

### 3. The Ordering Service and `AtomicBroadcast`

The `AtomicBroadcast` service exposes two streaming RPCs. The Gateway or client submits an endorsed transaction through `Broadcast` in phase 2. In phase 3, peers retrieve blocks through `Deliver`.

```protobuf
service AtomicBroadcast {
    // 1. The Gateway or a compatible client uses this interface to send transactions to an orderer for ordering
    rpc Broadcast(stream common.Envelope) returns (stream BroadcastResponse) {}

    // 2. Peers use this interface to subscribe to or request newly generated blocks
    rpc Deliver(stream common.Envelope) returns (stream DeliverResponse) {}
}
```

* **Broadcast** accepts transaction envelopes and returns acknowledgments over a bidirectional gRPC stream. The orderer checks the submitter’s permission to write to the channel before accepting a transaction for ordering. Acceptance does not guarantee that the transaction will pass validation.
* **Deliver** lets peers with valid channel read permissions pull a stream of blocks over a specified range. Both an organization’s leader peers and ordinary peers can pull blocks directly from the ordering service. Configuration determines whether they then propagate new blocks through Gossip.

These interfaces isolate clients and peers from the choice of consensus engine. For example, switching from the older Kafka implementation to Raft did not require new submission or delivery protocols.
