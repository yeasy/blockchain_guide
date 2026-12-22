## Blockchain Services on Microsoft Azure

Microsoft Azure offers infrastructure as a service (IaaS) and platform as a service (PaaS).

Microsoft retired its managed Azure Blockchain Service on September 10, 2021. At the time, its [recommended migration destination](https://github.com/Azure-Samples/blockchain/blob/master/abs/migration-guide.md) was Quorum Blockchain Service (QBS) from ConsenSys. QBS used Quorum as its ledger technology, but ConsenSys has [stopped maintaining GoQuorum](https://github.com/Consensys-inc-archive/quorum). It archived the repository in June 2026 and advises against using GoQuorum for new projects. Teams running blockchain networks on Azure can deploy and manage them on virtual machines or Azure Kubernetes Service (AKS).

A search for “blockchain” in [Microsoft Marketplace](https://marketplace.microsoft.com/), formerly Azure Marketplace, returns images, templates, and partner offerings. The publisher may be a third party. Check who operates the service, maintains the software, and provides security updates.

![Historical Azure Marketplace results showing Azure Blockchain Service alongside partner products](_images/azure_marketplace.png)

*The screenshot predates the retirement of Azure Blockchain Service. It illustrates how Microsoft and partner offerings appeared together.*

### Running a Hyperledger Fabric Network on AKS

Use the Fabric documentation to plan a deployment on AKS or virtual machines. For third-party templates, check that the publisher still maintains them.

A self-managed AKS deployment has three characteristics.
*   **Network control.** The operator sets network policies and manages the nodes.
*   **Orchestration.** Kubernetes manages the Fabric containers.
*   **Integration.** Operators can connect the deployment to services such as Microsoft Entra ID (formerly Azure Active Directory) and Azure Monitor.

The Azure CLI, Bicep or ARM templates, Helm, and Kubernetes manifests can provision resources for ordering and peer organizations. Operators then use the Fabric CLI, Gateway SDK, and monitoring tools to interact with the network.
