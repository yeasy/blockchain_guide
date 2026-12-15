## Listening for Network Events

Fabric commits transactions asynchronously. After submitting a transaction, a client must check its commit status or listen for events to confirm that a peer has validated the transaction and recorded it in the ledger.

### Recommended Approach: Fabric Gateway Events

Starting with Fabric 2.4, peers provide the Fabric Gateway service by default. Applications on Fabric 2.5 LTS and Fabric 3.x should use the Gateway client APIs (Go, Node.js, or Java) to receive events in preference to EventHub from earlier SDKs or the `eventsclient` sample tool.

The Gateway API supports the following common use cases.

* Wait for the commit status after submitting a transaction to obtain its validation code.
* Subscribe to chaincode events emitted by valid, committed transactions.
* Subscribe to block events or filtered block events to process new blocks added to the ledger.

Gateway uses the peer's channel event service internally and hides the details of the underlying Deliver protocol from applications. An application only needs to connect to the target peer's Gateway gRPC endpoint. This is usually the same as the peer's service endpoint, for example, `peer0.org1.example.com:7051`.

### Underlying Peer Event Service

To access the underlying event stream directly, use the peer's channel event service. The service authorizes access and delivers events on a per-channel basis. By default, the channel's Readers policy controls access.

Fabric 2.5 LTS and Fabric 3.x provide three main Deliver services.

* `Deliver` returns complete blocks, including transaction and chaincode event information.
* `DeliverWithPrivateData` returns complete blocks along with the private data that the client's organization is authorized to access.
* `DeliverFiltered` returns filtered blocks containing only the block number, transaction IDs, transaction types, validation codes, and filtered chaincode events. Filtered blocks omit chaincode event payloads.

When registering for events, the client sends the peer a signed envelope containing `SeekInfo`, which specifies the starting and ending block positions. To listen continuously, clients typically set the ending position to the maximum block number. If the peer has mutual TLS enabled, the channel header of the event request must also include the TLS certificate hash.

### Legacy EventHub and eventsclient

Early versions of Fabric provided a peer-level EventHub. Clients often used the `eventsclient` sample tool to listen for events on port `7053`. Under this legacy event model, clients registered for events by peer rather than by channel. Access control and the ability to resume from a checkpoint were both limited.

Fabric 1.1 introduced channel-level Deliver services. References to `eventsclient`, `eventHub`, and `localhost:7053` are relevant only when maintaining older networks or SDKs. For Fabric 2.5 LTS and 3.x, use the Gateway event API or a direct `Deliver` or `DeliverFiltered` client.
