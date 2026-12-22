## Overview

Four roles support ledger operations in a Fabric network. A single peer can serve more than one role.

* **Endorsing peer**. Checks a transaction proposal, simulates execution, and signs the result, including the read-write set.
* **Committing peer**. Validates transactions, commits blocks to its local ledger, and applies only valid writes to the world state. All peers serve this role by default.
* **Orderer**. Receives submitted transactions, establishes their order within a channel, and groups them into blocks for the channel’s peers.
* **Certificate authority (CA)**. Provides public key infrastructure (PKI) services, including certificate issuance and revocation.

Separating these roles lets consortium members divide operational responsibilities among organizations.

Each channel has its own ledger, isolating the transactions of its members from those on other channels. A network can host multiple application channels. Earlier networks also used a system channel to manage the ordering service and consortium membership. Since Fabric 2.3, the recommended way to create and manage application channels is the Channel Participation API, and Fabric 3.x no longer supports the system channel.

Once a Fabric network is running, most management tasks fall into two categories:

* Channel operations include creating and joining channels, querying channel information, and updating channel configurations.
* Chaincode operations follow the chaincode lifecycle. Package and install the chaincode, approve and commit its definition, then invoke and query the chaincode.

This chapter also covers event notifications, service discovery, the operations service, upgrades, and SDKs.
