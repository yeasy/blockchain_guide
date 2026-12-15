## Blockchain Services on Microsoft Azure

Microsoft Azure offers infrastructure as a service (IaaS) and platform as a service (PaaS).

Microsoft retired Azure Blockchain Service on September 10, 2021. Quorum Blockchain Service (QBS), a subsequent managed option, is also of historical interest. Teams running blockchain networks on Azure can manage them directly on virtual machines or Azure Kubernetes Service (AKS).

A search for “blockchain” in [Azure Marketplace](https://azuremarketplace.microsoft.com/en-us/marketplace/apps) returns images, templates, and partner offerings. The publisher may be a third party. Check who operates the service, maintains the software, and provides security updates.

![Historical Azure Marketplace results showing Azure Blockchain Service alongside partner products](_images/azure_marketplace.png)

*The screenshot predates the retirement of Azure Blockchain Service. It illustrates how Microsoft and partner offerings appeared together.*

### Running a Hyperledger Fabric Network on AKS

Use the Fabric documentation to plan a deployment on AKS or virtual machines. For third-party templates, check that the publisher still maintains them.

A self-managed AKS deployment gives the operator three options.
*   **Network control.** The operator sets network policies and manages the nodes.
*   **Orchestration.** Kubernetes manages the Fabric containers.
*   **Integration.** Operators can connect the deployment to services such as Azure Active Directory (AAD) and Azure Monitor.

The Azure CLI, Bicep or ARM templates, Helm, and Kubernetes manifests can provision resources for ordering and peer organizations. Operators then use the Fabric CLI, Gateway SDK, and monitoring tools to interact with the network.

*Check the provider’s current documentation before selecting a managed service.*
