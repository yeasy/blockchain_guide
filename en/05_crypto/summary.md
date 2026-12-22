## Chapter Summary

**Cryptography lets blockchain participants verify transactions and records without trusting one another. Whether the system is secure also depends on its keys, protocols, code, and people.**

Modern cryptography rests on public algorithms and hard mathematical problems. Hash algorithms use short digests to reveal whether content has changed. Symmetric encryption is fast, while asymmetric encryption makes keys easier to distribute, so the two are often combined. Quantum computing threatens today's asymmetric algorithms, and migration needs early planning. Message authentication codes depend on a shared key and digital signatures on a private key. Only signatures can prove origin to a third party. Digital certificates and PKI establish whether a public key can be trusted.

A Merkle tree summarizes large amounts of data in a single root and gives short proofs that an item is present. A Bloom filter saves space at the cost of a few false positives. Homomorphic encryption computes directly on ciphertext, and zero-knowledge proofs show that a statement is true without revealing anything else. Computational cost is the main obstacle for both. Commitments, verifiable random functions, secure multiparty computation, and similar techniques meet more specific needs.

Because contracts are hard to change after deployment, vulnerabilities such as reentrancy, faulty access control, and price manipulation must be addressed during design, coding, and testing. Others, such as 51% and eclipse attacks, target consensus and the network. Automated tools can find common vulnerabilities, but business logic and economic models still need manual review, and no audit can guarantee that a contract is free of flaws.

---
> 📝 **Found an error or have a suggestion?** Open an [issue](https://github.com/yeasy/blockchain_guide/issues) or submit a [PR](https://github.com/yeasy/blockchain_guide/pulls).
