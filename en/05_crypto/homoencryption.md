## Homomorphic Encryption

### Definition

Homomorphic encryption allows computations on ciphertext to produce results that remain encrypted. Computing directly on ciphertext yields the same result as computing on plaintext and then encrypting the result. In the terminology of abstract algebra, the encryption preserves a homomorphism.

Homomorphic encryption can prevent the party performing the computation from accessing the underlying data.

Given an operator $$\triangle{}$$, an encryption algorithm `E`, and a decryption algorithm `D`, suppose the following equation holds:

$$E(X\triangle{}Y) = E(X)\triangle{} E(Y)$$

Then the encryption is homomorphic with respect to that operation.

The concept of a homomorphism comes from algebra. Homomorphic encryption schemes are classified by the operations they support, such as addition or multiplication. Other operations, such as subtraction and division, can often be derived from addition and multiplication. A scheme that supports both additive and multiplicative homomorphisms can evaluate any computable function because addition and multiplication suffice to construct any arithmetic or Boolean circuit. Such a scheme is called fully homomorphic.

In computing, fully homomorphic encryption allows all computations to be performed homomorphically. A scheme that supports only one kind of operation, such as addition alone or multiplication alone, is called partially homomorphic. A scheme that supports both operations but limits circuit depth is called somewhat homomorphic.

### Problems and Challenges

Ron Rivest, Leonard Adleman, and Michael L. Dertouzos first posed the problem of homomorphic encryption in 1978. That same year, Ron Rivest, Adi Shamir, and Leonard Adleman also jointly invented the RSA algorithm. The first fully homomorphic algorithm did not appear until 2009, when Craig Gentry proposed it and provided a mathematical proof in his paper “Fully Homomorphic Encryption Using Ideal Lattices.”

Algorithms that support only additive homomorphism include Paillier and Benaloh. Those that support only multiplicative homomorphism include RSA and ElGamal.

Homomorphic encryption is particularly important for cloud computing and big data. Although cloud computing offers low costs, high performance, and convenience, security concerns still make users reluctant to send sensitive information directly to third-party cloud services for processing. Practical homomorphic encryption would let users rely on a range of cloud services without compromising their privacy during data analysis. A third-party service would process encrypted data and return an encrypted result that only the user could decrypt. The platform would learn no meaningful information about the data at any point.

Homomorphic encryption also complements blockchain technology. It allows smart contracts running on a blockchain to process ciphertext without learning the underlying data, substantially improving privacy.

Current fully homomorphic encryption schemes fall into three main categories:

* Ideal lattice schemes: The scheme Gentry and Halevi proposed in 2011 provides 72 bits of security. Its public key is approximately 2.3 GB, and refreshing a ciphertext takes tens of minutes.
* Schemes based on the approximate greatest common divisor (GCD) problem over the integers: The scheme proposed by Dijk and colleagues in 2010 and its successors use a simpler conceptual model that can reduce public key sizes to tens of MB.
* Schemes based on the Learning With Errors (LWE) problem: Brakerski, Vaikuntanathan, and others proposed schemes of this kind around 2011. In 2012, A. López-Alt and colleagues designed a multikey fully homomorphic encryption scheme that came close to meeting the requirements for real-time secure multiparty computation.

Known homomorphic encryption techniques often require substantial computation time or storage. They still lag behind conventional encryption algorithms in performance and security strength. The field continues to attract considerable interest, and I expect schemes that approach practical usability to emerge in the near future.

### Functional Encryption

Functional encryption is a problem related to homomorphic encryption.

Homomorphic encryption protects the data itself. Functional encryption, as the name suggests, protects the function that processes the data. It allows a third party to process data without seeing how the computation works.

Researchers have proved that no scheme exists for arbitrarily many keys across multiple general-purpose functions. Current schemes support only a single key for a specific function.
