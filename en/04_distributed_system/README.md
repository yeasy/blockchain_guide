# Core Technologies for Distributed Systems

**All phenomena are empty, yet cause and effect endure.**

A blockchain relies on many nodes to maintain a single ledger. Nodes may fail, messages may be delayed or lost, and some participants may act maliciously. How can the nodes agree on which transactions took place and in what order?

This is a classic question in distributed systems, and blockchain consensus mechanisms draw on decades of research into it.

This chapter first explains what consistency and consensus mean and how they differ. It then presents the theoretical limits set by the FLP and CAP theorems. Next come ACID properties and multiphase commit, Paxos and Raft, and Byzantine fault-tolerant algorithms. The chapter ends with metrics for assessing availability.
