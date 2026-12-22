## Network Protocols and Interactions

Fabric uses **gRPC** for remote procedure calls and **gossip** for peer discovery and data distribution.

Peers exchange data through gossip, clients request endorsements through the Gateway, and orderers accept transactions and deliver blocks over gRPC.

### 1. How Gossip Distributes Data

Gossip helps peers discover one another, exchange state metadata, and distribute private data. It can also propagate blocks and synchronize ledgers. Since Fabric v2.2, peers retrieve blocks directly from the ordering service by default.

Peers on a channel use gossip for three main purposes.

#### a. Membership Discovery

As peers join, leave, or reconnect, each peer needs an up-to-date view of the network.
- Peers periodically exchange signed liveness messages that identify the sender.
- Recipients use these messages to maintain a local view of the network. Peers in different organizations find one another through the anchor peers defined in the channel configuration. Fabric checks identities and limits the distribution of channel-specific information to authorized recipients.

#### b. Block Dissemination

After an orderer packages transactions into a block, peers pull it through the Deliver service. By default, every peer pulls blocks directly from the ordering service.
- To reduce the number of connections to the ordering service, an organization can let only one or more **leader peers** pull blocks and enable `peer.deliveryclient.blockGossipEnabled` so that they distribute blocks to its other peers through gossip. This setting is on by default in v2.5 and off by default in v3.x.
- A peer that falls behind can retrieve missing blocks from the ordering service. When `peer.gossip.state.enabled` is set, it can also pull them from other peers.

#### c. Secure Distribution of Private Data

A private data collection keeps plaintext values out of the blocks that orderers distribute. Endorsing peers use gossip to send those values directly to peers of the organizations authorized by the collection policy. Authorized peers store the private data locally. Hashes of the keys and values appear on the channel ledger so members can validate transactions and later verify disclosed data.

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
* **Deliver** lets peers with valid channel read permissions pull a stream of blocks over a specified range. Both leader peers and ordinary peers can use it.

These interfaces have stayed the same as the consensus engine changed from Kafka to Raft and then BFT. Submission does differ. With Raft, the Gateway needs a successful response from only one orderer. With BFT, it submits the transaction to all orderers and waits for a quorum of successful responses.
