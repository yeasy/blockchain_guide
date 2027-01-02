## Homomorphic Encryption

### Definition

Homomorphic encryption allows computation directly on ciphertext. The result is still encrypted, and decrypting it gives the same value as computing on the plaintext, up to the scheme’s approximation error where applicable. The party doing the computation never needs to see the data.

Take an encryption algorithm `E`, a decryption algorithm `D`, and an operation $$\triangle{}$$ on plaintext. Suppose there is an operation $$\circ{}$$ on ciphertext that satisfies the following equation:

$$D(E(X)\circ{} E(Y)) = X\triangle{}Y$$

Then the encryption is homomorphic with respect to $$\triangle{}$$. The operations on plaintext and ciphertext can differ. In Paillier, for example, multiplying two ciphertexts adds the plaintexts.

Homomorphic encryption schemes are classified by the operations they support:

* Partially homomorphic: Supports only one operation. For example, Paillier and Benaloh support addition, while unpadded RSA and ElGamal support multiplication.
* Somewhat homomorphic: Supports both addition and multiplication but limits the number of operations or the circuit depth.
* Fully homomorphic: Supports any number of additions and multiplications. Together, these operations can build any arithmetic or Boolean circuit, so they suffice for any computable function.

### Progress and Challenges

Ron Rivest, Leonard Adleman, and Michael L. Dertouzos first posed the problem of homomorphic encryption in 1978. The first fully homomorphic scheme did not appear until 2009, when Craig Gentry presented it in his paper “Fully Homomorphic Encryption Using Ideal Lattices.”

Ciphertexts in fully homomorphic schemes contain noise, which accumulates with each operation. Too much noise makes correct decryption impossible. Gentry’s bootstrapping technique refreshes a ciphertext to reduce its noise so that computation can continue, but the cost was high. In [Gentry and Halevi’s 2011 implementation](https://eprint.iacr.org/2010/520), the largest setting used a public key of about 2.3 GB and took about 30 minutes for one bootstrapping operation.

Later research turned to [Learning With Errors (LWE)](https://eprint.iacr.org/2011/344) and its ring variants, which greatly improved efficiency. The main schemes today include the following:

* BGV and BFV: Suited to exact computation on batches of integers.
* CKKS: Suited to approximate computation on real numbers and often used in machine learning.
* TFHE: Suited to Boolean circuits and table lookups, with relatively fast bootstrapping.

Open source libraries such as [OpenFHE](https://github.com/openfheorg/openfhe-development) implement these schemes, and some specific applications are in production. Apple, for example, [uses BFV](https://machinelearning.apple.com/research/homomorphic-encryption) for lookups such as caller ID without learning what the user is querying.

In cloud computing, users can hand encrypted data to a third party for processing, and only they can decrypt the result. On a blockchain, smart contracts can process encrypted state, for example, to hide transfer amounts. The [Zama Protocol](https://docs.zama.org/protocol/protocol/overview) takes this approach. Offchain coprocessors perform the homomorphic computation, and a group of nodes shares control of the decryption key through a threshold scheme.

Fully homomorphic encryption still costs far more computation and storage than working on plaintext. Nor does it prove that the computing party performed the right operations. Where that matters, combine it with other techniques such as zero-knowledge proofs. Whoever holds the decryption key can see the data, so a system design must state clearly who that is.

### Functional Encryption

Functional encryption also supports computation on encrypted data, but its result is plaintext.

The result of a homomorphic computation remains encrypted, and only the holder of the private key can decrypt it. In functional encryption, a dedicated key can be issued for a function f. Its holder decrypts a ciphertext of x to obtain f(x) and learns nothing else about x. For example, a mail gateway could determine whether an encrypted message is spam without being able to read it.

Fairly practical schemes exist for specific functions such as inner products. [Schemes for arbitrary circuits](https://eprint.iacr.org/2013/451) depend on techniques such as indistinguishability obfuscation and remain theoretical.
