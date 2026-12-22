## Overview of Blockchain Security

Blockchain security rests on cryptography, consensus mechanisms, and network protocols. Smart contracts and the applications built on them add new attack surfaces.

### Security Layers

Blockchain security can be divided into the following layers:

1.  **Data layer security**: Hash algorithms and digital signatures protect data integrity, make the origin of transactions verifiable, and expose tampering. Data on public blockchains is open by default. Confidentiality requires separate encryption or techniques such as zero-knowledge proofs.
2.  **Network layer security**: This layer protects communications over the P2P network against threats such as denial-of-service attacks (DoS/DDoS) and eclipse attacks.
3.  **Consensus layer security**: This layer ensures that distributed nodes agree on the state of the ledger and resist threats such as 51% attacks and double-spending attacks.
4.  **Contract layer security**: This layer addresses flaws in smart contract code and logic, such as reentrancy, improper access control, and price manipulation.
5.  **Application layer security**: This layer covers wallets, exchanges, and DApp front ends. It includes private key management and phishing protection.

### Security Challenges

*   **Many points of failure**: A flaw in the cryptography, network, consensus, contracts, or applications can compromise the entire system.
*   **Hard to reverse**: Confirmed transactions are difficult to undo, so funds lost to mistakes or theft often cannot be recovered.
*   **Public code**: Open source makes code easier to review, but also easier for attackers to study for weaknesses.
*   **Strong incentives to attack**: On-chain systems hold assets directly, so a successful attack pays off immediately.

The following sections cover smart contract vulnerabilities, secure development practices, common attack vectors, security audits, and audit tools.
