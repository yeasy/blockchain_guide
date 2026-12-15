## Overview

**Blockchain as a service (BaaS)** provides cloud-based tools for creating, operating, and retiring blockchain networks.

Running a distributed network requires hardware and ongoing development and operations (DevOps) work. BaaS lets developers provision a network quickly and use it to test their applications.

A platform can also manage device connections, control access, and monitor services.

Early commercial offerings appeared in 2016 on platforms such as IBM Bluemix and Microsoft Azure. The Hyperledger community subsequently introduced Cello as an open-source framework for operating blockchain networks.

### Reference Architecture

The reference architecture separates the controls developers use to work with applications from those administrators use to run the platform.

![A layered BaaS architecture with separate developer and administrator interfaces, shared platform services, and infrastructure drivers](_images/refarch.svg)

*BaaS reference architecture, from top to bottom.* Developers request resources, invoke blockchain operations, monitor activity, and manage applications. Administrators manage users and resources, monitor the system, and analyze data. The shared services handle orchestration, monitoring, analysis, response, and permissions. Orchestration drivers, data collectors, and monitors connect these services to physical servers, virtual machines, and container platforms.

A typical platform provides the following functions.

* Provision networks and allocate compute, storage, and connectivity on demand.
* Manage each network throughout its lifecycle and adjust capacity as demand changes.
* Expose APIs for applications to interact with the network.
* Provide a dashboard for monitoring and operating networks.
* Support smart contract development, testing, and code management.
* Manage users and resources.
* Track system health in real time.
* Analyze infrastructure and application data and respond to events.

### Design Considerations

Six questions help assess a BaaS design.

* **Performance.** How quickly do the blockchain and applications respond? How current is the monitoring data?
* **Scalability.** How many networks can the platform manage, and how quickly can it add capacity?
* **Scheduling.** How does the platform allocate resources when different workloads peak at different times?
* **Security.** Which operations can users perform independently? Which require administrative controls?
* **Observability.** Can operators assess network health in real time and give users enough detail to diagnose a problem?
* **Compatibility.** Can the platform integrate physical servers and work across different combinations of infrastructure?

Development networks should resemble the intended production environment closely enough for tests to be meaningful. Integration with a deployment platform can then help teams move a validated application into production.
