# Fabric Architecture and Design

**An architecture evolves as its requirements change.**

Hyperledger Fabric is widely used to build consortium blockchains. Its architecture changed substantially between v0.6 and the 1.x series. Releases 2.x and 3.x refined that design to improve scalability, security, privacy, and performance.

This chapter follows a transaction through Fabric’s **execute–order–validate** model. It explains the roles of the components, the protocols they use to communicate, and how design choices affect performance.

Compare the transaction flow with the [funds transfer exercise in Chapter 10](../10_fabric_op/chaincode_v2.md). Trace endorsement, ordering, and commit, then consider how different organizations query the resulting state.
