## Other Techniques

Several cryptographic techniques beyond those covered so far are common in blockchain and privacy work. Security does not depend on technology alone, so this section ends with social engineering, which targets people.

### Cryptographic Commitment Schemes

A commitment scheme has two phases. The committer first commits to a value and sends the commitment to the recipient. Later, the committer reveals the value so the recipient can verify it. The scheme has two key properties:

* **Hiding**: Before the value is revealed, the recipient cannot learn it from the commitment.
* **Binding**: Once the commitment is made, the committer cannot reveal a different value.

The simplest scheme hashes the value concatenated with a random string. The random string is essential. Without it, a recipient could find a value drawn from a small range by trying every possibility.

Pedersen commitments rely on the discrete logarithm problem. Choose two public generators $$G$$ and $$H$$ in a cyclic group of large prime order, such as an elliptic curve group, and ensure that no one knows the discrete logarithm between them. To commit to a value $$v$$, such as a transaction amount, the committer picks a random **blinding factor** $$r$$ and computes the following:

$$C = r \cdot G + v \cdot H$$

In the reveal phase, the committer discloses $$v$$ and $$r$$, and the recipient checks that the equation holds.

Pedersen commitments are also additively homomorphic. Blockchains such as Monero, Zcash, and Grin use this property to check that transaction inputs and outputs balance without revealing the amounts. A Pedersen commitment alone cannot constrain the range of the value, for example, to rule out negative numbers. It must be combined with a range proof such as Bulletproofs.

### Verifiable Random Functions

Silvio Micali, Michael Rabin, and Salil Vadhan proposed verifiable random functions (VRFs) in their 1999 paper “Verifiable Random Functions.” The current standard is [RFC 9381](https://www.rfc-editor.org/info/rfc9381/).

A VRF is a special kind of pseudorandom function. Only the holder of the private key can compute the output, but anyone can verify it.

For example, Alice has a public key Pk and a private key Sk. For an input x, she computes an output y and a proof π and publishes both. Using Pk, x, and π, Bob can confirm that y is the only correct output for x. Until Alice publishes y, no one without Sk can predict it, and Alice cannot pick an output that favors her.

VRFs are well suited to randomly selecting block proposers or committees in a distributed system. Algorand nodes, for example, use a VRF to draw lots locally and in secret, and publish the proof only if they are selected.

### Secure Multiparty Computation

Secure multiparty computation (MPC) began with the Millionaires' Problem, which Andrew Chi-Chih Yao posed in 1982. How can two people find out who is richer without disclosing their wealth? In his 1986 paper “How to generate and exchange secrets,” Yao gave a method that works for any two-party computation.

More generally, several parties each hold part of the data and want to compute something together. Beyond the result itself, no party reveals its input to the others. MPC suits data collaboration among parties that do not trust one another. In blockchains, a common application is threshold signing, in which several parties hold shares of a private key and sign without ever reconstructing the full key.

The main techniques include secret sharing, garbled circuits, and homomorphic encryption. They are versatile but costly in computation or communication. The result itself may still leak information about the parties' inputs. Where this matters, MPC can be combined with differential privacy, described below.

### Oblivious Transfer

M. O. Rabin introduced the concept of oblivious transfer (OT) in 1981. S. Even, O. Goldreich, and A. Lempel described the more widely applicable 1-out-of-2 oblivious transfer in “A Randomized Protocol for Signing Contracts” (CRYPTO'82, published in 1983). OT is an important building block for secure multiparty computation.

The protocol protects the privacy of both parties. The sender cannot learn which items the recipient chose, and the recipient learns nothing beyond those items.

For example, a bank asks a credit bureau for a customer's credit history to decide whether to approve a loan. The bank does not want the bureau to know which customer applied, and the bureau does not want the bank to obtain other customers' records.

Assuming that both parties follow the protocol, a simple implementation works as follows:

1. The sender generates N key pairs and sends the N public keys to the recipient.
2. To obtain message i, the recipient encrypts a random symmetric key with public key i and returns the result.
3. The sender decrypts the result with each of the N private keys, obtaining the real symmetric key and N-1 random strings. The sender cannot tell which is which.
4. The sender uses the N results in order to encrypt the N messages and sends them to the recipient, who can decrypt only message i.

### Differential Privacy

Cynthia Dwork, Frank McSherry, Kobbi Nissim, and Adam Smith introduced differential privacy in their 2006 paper “Calibrating Noise to Sensitivity in Private Data Analysis.” It protects individuals' privacy when statistical results are published.

The main idea is to add calibrated random noise to query results so that the probability distribution of the output is almost the same whether or not any one person's record is in the dataset. The results then reveal little about that person, while the overall statistics remain useful.

Common methods include the Laplace mechanism, for numerical results, and the exponential mechanism, for nonnumerical results chosen from a set of candidates. More noise gives stronger privacy but less accurate results. Leakage also accumulates over repeated queries, so a total privacy budget is needed.

### Quantum Cryptography

Quantum technology affects cryptography in two ways. Quantum computing threatens existing algorithms, while quantum communication offers a new way to distribute keys.

Quantum computing exploits the superposition and interference of qubits to solve certain problems far faster than classical computing. Shor's algorithm, proposed in 1994, efficiently solves integer factorization and discrete logarithms, which threatens asymmetric algorithms such as RSA and ECC. Existing devices fall far short of the scale required, but resource estimates keep falling. [A March 2026 study](https://arxiv.org/abs/2603.28846) estimates that breaking a 256-bit elliptic curve would take fewer than 1,200 logical qubits. On superconducting hardware, that corresponds to fewer than half a million physical qubits and a running time of minutes. Symmetric encryption and hash algorithms are less affected. For countermeasures, see post-quantum cryptography in [Encryption and Decryption Algorithms](algorithm.md).

Quantum key distribution (QKD) lets two parties establish a shared key. An unknown quantum state cannot be copied, and eavesdropping necessarily disturbs it, so the parties can detect an eavesdropper and discard the key. The BB84 protocol, proposed in 1984, uses single-photon polarization states and two conjugate bases, while the E91 protocol, proposed in 1991, uses quantum entanglement. The resulting key can be used with a one-time pad, which Shannon proved to be unconditionally secure, provided that the key is truly random, as long as the plaintext, and used only once.

QKD does not establish who the other party is. It still needs an authenticated classical channel, without which it cannot resist man-in-the-middle attacks. It also depends on specialized equipment, and interference in the quantum channel limits distance and operating conditions.

### Social Engineering

**Even if a technology is theoretically perfect, no system is perfect**. Many seemingly well-designed systems have been breached because of human carelessness and not technical flaws.

For example, a system administrator sticks a login password on the front of a computer. A finance employee discloses a user's sensitive personal information over the phone. An employee casually runs an attachment from an unknown email sender. Strangers enter an office under the pretext of making a sales call or conducting a survey and steal information.

Early in his career, the well-known hacker and security consultant Kevin David Mitnick used social engineering to gain access to the systems of several companies and telecommunications carriers. In his book *The Art of Deception*, he documented numerous cases in which people used social engineering to obtain sensitive information with little effort. In the blockchain world, stealing seed phrases and tricking users into signing malicious approvals are attacks of the same kind.
