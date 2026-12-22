## Overview

A blockchain application typically combines smart contracts deployed on the network with client software that invokes them.

![The client application invokes a smart contract, which reads and writes the ledger. Ledger update events return to the application, and a CA issues its identity certificate.](_images/blockchain_application.svg)

*The CA issues a certificate to the application. On the user’s behalf, the application invokes a contract and subscribes to ledger updates. The contract reads and writes ledger state.*

Developers implement both the client application and the on-chain business rules. A smart contract runs when it is called. It holds no state of its own and writes all data to the ledger, including asset details, ownership, and transaction records.

On a permissioned network, the application obtains an identity certificate from a certificate authority (CA) and uses it to authenticate.

### Smart Contract Development

Smart contracts enforce business rules and access ledger state. Their design affects application security, maintainability, and scalability.

Fabric supports chaincode written in Go, JavaScript, TypeScript, and Java. For new Go projects, use the Contract API unless the application requires the lower-level control available through the shim API.

The rest of this chapter uses Fabric to explain chaincode structure, development techniques, and typical applications.

### Application Development

Web applications, mobile apps, and backend services invoke transaction functions to implement business workflows. Clients can run on any server that can reach a Fabric Gateway endpoint.

For Fabric 2.4 and later, use the **Fabric Gateway API**. Gateway coordinates endorsement and submission and lets clients wait for commit status or subscribe to events. Official client libraries are available for the following platforms.

* Go
* Node.js (TypeScript/JavaScript)
* Java

The Python SDK mainly supports Fabric 1.4.x and is not one of the official Gateway client libraries. Avoid it for new projects.

A typical client follows these steps.

* Load a valid identity from a CA or wallet.
* Connect to Gateway.
* Obtain the network and contract objects.
* Evaluate a transaction to read ledger state.
* Submit a transaction to update the ledger.
* Wait for commit status or subscribe to chaincode or block events as needed.
