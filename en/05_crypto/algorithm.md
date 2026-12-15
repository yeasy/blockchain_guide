## Encryption and Decryption Algorithms

Encryption schemes fall into two broad categories, depending on whether encryption and decryption use the same key.

Algorithm Type | Characteristics | Advantages | Drawbacks | Representative Algorithms
------  | --- | --- | --- | -------
Symmetric encryption | Uses the same key for encryption and decryption | Computationally efficient, strong encryption | Requires advance key sharing, which risks exposing the key | DES, 3DES, AES, IDEA
Asymmetric encryption | Uses different keys for encryption and decryption | No need to share a secret key in advance | Computationally expensive, potentially vulnerable to man-in-the-middle attacks | RSA, ElGamal, elliptic curve algorithms

### Basic Components of an Encryption and Decryption System

Encryption algorithms are generally public. Their security depends on protecting the secret keys, sometimes with dedicated hardware. Key generation requires a secure source of randomness. Within a given algorithm, longer keys generally increase resistance to brute-force attacks.

![Basic encryption and decryption process](_images/basic_flow.png)

*The upper arrow shows encryption, which turns plaintext on the left into ciphertext on the right. The lower arrow shows decryption, which recovers the plaintext.*

Symmetric cryptography uses a shared key. Asymmetric cryptography uses a public key and a private key. Hybrid schemes combine the two approaches.

### Symmetric Encryption Algorithms

Symmetric ciphers are fast and use little memory. The challenge is to establish a shared secret without exposing it. Two parties can use a key agreement protocol such as Diffie–Hellman or exchange a key using asymmetric encryption. Anyone who obtains the shared key can decrypt the protected data.

Block ciphers operate on fixed-length blocks of plaintext. Stream ciphers combine the plaintext with a changing keystream and can process data as it arrives, as in digital media applications.

Common **block ciphers** include DES, 3DES, AES, and IDEA.

* DES (Data Encryption Standard) is a classic block cipher. The United States first adopted it as Federal Information Processing Standard FIPS PUB 46 in 1977 and subsequently reaffirmed it in 46-1 and 46-2. The final version was FIPS 46-3, published in 1999. DES encrypts 64 bits of plaintext into 64 bits of ciphertext using a 64-bit key that includes 8 parity bits. It is now easy to break by brute force.
* 3DES applies DES three times in sequence, encrypt --> decrypt --> encrypt. It improves on DES in both its processing scheme and encryption strength, but it too is now considered insufficiently secure.
* AES (Advanced Encryption Standard) replaced DES as the standard for symmetric encryption adopted by the U.S. National Institute of Standards and Technology (NIST). From 1997 to 2000, NIST evaluated 15 candidates and selected Rijndael, invented by Belgian cryptographers Joan Daemen and Vincent Rijmen, as AES. The standard is FIPS-197. AES is a block cipher with a fixed block size of 128 bits. It supports key lengths of 128, 192, and 256 bits, known as AES-128, AES-192, and AES-256, respectively. AES is fast, and the entire process can be described mathematically. No effective method of breaking it is currently known.
* IDEA (International Data Encryption Algorithm) was proposed in 1991 by cryptographers James Massey and Xuejia Lai. Its design resembles 3DES, but it increases the key length to 128 bits for stronger encryption.

**Stream ciphers** combine plaintext with a pseudorandom keystream. The underlying idea resembles the one-time pad, which uses a fresh, uniformly random key as long as the message. In 1949, Claude Shannon proved that the one-time pad provides perfect secrecy. Stream ciphers such as the historical RC4 generate a keystream from a much shorter key and lack that guarantee.

Symmetric encryption is well suited to bulk data. It requires a shared secret and cannot by itself provide digital signatures.

*Note: A block cipher can process only a fixed amount of plaintext at a time, so longer messages require a mode of operation that divides them into blocks. Modes such as CBC (Cipher Block Chaining) and CTR (Counter) provide confidentiality alone, without message authentication. Used on their own, they cannot prevent ciphertext tampering. In practice, prefer authenticated encryption with associated data (AEAD) schemes such as AES-GCM and ChaCha20-Poly1305. When strictly necessary, use a correctly implemented Encrypt-then-MAC construction.*

### Asymmetric Encryption Algorithms

In public-key encryption, anyone can use the recipient’s public key to encrypt a message. Only the recipient should have access to the corresponding private key for decryption. The recipient typically generates a private key at random and derives the public key from it.

The public key can travel over an open channel, but the sender must verify that it belongs to the intended recipient. Public-key operations can be orders of magnitude slower than symmetric encryption. Security depends on the algorithm and key size.

The security of asymmetric encryption algorithms often rests on classic hard mathematical problems, including factoring large integers, computing discrete logarithms, and solving problems involving elliptic curves.

Representative algorithms and families include RSA, ElGamal, elliptic curve algorithms, and SM2.

* RSA is a classic public-key algorithm proposed in 1978 by Ron Rivest, Adi Shamir, and Leonard Adleman. The three received the Turing Award in 2002 for this work. RSA relies on the difficulty of factoring large integers. However, no mathematical proof has established that breaking RSA is as hard as factoring. An as-yet-unknown algorithm might enable decryption without factoring large integers.
* ElGamal, designed by Taher ElGamal, relies on the difficulty of computing discrete logarithms in modular arithmetic. It generates keys faster than RSA and is used in security tools such as PGP.
* Elliptic curve cryptography (ECC) relies on the difficulty of reversing scalar multiplication of a given point on an elliptic curve, a problem known as the elliptic curve discrete logarithm problem. Neal Koblitz and Victor Miller independently proposed ECC in 1985. Several international standards cover ECC, including ANSI X9.63, NIST FIPS 186-2, IEEE 1363-2000, and ISO/IEC 14888-3. ECC is generally considered highly secure, although encryption and decryption are relatively time-consuming. Cryptographer Daniel J. Bernstein introduced Curve25519 in 2006. The curve, the X25519 key exchange algorithm built on it, and the Ed25519 signature algorithm introduced in 2011 have attracted considerable interest and seen widespread use in recent years, in part because of their fully public designs and high performance.
* SM2 (ShangMi 2) is a Chinese national standard for a family of commercial cryptographic algorithms. China's State Cryptography Administration published it on December 17, 2010. SM2 also uses elliptic curves.

Public-key cryptography is well suited to signatures and key agreement but inefficient for bulk encryption. The relative cost of signing and verification varies. With a small public exponent, RSA verification can be one to two orders of magnitude faster than signing. With ECDSA, Ed25519, and SM2, signing is often faster.

Key lengths are specific to each algorithm. Common choices include RSA keys of at least 2,048 bits and elliptic curve keys of 256 bits.

#### Chosen-Plaintext Attacks

Since the public key in asymmetric encryption is public, anyone can use it to encrypt a given plaintext and obtain the corresponding ciphertext. This creates a risk of chosen-plaintext attacks.

To mitigate this risk, modern asymmetric encryption schemes such as those based on RSA and ECC incorporate safeguards. Encrypting the same plaintext multiple times with the same key yields entirely different results, preventing chosen-plaintext attacks from succeeding.

There are several ways to implement these safeguards. One is to transform the plaintext by adding a random string or marker before processing the result. Another uses multiple layers of encryption. It first encrypts the plaintext with a randomly generated temporary symmetric key, then encrypts the symmetric key itself.

### Hybrid Encryption

In a hybrid scheme, the parties use public-key cryptography to establish a temporary shared secret. They then use fast symmetric ciphers to protect the data they exchange.

HTTPS is a familiar example. Plain HTTP offers no encryption. HTTPS protects HTTP traffic with Transport Layer Security (TLS), the successor to Secure Sockets Layer (SSL).

SSL was the original standard protocol for HTTPS. Netscape first designed and implemented it in 1994. Its two major versions, v2.0 and v3.0, were once widely used. Security flaws leave SSL vulnerable to attacks such as POODLE and DROWN, so it no longer meets modern security requirements. The Internet Engineering Task Force (IETF) deprecated the two versions in 2011 and 2015, respectively. Building on SSL (v3.1), the IETF introduced TLS, an improved security standard now widely used. TLS 1.2 (RFC 5246), released in August 2008, fixed many vulnerabilities in earlier versions and substantially improved security. TLS 1.3 (RFC 8446), released in August 2018, improved both handshake performance and security. Modern commercial applications should prefer TLS 1.3. Where TLS 1.2 compatibility is necessary, enable only cipher suites that combine forward-secret ECDHE/DHE key exchange with AEAD. Beyond web services, TLS is widely used for FTP, email, instant messaging, and voice and video calls.

Earlier versions of TLS supported RSA key transport (TLS_RSA). The diagram illustrates a simplified HTTPS handshake using that method.

![TLS handshake and negotiation](_images/tls_handshake.png)

*R1 and R2 are random values sent in the clear. The client encrypts the premaster secret R3 with the server’s public key.*

1) The browser sends R1, the protocol version, and the cipher suites and compression methods it supports.
2) The server replies with R2, the selected cipher suite and protocol version, and its certificate.
3) The browser verifies the certificate chain against a trusted root and checks that the certificate covers the requested hostname.
4) The browser generates R3, encrypts it with the server’s RSA public key, and sends it to the server. The server decrypts it with its private key. Both parties use a pseudorandom function to derive the master secret from R3, R1, and R2.
5) Both parties derive traffic keys from the master secret and the two public random values. They use these keys with the negotiated symmetric cipher, such as AES, to protect subsequent messages.

Static RSA key transport lacks forward secrecy. If the server’s private key is later compromised, previously recorded sessions may become readable. TLS 1.3 removed static RSA and static Diffie–Hellman key exchange. For TLS 1.2, prefer suites that combine ECDHE and AEAD with RSA or ECDSA authentication. Avoid DES, 3DES, TLS_RSA, and static ECDH.

Modern TLS typically uses ephemeral Diffie-Hellman (DHE) or ephemeral elliptic curve Diffie-Hellman (ECDHE) for key agreement. The RSA, ECDSA, or EdDSA public key in the certificate serves primarily to authenticate the server and verify handshake signatures.

In TLS 1.2, a cipher suite specifies algorithms for key exchange, authentication, encryption, and integrity checks.

* Key exchange algorithms negotiate a symmetric key. Common choices include DHE and ECDHE. RSA key transport, static DH, and static ECDH are legacy mechanisms unsuitable for new systems.
* Certificate signature algorithms verify identity. Common choices include RSA, DSA, and ECDSA.
* Data encryption algorithms use symmetric encryption to protect communications over an established connection. AES is a common choice.
* Message authentication algorithms verify message integrity and authenticity. TLS 1.2 may use HMAC-SHA256/HMAC-SHA384. AEAD suites use algorithms such as GCM or ChaCha20-Poly1305 to generate authentication tags. SHA alone is a digest algorithm and does not constitute a MAC.

The TLS 1.2 suite `TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384` illustrates how these components fit together.

* The key agreement algorithm is ECDHE (Elliptic Curve Diffie–Hellman Ephemeral), an ephemeral DH exchange based on elliptic curves. Each exchange uses a fresh ephemeral key to provide forward secrecy.
* The server uses ECDSA (Elliptic Curve Digital Signature Algorithm) to sign the key exchange parameters.
* The data encryption algorithm is AES-256-GCM. The AES key is 256 bits long, while the AES block size remains fixed at 128 bits. GCM provides both confidentiality and an authentication tag.
* SHA384 is the suite's hash algorithm. It contributes to the TLS pseudorandom function or key derivation and to handshake integrity checks. The suite does not use SHA alone as an encryption algorithm.

The first three suites below apply to TLS 1.3, which negotiates key exchange and authentication separately. The remaining three apply to TLS 1.2.

* TLS_AES_256_GCM_SHA384
* TLS_CHACHA20_POLY1305_SHA256
* TLS_AES_128_GCM_SHA256
* TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384
* TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384
* TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256

*Note: The IETF has deprecated TLS 1.0 and TLS 1.1. New systems should not enable SSL, TLS 1.0, or TLS 1.1.*

### Discrete Logarithms and the Diffie–Hellman Key Exchange Protocol

The widely used Diffie–Hellman (DH) key exchange protocol was first proposed in 1976 by Bailey Whitfield Diffie and Martin Edward Hellman. It allows two parties to agree on a symmetric key over an insecure channel.

The DH protocol rests on the well-known discrete logarithm problem (DLP). Let p be a very large prime and g a primitive root of the cyclic multiplicative group modulo p. For any given x, computing X=g^x mod p is fast. But given p, g, and X, recovering x is difficult. No efficient classical algorithm is known for appropriately chosen parameters. The discrete logarithm problem also underlies ECC algorithms.

The basic DH exchange proceeds as follows, with Alice and Bob as the two parties.

* Alice and Bob first publicly agree on p and g.
* Alice privately chooses an integer x, computes X=g^x mod p, and sends X to Bob.
* Bob privately chooses an integer y, computes Y=g^y mod p, and sends Y to Alice.
* Alice uses x and Y to compute the shared key Z_A=Y^x mod p.
* Bob uses X and y to compute the shared key Z_B=X^y mod p.

Alice and Bob obtain exactly the same result because, modulo p, Y^x =(g^y)^x =g^(xy) = (g^x)^y=X^y. An eavesdropper who knows p, g, X, and Y cannot determine Z.

### Security

Many cryptographic security proofs depend on assumptions about the difficulty of mathematical problems. They offer no guarantee against implementation errors, unsuitable parameters, or misuse.

Choose publicly documented algorithms and implementations that have withstood extensive scrutiny. A cipher should remain secure even when its design is public.

### Post-Quantum Cryptography

Rapid advances in quantum computing pose a serious threat to traditional asymmetric algorithms such as RSA and ECC. Shor's algorithm shows that a sufficiently powerful quantum computer can break cryptosystems based on integer factorization and discrete logarithms in polynomial time. Blockchain systems built on existing public key infrastructure must therefore plan ahead and migrate to post-quantum cryptography (PQC).

In 2024, the U.S. National Institute of Standards and Technology (NIST) formally published its first post-quantum cryptography standards (FIPS 203, 204, 205), marking the start of standardized PQC deployment.

The main approaches to post-quantum cryptography today include the following.

*   **Lattice-based cryptography** underlies NIST’s ML-KEM standard for key encapsulation, based on **Kyber**, and ML-DSA for digital signatures, based on **Dilithium**. Lattice-based algorithms are fast and have moderately sized public keys and ciphertexts, but choosing parameters is complex.
*   **Hash-based signatures** include **SPHINCS+** (SLH-DSA). Their security rests entirely on the security of hash functions, a robust foundation that requires no other mathematical assumptions. The drawback is large signatures.
*   **Code-based cryptography** includes the long-studied McEliece algorithm. However, its extremely large public keys (hundreds of KB to more than 1 MB) limit its use.
*   **Multivariate cryptography** produces very short signatures quickly but requires large public keys.

Blockchain developers must plan how to migrate to post-quantum signatures such as ML-DSA or SLH-DSA. Major public blockchains such as Ethereum have begun exploring account abstraction to support a smooth transition between signature algorithms in preparation for future quantum threats.
