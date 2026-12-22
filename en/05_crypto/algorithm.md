## Encryption and Decryption

Encryption schemes fall into two broad categories, depending on whether encryption and decryption use the same key.

Algorithm Type | Characteristics | Advantages | Drawbacks | Representative Algorithms
------  | --- | --- | --- | -------
Symmetric encryption | Uses the same key for encryption and decryption | Computationally efficient | Requires advance key sharing, which risks exposing the key | AES, SM4, ChaCha20, DES, 3DES, IDEA
Asymmetric encryption | Uses different keys for encryption and decryption | No need to share a secret key in advance | Computationally expensive, vulnerable to man-in-the-middle attacks unless the owner of the public key is verified | RSA, ElGamal, elliptic curve algorithms

### Basic Components of an Encryption and Decryption System

Encryption algorithms are generally public. Their security depends on protecting the secret keys, sometimes with dedicated hardware. Key generation requires a secure source of randomness. Within a given algorithm, longer keys generally increase resistance to brute-force attacks.

![Encryption turns plaintext into ciphertext, and decryption recovers the plaintext. Each step takes an algorithm and a key.](_images/basic_flow.svg)

*Encryption turns plaintext into ciphertext, and decryption recovers the plaintext.*

Symmetric cryptography uses a shared key. Asymmetric cryptography uses a public key and a private key. Hybrid schemes combine the two approaches.

### Symmetric Encryption Algorithms

Symmetric ciphers are fast, use little memory, and suit bulk data. The challenge is to establish a shared secret without exposing it. Two parties can use a key agreement protocol such as Diffie–Hellman or exchange a key using asymmetric encryption. Anyone who obtains the shared key can decrypt the protected data.

Block ciphers operate on fixed-length blocks of plaintext. Stream ciphers combine the plaintext with a changing keystream and can process data as it arrives.

Common **block ciphers** include the following.

* DES (Data Encryption Standard) was adopted by the United States as Federal Information Processing Standard FIPS PUB 46 in 1977. The final version, FIPS 46-3, appeared in 1999 and was [withdrawn in 2005](https://csrc.nist.gov/pubs/fips/46-3/final). DES has a 64-bit block size and a 64-bit key. Because 8 of those bits are parity bits, the effective key length is only 56 bits. It is now easy to break by brute force.
* 3DES applies DES three times in sequence, encrypt --> decrypt --> encrypt. It is stronger than DES but slow, and its blocks are short. Since 2024, the U.S. National Institute of Standards and Technology (NIST) has [no longer allowed](https://csrc.nist.gov/news/2023/nist-to-withdraw-sp-800-67-rev-2) its use for encrypting new data.
* AES (Advanced Encryption Standard) replaced DES. From 1997 to 2000, NIST evaluated 15 candidates and selected Rijndael, invented by Belgian cryptographers Joan Daemen and Vincent Rijmen. The standard is FIPS 197. AES has a fixed block size of 128 bits and supports key lengths of 128, 192, and 256 bits, known as AES-128, AES-192, and AES-256, respectively. It is fast, and no practical method of breaking it is known.
* IDEA (International Data Encryption Algorithm) was proposed in 1991 by cryptographers Xuejia Lai and James Massey as a replacement for DES. It has a 64-bit block size and a 128-bit key and is now rarely used.
* SM4 is the block cipher in China's commercial cryptography standards (GB/T 32907-2016). Its block and key lengths are both 128 bits.

**Stream ciphers** combine plaintext with a pseudorandom keystream. The underlying idea resembles the one-time pad, which uses a fresh, uniformly random key as long as the message. In 1949, Claude Shannon proved that the one-time pad provides perfect secrecy. Stream ciphers generate a keystream from a much shorter key and lack that guarantee. ChaCha20 is a common choice today. The once popular RC4 turned out to have serious biases and has been [prohibited in TLS](https://datatracker.ietf.org/doc/rfc7465/) since 2015.

Both parties to symmetric encryption hold the same key, so neither can prove which of them produced a message. Symmetric encryption therefore cannot provide digital signatures.

*Note: A block cipher can process only a fixed amount of plaintext at a time, so longer messages require a mode of operation that divides them into blocks. Modes such as CBC (Cipher Block Chaining) and CTR (Counter) provide confidentiality alone. Used on their own, they cannot prevent ciphertext tampering. In practice, prefer algorithms that also authenticate the data, known as authenticated encryption with associated data (AEAD), such as AES-GCM and ChaCha20-Poly1305. When strictly necessary, use a correctly implemented Encrypt-then-MAC construction.*

### Asymmetric Encryption Algorithms

In public-key encryption, anyone can use the recipient’s public key to encrypt a message. Only the recipient should have access to the corresponding private key for decryption. The recipient typically generates a private key at random and derives the public key from it.

The public key can travel over an open channel, but the sender must verify that it belongs to the intended recipient. Public-key operations can be orders of magnitude slower than symmetric encryption and need longer keys to reach the same security strength.

The security of asymmetric algorithms rests on hard mathematical problems such as factoring large integers and computing discrete logarithms. Representative algorithms include the following.

* RSA was published in 1978 by Ron Rivest, Adi Shamir, and Leonard Adleman, who received the 2002 Turing Award for this work. RSA relies on the difficulty of factoring large integers. However, no proof has established that breaking RSA is as hard as factoring. An as-yet-unknown algorithm might enable decryption without factoring large integers.
* ElGamal, designed by Taher ElGamal, relies on the difficulty of computing discrete logarithms in modular arithmetic. It is used in security tools such as PGP.
* Elliptic curve cryptography (ECC), proposed independently by Neal Koblitz and Victor Miller in 1985, relies on the discrete logarithm problem on elliptic curves. It achieves high security with relatively short keys and is covered by standards such as NIST FIPS 186-5 and ISO/IEC 14888-3. Cryptographer Daniel J. Bernstein introduced Curve25519 in 2006. The X25519 key exchange algorithm built on it and the Ed25519 signature algorithm introduced in 2011 are widely used because of their public designs and high performance.
* SM2 is an elliptic curve algorithm that China's State Cryptography Administration published on December 17, 2010. It covers digital signatures, key exchange, and public-key encryption. The national standard is GB/T 32918.

Key lengths cannot be compared directly across algorithms. By [NIST's estimate](https://nvlpubs.nist.gov/nistpubs/SpecialPublications/NIST.SP.800-57pt1r5.pdf), 2,048-bit RSA is roughly as strong as a 112-bit symmetric key, while 3,072-bit RSA and 256-bit elliptic curve algorithms are close to 128 bits. RSA keys for commercial use should be at least 2,048 bits.

Asymmetric algorithms are well suited to signatures and key agreement but inefficient for bulk encryption. The relative cost of signing and verification varies. RSA uses a small public exponent, so verification is one to two orders of magnitude faster than signing. With ECDSA, Ed25519, and SM2, signing is usually faster than verification.

#### Chosen-Plaintext Attacks

Because the public key is public, anyone can use it to encrypt any plaintext. If the same plaintext always produced the same ciphertext, attackers could encrypt their guesses and compare the results with an intercepted ciphertext. This is a form of chosen-plaintext attack.

Practical public-key encryption schemes therefore introduce randomness so that encrypting the same plaintext repeatedly yields different results. One approach adds random padding to the plaintext before encryption, as in RSA-OAEP. Another encrypts the plaintext with a randomly generated symmetric key, then encrypts that key with the public key.

### Hybrid Encryption

In a hybrid scheme, the parties use public-key cryptography to establish a temporary symmetric key, also called a session key. They then use fast symmetric ciphers to protect the data they exchange.

HTTPS is the most familiar example. Plain HTTP offers no encryption. HTTPS protects HTTP traffic with Transport Layer Security (TLS), the successor to Secure Sockets Layer (SSL).

Netscape designed SSL in 1994. Versions 2.0 and 3.0 were once widely used, but both had serious flaws, and the Internet Engineering Task Force (IETF) deprecated them in 2011 and 2015, respectively. The POODLE attack, disclosed in 2014, targeted SSL 3.0. The DROWN attack, disclosed in 2016, showed that a server still supporting SSL 2.0 also endangers TLS connections that use the same private key. The IETF based TLS on SSL 3.0. It released TLS 1.2 (RFC 5246) in August 2008 and TLS 1.3 (RFC 8446) in August 2018. In July 2026, [RFC 9846](https://www.rfc-editor.org/info/rfc9846/) replaced RFC 8446 without changing the protocol version. TLS 1.3 shortens the handshake and removes insecure algorithms. Beyond web services, TLS is used for email, instant messaging, and voice and video calls.

Earlier versions of TLS supported RSA key transport (TLS_RSA). The diagram illustrates a simplified handshake using that method.

![TLS handshake with RSA key transport. R1 and R2 are sent in the clear, R3 is encrypted with the server’s public key, and both sides derive the same master secret.](_images/tls_handshake.svg)

*This handshake applies to TLS 1.2 and earlier; TLS 1.3 removed it. The numbers match the steps below, and the blue arrow carries the encrypted R3.*

1. The browser sends R1, the protocol version, and the cipher suites and compression methods it supports.
2. The server replies with R2, the selected cipher suite and protocol version, and its certificate.
3. The browser verifies the certificate chain against a trusted root and checks that the certificate covers the requested hostname.
4. The browser generates R3, encrypts it with the server’s RSA public key, and sends it to the server. The server decrypts it with its private key. Both parties use a pseudorandom function to derive the master secret from R3, R1, and R2.
5. Both parties derive session keys from the master secret. They use these keys with the negotiated symmetric cipher, such as AES, to protect subsequent messages.

R1 and R2 are public, so the security of the session depends entirely on R3. This method therefore lacks forward secrecy. If the server’s private key is later compromised, previously recorded sessions may become readable. TLS 1.3 removed the static RSA and static Diffie–Hellman cipher suites and kept only public-key exchanges that provide forward secrecy. The parties agree on a key with algorithms such as ephemeral elliptic curve Diffie–Hellman (ECDHE). The RSA, ECDSA, or EdDSA public key in the certificate serves only to verify the handshake signature and authenticate the server.

In TLS 1.2, a cipher suite specifies several kinds of algorithms.

* Key exchange algorithms negotiate a symmetric key. Use ECDHE. [RFC 10015](https://www.rfc-editor.org/info/rfc10015/), published in July 2026, prohibits RSA key transport and finite-field Diffie–Hellman, including DHE, in TLS 1.2. It also discourages static ECDH.
* Authentication algorithms verify identity. Common choices include RSA and ECDSA.
* Data encryption algorithms protect communications with symmetric encryption. Common choices include AES and ChaCha20.
* Message authentication algorithms verify message integrity and authenticity. Older suites use HMAC. AEAD suites use GCM or Poly1305 to generate authentication tags. SHA alone is a digest algorithm and does not constitute a MAC.

The TLS 1.2 suite `TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384` illustrates how these components fit together.

* The key exchange algorithm is ECDHE (Elliptic Curve Diffie–Hellman Ephemeral). Each session uses a fresh ephemeral key to provide forward secrecy.
* The authentication algorithm is ECDSA (Elliptic Curve Digital Signature Algorithm). The server uses it to sign the key exchange parameters.
* The data encryption algorithm is AES-256-GCM. The key is 256 bits long, while the block size remains 128 bits. GCM provides both confidentiality and an authentication tag.
* SHA384 is the suite's hash algorithm. The pseudorandom function uses it to derive keys and check the integrity of the handshake.

New systems should prefer TLS 1.3 and enable TLS 1.2 only to support older clients. The first three recommended suites below apply to TLS 1.3, and the remaining three apply to TLS 1.2.

* TLS_AES_256_GCM_SHA384
* TLS_CHACHA20_POLY1305_SHA256
* TLS_AES_128_GCM_SHA256
* TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384
* TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384
* TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256

*Note: The IETF has deprecated TLS 1.0 and TLS 1.1. Like SSL, they should no longer be enabled.*

### Discrete Logarithms and the Diffie–Hellman Key Exchange Protocol

The Diffie–Hellman (DH) key exchange protocol, proposed in 1976 by Bailey Whitfield Diffie and Martin Edward Hellman, allows two parties to agree on a symmetric key over an insecure channel.

The protocol rests on the discrete logarithm problem (DLP). Let p be a very large prime and g a primitive root of the multiplicative group modulo p. For any given x, computing X=g^x mod p is fast. But given p, g, and X, recovering x is difficult, and no efficient classical algorithm is known. ECC relies on the analogous problem on elliptic curves.

The basic DH exchange proceeds as follows, with Alice and Bob as the two parties.

* Alice and Bob first publicly agree on p and g.
* Alice privately chooses an integer x, computes X=g^x mod p, and sends X to Bob.
* Bob privately chooses an integer y, computes Y=g^y mod p, and sends Y to Alice.
* Alice uses x and Y to compute the shared key Z_A=Y^x mod p.
* Bob uses X and y to compute the shared key Z_B=X^y mod p.

Alice and Bob obtain the same result because, modulo p, Y^x=(g^y)^x=g^(xy)=(g^x)^y=X^y. An eavesdropper who knows p, g, X, and Y cannot feasibly compute Z.

DH does not authenticate the parties. An active attacker could agree on separate keys with Alice and Bob and relay messages between them. In practice, digital signatures or certificates must authenticate the exchanged parameters.

### Security

Most cryptographic security proofs assume that certain mathematical problems are hard. They do not cover implementation errors, unsuitable parameters, or misuse.

Choose publicly documented algorithms and implementations that have withstood extensive scrutiny rather than designing your own. A sound algorithm stays strong even when every detail is public. One that depends on secrecy of the design rarely survives analysis.

### Post-Quantum Cryptography

Shor's algorithm shows that a sufficiently powerful quantum computer could solve integer factorization and discrete logarithms in polynomial time, breaking both RSA and ECC. Most blockchain transaction signatures rely on ECC, so blockchains must plan ahead to migrate to post-quantum cryptography (PQC).

In August 2024, NIST published its first post-quantum cryptography standards, FIPS 203, 204, and 205. Under the [transition guidance](https://csrc.nist.gov/pubs/ir/8547/final) that NIST issued in October 2026, algorithms such as RSA, ECDSA, and EdDSA will be deprecated after 2030 and disallowed after 2035.

The main approaches to post-quantum cryptography include the following.

*   **Lattice-based cryptography** is furthest along in standardization. It includes ML-KEM (FIPS 203), a key encapsulation mechanism derived from **Kyber**, and ML-DSA (FIPS 204), a digital signature algorithm derived from **Dilithium**. Both are fast and have moderately sized public keys and ciphertexts or signatures. Falcon (FN-DSA), another lattice-based signature algorithm, is still being standardized.
*   **Hash-based signatures** include SLH-DSA (FIPS 205), derived from **SPHINCS+**. Their security rests entirely on hash functions, a robust foundation. The drawback is large signatures.
*   **Code-based cryptography** includes the McEliece algorithm, which has never been broken in its long history. However, its public keys (hundreds of KB to more than 1 MB) limit its use. In 2025, NIST selected [HQC](https://www.nist.gov/news-events/news/2025/03/nist-selects-hqc-fifth-algorithm-post-quantum-encryption), another code-based algorithm, as a backup for ML-KEM and planned to complete the standard in 2027.
*   **Multivariate cryptography** produces short signatures quickly but requires large public keys. Rainbow, once a NIST finalist, was [broken in 2022](https://eprint.iacr.org/2022/214). Others, such as UOV, are still under evaluation.

A [standard](https://datatracker.ietf.org/doc/rfc10024/) for TLS 1.3 combines ML-KEM with elliptic curve algorithms, keeping session keys secure as long as either one remains unbroken. Migration is harder for blockchains because every node must verify the signatures stored on chain. A secp256k1 signature takes about 64 bytes, compared with 2,420 bytes for ML-DSA-44 and at least 7,856 bytes for SLH-DSA at the 128-bit security level. Ethereum's [roadmap](https://ethereum.org/roadmap/security/quantum-resistance/) starts with account abstraction, which will let wallets choose new signature types, and then upgrades validator signatures.
