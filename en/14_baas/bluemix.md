## IBM Blockchain Platform

IBM Blockchain Platform provided tools for managing Hyperledger Fabric networks. IBM [ended support for the software](https://www.ibm.com/support/pages/node/6952383) on April 30, 2023, and directed customers who still needed support to IBM Support for Hyperledger Fabric. This section treats the product as a historical example of an enterprise platform for operating Fabric.

### Service Overview

The platform used Kubernetes to deploy, operate, and scale networks on IBM Cloud, AWS, Azure, and in private data centers.

Four features supported these deployments.

*   **Multicloud deployment.** The platform ran on Kubernetes clusters in different clouds or on premises.
*   **Operations console.** A graphical interface let users manage nodes, channels, smart contracts, and identities.
*   **Development support.** The IBM Blockchain Platform Extension for VS Code helped developers write, test, and debug smart contracts.
*   **Key protection.** Operators could integrate hardware security modules (HSMs).

Two Hyperledger Labs projects offer similar functions as open source. [Fabric Operations Console](https://github.com/hyperledger-labs/fabric-operations-console) is a graphical console, and [Fabric Operator](https://github.com/hyperledger-labs/fabric-operator) deploys Fabric nodes on Kubernetes.

### Operating the Network

IBM first offered a Fabric trial service on its Bluemix cloud platform. It consolidated the Bluemix brand under IBM Cloud in 2017, and the service later evolved into IBM Blockchain Platform. The figure shows the console from the Bluemix period. Its validating peers belong to an early version of Fabric.

![IBM Blockchain administration console from the Bluemix period, redrawn in English](_images/bluemix_dashboard.svg)

In the later IBM Blockchain Platform console, administrators could perform four common tasks.

1.  **Create nodes.** Deploy certificate authorities (CAs), peers, and ordering nodes.
2.  **Manage organizations and identities.** Register users and issue certificates.
3.  **Create channels.** Define channel membership and policies.
4.  **Deploy smart contracts.** Install chaincode on peers and deploy it to channels.

Applications could also interact with the network through APIs and SDKs.
