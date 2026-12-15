## Overview

A blockchain application typically combines smart contracts deployed on the network with client software that invokes them.

![A client application, certificate authority, smart contract, and ledger](_images/blockchain_application.svg)

*The CA issues a certificate to the application. On the user’s behalf, the application invokes a contract and subscribes to ledger updates. The contract reads and writes ledger state.*

Developers implement both the client application and the on-chain business rules. Smart contracts typically run in response to requests and keep persistent state in the ledger. That state includes asset details, ownership, and transaction records.

On a permissioned network, the application obtains an identity certificate from a certificate authority (CA) and uses it to authenticate.

### Smart Contract Development

Smart contracts enforce business rules and access ledger state. Their design affects application security, maintainability, and scalability.

Fabric supports chaincode written in Go, JavaScript, TypeScript, and Java. For new Go projects, use the Contract API unless the application requires the lower-level control available through the shim API.

The rest of this chapter uses Fabric to explain chaincode structure, development techniques, and typical applications.

### Application Development

Web applications, mobile apps, and backend services invoke transaction functions to implement business workflows. Clients can run near Fabric nodes or on external servers, provided they can reach a Fabric Gateway endpoint.

For Fabric 2.4 and later, use the **Fabric Gateway API**. Gateway coordinates endorsement and submission and lets clients wait for commit status or subscribe to events. Official client libraries are available for the following platforms.

* Go
* Node.js (TypeScript/JavaScript)
* Java

Python SDKs provide community support or compatibility with legacy applications. For new projects, choose an official Gateway client library.

A typical client follows these steps.

* Load a valid identity from a CA or wallet.
* Connect to Gateway.
* Obtain the network and contract objects.
* Evaluate a transaction to read ledger state.
* Submit a transaction to update the ledger.
* Wait for commit status or subscribe to chaincode or block events as needed.
