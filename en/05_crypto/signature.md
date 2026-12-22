## Message Authentication Codes and Digital Signatures

Message authentication codes and digital signatures use keyed authentication algorithms to protect message integrity and verify identity. They typically use message digests, but the process involves more than simply “encrypting a digest.”

### Message Authentication Codes

A message authentication code (MAC) uses a shared key to generate an authentication value. It protects message integrity and authenticates the source but provides no confidentiality. The most common construction is HMAC (RFC 2104), which uses a cryptographic hash function. Others include CMAC and GMAC, which use block ciphers, and constructions based on Poly1305.

An HMAC algorithm takes three parameters, K, H, and M. K is the previously shared symmetric key, H is the agreed-upon hash algorithm (such as SHA-256), and M is the message. A correct HMAC value shows that the other party holds K and that the message was not altered.

A MAC can serve as a simple way to verify identity. Suppose Alice and Bob have agreed on K and H in advance. To check that she is communicating with Bob, Alice can send him a random message M. Bob computes the HMAC of M and returns it, and Alice verifies the value. Alice must generate a new M each time. Otherwise, an attacker could replay an earlier response.

*Note: This example assumes a secure channel and does not account for man-in-the-middle attacks.*

MACs require a key shared in advance. Anyone who holds the key can produce the same value, so a MAC cannot prove to a third party who sent a message. Asymmetric digital signatures solve this problem.

### Digital Signatures

Just as a handwritten signature on a paper contract confirms its contents and establishes the signer’s identity, a digital signature can establish both the integrity of digital content and its origin. The signer cannot easily deny having signed, a property called nonrepudiation.

Suppose Alice sends Bob a file. How can Bob tell whether the file he received is the original version? Alice can first compute a digest of the file’s contents, then use her private key to generate a signature. She sends Bob both the file and the signature. Bob verifies the signature using Alice’s public key and the file he received. If verification succeeds, the holder of Alice’s private key signed the file, and its contents have not changed. Signing and verification do not amount to “encrypting with a private key and decrypting with a public key.” Signature algorithms such as ECDSA and EdDSA have no decryption step at all.

In practice, use standardized digital signature algorithms with secure parameters. Common choices include RSA-PSS, ECDSA (Elliptic Curve Digital Signature Algorithm), and EdDSA. [NIST FIPS 186-5](https://csrc.nist.gov/pubs/fips/186-5/final) no longer approves traditional DSA for generating signatures and allows it only for verifying existing ones.

Specialized schemes meet security requirements beyond those of ordinary digital signatures. They include blind signatures, multisignatures, group signatures, and ring signatures.

#### Blind Signatures

David Chaum [introduced](http://www.hit.bme.hu/~buttyan/courses/BMEVIHIM219/2009/Chaum.BlindSigForPayment.1982.PDF) blind signatures at CRYPTO '82. A blind signature allows a signer to sign a message without seeing its original contents.

Blind signatures conceal the content from the signer and can also provide unlinkability. A signer who later sees a signature cannot tell which signing request produced it. RSA blind signatures are a common implementation.

#### Multisignatures

A multisignature is valid only if the holders of at least m of n public keys have signed (n >= m >= 1).

Multisignatures work well for collective decisions. For example, two parties to a transaction might appoint a third as arbitrator, with agreement between any two of the three enough to complete it. Bitcoin supports multisignatures, allowing several people to jointly manage the same funds.

#### Group Signatures

Group signatures, proposed by David Chaum and Eugene van Heyst in 1991, allow a member to sign anonymously on behalf of a group. A verifier can establish that the signature came from the group but cannot tell which member signed.

A group manager sets up the group. In a dispute, the manager can “open” a signature to identify the signer, so members are not anonymous to the manager.

#### Ring Signatures

Cryptographers Rivest, Shamir, and Tauman proposed ring signatures in 2001. A ring signature can be seen as a simplified group signature without a manager.

The signer selects a set of possible signers that includes the signer. Using their own private key and the public keys of the others, the signer can generate a signature without anyone else’s help. The other members may be unaware that they were included. Monero uses ring signatures to hide the real input of a transaction among a set of other inputs.

### Security

The security of digital signature algorithms rests on hard mathematical problems, but mistakes in implementation can defeat it.

For example, each ECDSA signature requires a random number k that must stay secret and never repeat. If k leaks, or if two signatures use the same k, an attacker can recover the private key.

In December 2010, at the 27th Chaos Communication Congress (27C3), the security team fail0verflow disclosed that Sony’s PS3 used the same k for every ECDSA signature, so any two signatures sufficed to recover the private key. Deterministic ECDSA ([RFC 6979](https://www.rfc-editor.org/info/rfc6979/)), which derives k from the private key and the message, avoids this problem, as does EdDSA.
