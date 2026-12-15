## Other Technologies

Cryptography encompasses many other technologies. This section surveys several topics still under development and discussion.

### Zero-Knowledge Proofs

A zero-knowledge proof is a process in which a prover convinces a verifier that a statement is true without revealing any additional information.

Proofs can be interactive or noninteractive.

Research on zero-knowledge proofs began with the seminal paper “The Knowledge Complexity of Interactive Proof-Systems,” submitted by Shafi Goldwasser, Silvio Micali, and Charles Rackoff in 1985. The three authors received the inaugural Gödel Prize in 1993 for this work.

The paper identified three requirements for a zero-knowledge proof:

* Completeness: A valid proof allows the verifier to verify the statement successfully.
* Soundness: A false proof cannot reliably pass verification, although in theory it may do so with a small probability.
* Zero knowledge: If the proof succeeds, learning anything from the process beyond the statement proved is impossible or very difficult. The two forms are perfect zero knowledge and statistical zero knowledge.

Interactive zero-knowledge proofs are relatively easy to construct. They require a series of exchanges between the prover and the verifier. Typically, the verifier asks a series of questions. If the prover answers all of them correctly, the verifier can be reasonably confident that the prover knows the statement to be true.

For example, Alice, the prover, wants to prove to Bob, the verifier, that two seemingly identical images differ and that she can tell them apart. While Alice cannot see the images, Bob either swaps them or leaves them in place. He then asks Alice whether the order has changed. If Alice answers correctly every time, Bob can accept her proof with a high degree of confidence. All Bob learns is that Alice can tell the images apart. He cannot learn or infer anything else, including what the difference is. Nor can he use Alice’s proof, such as a video of the process, to convince anyone else. Note that Alice could cheat if she could predict when Bob would swap the images.

Noninteractive zero-knowledge proofs (NIZKs) are much more complex. In fact, no general-purpose noninteractive proof system offers perfect or statistical zero knowledge. It is possible, however, to design computationally secure noninteractive zero-knowledge argument systems, which have a wide range of practical applications.

In their 1991 paper “Noninteractive Zero-Knowledge,” Manuel Blum, Alfredo De Santis, Silvio Micali, and Giuseppe Persiano proposed the first noninteractive perfect zero-knowledge (NIPZK) proof system for the quadratic nonresiduosity problem.

In 2012, Nir Bitansky, Ran Canetti, and colleagues proposed a practical noninteractive zero-knowledge argument scheme called zk-SNARKs in their paper “From extractable collision resistance to succinct non-interactive arguments of knowledge, and back again.” Projects such as Zcash later adopted zk-SNARKs widely. The main approach to noninteractive zero-knowledge arguments today is to construct a hard problem from the statement to be proved. This is typically an NP-complete problem such as SAT. Some cases require random numbers generated in advance or supplied by a third party as parameters. A prover who knows why the statement holds can solve the problem within a given time. Otherwise, the problem is difficult to solve. The verifier checks the solution to determine whether the prover has the requisite knowledge.

Widespread adoption of zero-knowledge proofs will require further testing in practice. Other challenges include reducing or eliminating setup computations, improving scalability, and resisting attacks by quantum computers.

### Cryptographic Commitment Schemes

The committer (sender) commits to a value and sends the commitment in encrypted form to the recipient (verifier). Later, the committer reveals the value so the recipient can verify it. Cryptographic commitment schemes have two key properties. **Hiding** means that during the commitment phase, the recipient learns nothing about the actual value from the commitment. The value remains hidden until the committer reveals it. **Binding** means that once the committer makes a commitment, its contents cannot change. The original commitment prevents the committer from revealing a different value in the opening phase. Common cryptographic commitment schemes include hash-based commitments and Pedersen commitments.

Pedersen commitments rely on the discrete logarithm problem. Choose two public generators $G$ and $H$ in a cyclic group of large prime order, such as an elliptic curve group. Ensure that no one knows the discrete logarithm of $H$ with respect to $G$. In other words, no one knows a scalar $h$ such that $H = hG$. Given the actual value $v$ to commit to, such as a transaction amount, and a random **blinding factor** $r$, the Pedersen commitment is $C=r⋅G+v⋅H$. **Commitment phase**: The sender chooses $r$ at random, computes $C$, and sends it to the recipient. **Verification phase**: The sender reveals $v$ and $r$, and the recipient checks whether $C$ equals $r⋅G+v⋅H$. If the check succeeds, the commitment is valid.

In addition to hiding and binding, Pedersen commitments are additively homomorphic. Blockchains such as Monero, Zcash, and Grin use this property to check and audit whether transaction inputs and outputs balance. A Pedersen commitment alone cannot constrain the range of the plaintext value, for example, to rule out negative numbers. Other techniques, such as Bulletproofs, are needed to prove that transaction amounts fall within a reasonable range.

### Verifiable Random Functions

Silvio Micali (MIT), Michael Rabin (Harvard University), and Salil Vadhan (MIT) first proposed verifiable random functions (VRFs) in their 1999 paper “Verifiable Random Functions.”

A VRF is a special kind of pseudorandom function whose output can be verified under certain conditions. VRFs can generally be constructed using digital signatures and hashing.

For example, Alice has a public key Pk and a corresponding private key Sk. She announces a verifiable random function F and an input x, then computes y = F(Sk, x). Bob can use Alice’s public key Pk with the same x and F to verify that the output is indeed y. Because F is pseudorandom, no one can predict the value of y in advance.

A VRF thus provides a random sequence that everyone can agree on and verify. One application is voting in distributed systems.

### Secure Multiparty Computation

Andrew Chi-Chih Yao introduced secure multiparty computation (SMPC or SMC) in his 1986 paper “How to generate and exchange secrets.” In this setting, each party holds part of the data. The parties jointly perform a computation on their combined data without revealing their own inputs. This is particularly useful when parties that do not trust one another need to cooperate, for example, to analyze data jointly while protecting privacy. It is sometimes called privacy-preserving computation.

By number of participants, protocols fall into two categories, two-party and multiparty computation. By implementation, they fall into four categories, based on noise (such as differential privacy), secret sharing, garbled circuits, or homomorphic encryption.

Noise-based schemes are generally easy to implement but have limited applications. Cryptographic schemes are more versatile but often computationally expensive.

### Oblivious Transfer

M. O. Rabin introduced the concept of oblivious transfer (OT) in 1981. S. Even, O. Goldreich, and A. Lempel described the more widely applicable 1-out-of-2 oblivious transfer in “A Randomized Protocol for Signing Contracts” (CRYPTO'82, published in 1983). Oblivious transfer later found applications in secure multiparty computation and other areas.

The protocol lets a sender transmit information to a recipient while protecting both parties’ privacy. The sender cannot learn which information the recipient ultimately receives. The recipient learns only the information requested.

For example, a bank asks a credit bureau for a customer’s credit history to decide whether to approve a loan. To protect the customer’s privacy, the bank does not want the credit bureau to know that the customer applied for a loan at that bank. The credit bureau, in turn, does not want the bank to obtain other customers’ credit records.

In one simple implementation, the sender sends N public keys to the recipient. The recipient randomly selects one public key, uses it to encrypt a symmetric key, and returns the result to the sender. The sender decrypts the result with each of the N private keys. One result is the symmetric key, and the other N-1 results are random strings. The sender cannot tell them apart. The sender uses each of the N decryption results to encrypt one message, for a total of N messages, and sends them back to the recipient. The recipient can decrypt only 1 message. If the parties agree in advance on N pairs of random strings to blind the results, the recipient can also choose to receive a specific message.

In another simple implementation, the recipient supplies N random strings as public keys and proves knowledge of the private keys corresponding to only K of those strings. The sender uses the random strings to encrypt N messages and sends them to the recipient. The recipient can decrypt only K of the messages.

### Differential Privacy

Differential privacy is a relatively practical mechanism for protecting privacy.

The original research question was how to share a dataset while protecting the privacy of the individuals it represents. Cynthia Dwork, Frank McSherry, Kobbi Nissim, and Adam Smith introduced differential privacy in their 2006 paper “Calibrating Noise to Sensitivity in Private Data Analysis.” Its potential applications in privacy protection have made it an active area of research in recent years.

The main idea is to add carefully calibrated noise to a dataset so that computations on the modified data yield much the same statistics while preventing anyone from tracing an individual record back to the original personal information. For example, removing any one record from the dataset would leave the query results unaffected.

The main practical approaches today include adding Laplace noise for numerical data and exponential noise for nonnumerical data.

### Quantum Cryptography

As research on quantum computing and quantum communication advances, quantum cryptography has attracted increasing attention. It is expected to have a substantial impact on existing cryptographic security mechanisms.

Physicist Richard Feynman first proposed the concept of quantum computing in 1981. The basic principle is that quantum bits, or qubits, can exist in a coherent superposition of multiple states. In theory, a small number of qubits can represent and process large amounts of information simultaneously, greatly accelerating computation. Quantum computing has already shown the potential to outperform classical computing in certain fields. For example, Shor’s quantum algorithm, proposed in 1994, can theoretically factor large integers much faster than classical algorithms. In March 2016, researchers used a scalable implementation of Shor’s algorithm to factor 15 into primes for the first time.

This means that widely used asymmetric cryptographic algorithms could eventually become easy to break. Examples include RSA, which relies on the difficulty of factoring large integers, and ECC, which relies on the elliptic curve discrete logarithm problem. Quantum computing will not, however, bring down modern cryptography. For one thing, quantum devices are still far from practical, general-purpose computers, giving cryptographers time to explore more secure algorithms. For another, no quantum algorithm is yet known to break many security mechanisms, including hash-based digital signatures, lattice-based cryptography, code-based cryptography, random number generation, and key derivation.

Quantum communication can provide a mechanism for secure key agreement and may make unconditionally secure one-time pads practical. Quantum key distribution derives its security from fundamental properties of quantum states. An unknown quantum state cannot be copied. Eavesdropping on a channel necessarily disturbs the quantum state, allowing the communicating parties to detect the interference and discard the information transmitted during that exchange. This property is particularly useful for distributing large quantities of key material. For example, the BB84 protocol, proposed in 1984, uses single-photon polarization states and two conjugate bases for preparation and measurement. It does not rely on quantum entanglement. By combining a quantum channel with a public channel, BB84 enables secure key distribution. Other schemes, such as the E91 protocol proposed in 1991, rely on quantum entanglement. Quantum communication cannot, however, prevent protocol-level attacks. In a classic man-in-the-middle attack, for example, an attacker can send different quantum pairs to the two parties and eavesdrop without detection. Quantum channels are also highly susceptible to interference and require tightly controlled transmission conditions.

*Note: The one-time pad, first proposed by Shannon, is a theoretically unconditionally secure form of symmetric encryption. The key is truly random, is used only once, and has the same length as the plaintext. Encryption applies a bitwise exclusive OR (XOR) to the key and the plaintext.*

### Social Engineering

Cryptography and security have long been major concerns in both academia and industry, and the technologies continue to evolve and improve. Yet **even if a technology is theoretically perfect, no system is perfect**. Countless breaches of seemingly well-designed systems have had little to do with deep design flaws. The cause often seems obvious in hindsight.

For example, a system administrator sticks a login password on the front of a computer. A finance employee discloses a user’s sensitive personal information over the phone. An employee casually runs an attachment from an unknown email sender. Strangers enter an office under the pretext of making a sales call or conducting a survey and steal information.

Early in his career, the well-known hacker and security consultant Kevin David Mitnick used social engineering to gain access to the systems of several companies and telecommunications carriers. The widely repeated claim that he broke into the North American Aerospace Defense Command at age 15 originated in media reports. Mitnick repeatedly denied it, and no firsthand evidence supports it. In his book *The Art of Deception*, he documented numerous cases in which people used social engineering to obtain sensitive security information with little effort.
