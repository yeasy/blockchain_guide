## IBM Blockchain Platform

IBM Blockchain Platform provided tools for managing enterprise networks built on Hyperledger Fabric. IBM has ended support for the product. Its design illustrates an early approach to operating Fabric across cloud and on-premises environments.

### Service Overview

The platform used Kubernetes to deploy, operate, and scale networks on IBM Cloud, AWS, Azure, and in private data centers.

Four features supported these deployments.

*   **Multicloud deployment.** The platform supported Kubernetes clusters running v1.14 or later at the time.
*   **Advanced operations tools**: A graphical console let users manage nodes, channels, smart contracts, and identities.
*   **Development support**: The integrated IBM Blockchain Platform Extension for VS Code helped developers write, test, and debug smart contracts.
*   **Security.** Operators could integrate hardware security modules (HSMs).

IBM announced April 30, 2023, as the end of software support.

### Operating the Network

The console brought network configuration and administration into a single interface.

![Historical IBM Blockchain administration console, redrawn in English](_images/bluemix_dashboard.svg)

Administrators used the console for four common tasks.

1.  **Create CAs and nodes**: Quickly deploy peers, orderers, and certificate authorities (CAs).
2.  **Manage organizations and identities**: Register users and issue certificates.
3.  **Create channels**: Define channel membership and policies.
4.  **Install and instantiate chaincode**: Deploy smart contracts to channels.

Applications could interact with the network through APIs and SDKs.

*IBM consolidated the Bluemix brand under IBM Cloud in 2017. The early Fabric trial service later evolved into IBM Blockchain Platform.*
