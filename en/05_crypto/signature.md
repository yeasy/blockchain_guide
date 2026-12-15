## Message Authentication Codes and Digital Signatures

Message authentication codes and digital signatures use keyed authentication algorithms to protect message integrity and verify identity. They typically use message digests, but the process involves more than simply “encrypting a digest.”

### Message Authentication Codes

A message authentication code (MAC) uses a shared key to generate an authentication value that protects message integrity and authenticates the source. The most common construction is HMAC (RFC 2104), which uses a cryptographic hash function. Others include CMAC/GMAC, which use block ciphers, and constructions based on Poly1305. Not all MACs are hash-based. A MAC is not a symmetric encryption algorithm and provides no confidentiality.

The basic HMAC process combines a message with a previously shared symmetric key and applies a hash algorithm to produce an HMAC value. The holder of this value can use it to demonstrate possession of the symmetric key to the other party and establish that the message was not altered in transit.

A typical HMAC generation algorithm takes three parameters, K, H, and M. K is the previously shared symmetric key, H is the agreed-upon hash algorithm (such as SHA-256), and M is the message to transmit. All three are necessary to produce the correct HMAC value.

A MAC can serve as a simple way to verify identity. Suppose Alice and Bob have agreed on K and H in advance. To determine whether she is communicating with Bob, Alice can send him a message M. Bob computes the HMAC of M and returns it to Alice. Alice can check the HMAC value to verify that the other party is indeed Bob.

*Note: This example assumes a secure channel and does not account for man-in-the-middle attacks.*

The main drawbacks of MACs are the need to share a key in advance and the inability to trace a message to its actual source when several parties may hold the key or the key may have been exposed. Asymmetric digital signatures can effectively solve this problem.

### Digital Signatures

Just as a handwritten signature on a paper contract confirms its contents and establishes the signer's identity, a digital signature can establish both the integrity of digital content and its origin, providing nonrepudiation.

Consider a typical scenario. Alice sends Bob a file containing some information over a communication channel. How can Bob tell whether the file he received is the original version Alice sent? Alice can first compute a digest of the file's contents, then use her private key and a signature algorithm to generate a signature. She sends Bob both the file and the signature. Bob uses Alice's public key and the verification procedure of the same signature algorithm to verify the signature against the contents of the file he received. If verification succeeds, the holder of Alice's private key signed the file, and its contents have not changed. Signing and verification do not generally amount to “encrypting with a private key and decrypting with a public key.” Signature algorithms such as ECDSA and EdDSA have no decryption step at all.

Not every asymmetric encryption algorithm can directly implement digital signatures. In practice, use standardized digital signature algorithms with secure parameters. Common choices today include RSA-PSS, ECDSA (Elliptic Curve Digital Signature Algorithm), and EdDSA. NIST FIPS 186-5 retains traditional DSA only for verifying existing signatures and no longer recommends it for generating new ones.

Specialized digital signature schemes have emerged to meet security requirements beyond those of ordinary digital signatures. They include blind signatures, multisignatures, group signatures, and ring signatures.

#### Blind Signatures

David Chaum [introduced](http://www.hit.bme.hu/~buttyan/courses/BMEVIHIM219/2009/Chaum.BlindSigForPayment.1982.PDF) blind signatures at CRYPTO '82 in 1982 in his paper “Blind Signatures for Untraceable Payments.” The conference proceedings appeared in 1983. A blind signature allows a signer to sign a message without seeing its original contents.

Blind signatures protect the signed content by concealing it from the signer. They can also provide unlinkability, preventing the signer from matching the message presented for signing to the resulting signature. RSA blind signatures are a common implementation.

#### Multisignatures

A multisignature is valid once at least m of n signers have provided signatures (n >= m >= 1).

Here, n is the number of public keys supplied, and m is the minimum number of signatures that must match those public keys.

Multisignatures work well for collective decisions made by vote. For example, two parties might negotiate with a third party acting as a reviewer. Agreement between any two of the three parties is enough to conclude the negotiation.

Bitcoin transactions support multisignatures, allowing several people to jointly manage the Bitcoin transactions of a single account.

#### Group Signatures

A group signature allows a member to sign anonymously on behalf of a group. A verifier can establish that the signature came from the group but cannot identify which member signed.

Group signatures require a group manager to add new members. This creates a risk that the manager may be able to identify the signer.

David Chaum and Eugene van Heyst first proposed group signatures in 1991.

#### Ring Signatures

Cryptographers Rivest, Shamir, and Tauman first proposed ring signatures in 2001. A ring signature is a simplified form of group signature.

The signer first selects an ad hoc set of potential signers that includes the signer. Using their own private key and the public keys of the other members of the set, the signer can independently generate a signature without anyone else's help. The other members may be unaware that the final signature includes them.

Ring signatures also have many applications in protecting anonymity.

### Security

The security of digital signature algorithms rests on hard mathematical problems. In practice, however, security matters at every step, and standard procedures must be followed closely.

For example, common digital signature algorithms today require suitable random values as parameters. Misusing or exposing these parameters can introduce security vulnerabilities and risks.

In December 2010, at the 27th Chaos Communication Congress (27C3), the security team fail0verflow disclosed that Sony's PS3 used the same fixed value for the random parameter k in every signature generated with ECDSA, a highly secure algorithm. As a result, any two signatures sufficed to recover the private key, ultimately causing substantial financial losses.
