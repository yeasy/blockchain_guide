## Hash Algorithms and Digital Digests

### Definition

Hash algorithms, also known as fingerprint or digest algorithms, are a fundamental and important class of algorithms. They map a binary plaintext string of arbitrary length to a shorter, usually fixed-length binary string called a hash value. It is difficult to find two different plaintexts that produce the same hash value.

For example, the following command computes the SHA-256 hash of “hello blockchain world, this is yeasy@github”.

```bash
$ echo "hello blockchain world, this is yeasy@github"|shasum -a 256
db8305d71a9f2f90a3e118a9b49a4c381d2b80cf7bcef81930f30ab1832a3c90
```

If a file’s SHA-256 hash is also `db8305d71a9f2f90a3e118a9b49a4c381d2b80cf7bcef81930f30ab1832a3c90`, you can conclude with very high probability that the file contains “hello blockchain world, this is yeasy@github” without inspecting its contents.

In addition to comparing content quickly, hashing is often used in content-based addressing and naming algorithms.

A good hash algorithm has the following properties:

* Fast computation. Given the original input and the hash algorithm, you can compute the hash value with limited time and resources.
* Difficulty of inversion. Given one or more hash values, recovering the original input in a limited amount of time is practically impossible.
* Input sensitivity. Any change to the original input should produce a substantially different hash value.
* Collision resistance. It is difficult to find two different plaintexts that produce the same hash value, an event known as a collision.

Collision resistance comes in two forms, weak and strong. An algorithm has *weak collision resistance* if, given a particular plaintext, it is infeasible to find another plaintext that collides with it. More generally, an algorithm has *strong collision resistance* if it is infeasible to find any two distinct plaintexts that collide.

Many applications also require a fixed-length hash value for inputs of any length.

### Common Algorithms

Common hash algorithms include the internationally used Message Digest (MD) and Secure Hash Algorithm (SHA) families, as well as China’s SM3 algorithm.

The two main algorithms in the MD family are MD4 and MD5. Ronald L. Rivest of MIT designed MD4 (RFC 1320) in 1990. It produces a 128-bit output. MD4 has proved insecure. In 1991, Rivest developed MD5 (RFC 1321) as an improved version of MD4. Like MD4, it processes input in 512-bit blocks and produces a 128-bit output. MD5 is more secure than MD4, but it is more complex and slightly slower. Researchers demonstrated an MD5 collision in 2004. MD5 no longer provides adequate security for commercial use.

The U.S. National Institute of Standards and Technology (NIST) solicited proposals for and standardized the SHA family. The first implementation, SHA-0, appeared in 1993 and was broken in 1998. A more secure revision, SHA-1, appeared in 1995 and produces a 160-bit hash value. SHA-1 uses design principles similar to those of MD4. In 2005, Xiaoyun Wang’s team proposed a theoretical attack that reduced the attack complexity from 2^80 to about 2^69, though the team had not yet demonstrated an actual collision. In 2017, Google and CWI jointly demonstrated the first practical collision attack as part of the SHAttered project, with a complexity of about 2^63.1. This showed that SHA-1 could no longer meet commercial security requirements.

To improve security, NIST later standardized SHA-224, SHA-256, SHA-384, and SHA-512, collectively known as SHA-2. In 2015, NIST officially released the next-generation SHA-3 standard, based on the Keccak algorithm. Although standardized, SHA-3 remains less widely used than SHA-2 in practice. Its main uses today are in specific applications such as digital signatures and random number generation.

On December 17, 2010, China’s State Cryptography Administration announced the SM3 cryptographic hash algorithm. In 2012, it published the algorithm as the cryptography industry standard GM/T 0004-2012, *SM3 Cryptographic Hash Algorithm*. This established a public hash algorithm standard for China’s commercial cryptography system. SM3 is now widely used in digital signatures, authentication, and other applications.

*Note: Xiaoyun Wang, a professor at Tsinghua University and a member of the Chinese Academy of Sciences, led the work that produced both the practical MD5 collision and the first theoretical attack on SHA-1. Google and CWI demonstrated the first practical SHA-1 collision in 2017.*

### Performance

Most hash algorithms are compute-bound and run faster on more powerful processors. Hardware acceleration can therefore improve hashing performance. For example, a standard FPGA can easily achieve throughput of several Gbps when computing SHA-256 hashes. Dedicated chips can achieve even higher throughput.

Some hash algorithms are not compute-bound. For example, scrypt requires substantial amounts of memory, making it difficult to accelerate hashing simply by using a faster processor. Such algorithms can effectively guard against attacks that exploit the computing power of dedicated chips.

### Digital Digests

One important use of hash algorithms is to generate digital digests. A digital digest is a unique value obtained by hashing the original digital content.

Digital digests rely on the collision resistance of hash functions to detect tampering.

You may have noticed that some websites provide a digital digest alongside each file available for download. After downloading a file, you can compute its digest locally and compare it with the published value to verify that the file has not been tampered with.

### Hash Attacks and Defenses

Hash algorithms do not encrypt data and cannot protect the confidentiality of information.

Hashing is useful, however, for storing login passwords. For example, a website must verify a user’s username and password at login. If the site stores passwords in plaintext, a database breach could have devastating consequences. Website database breaches are common both in China and elsewhere.

Never store passwords by applying a general-purpose fast hash directly, as in SHA-256(password). The server should use a dedicated password hash or a password-based key derivation function (KDF), such as Argon2id, scrypt, bcrypt, or PBKDF2, with a separate random salt and appropriate cost parameters for each password. The database typically stores the algorithm identifier, cost parameters, salt, and resulting hash. To verify a password, the server recomputes the hash with the same parameters and compares the results. This significantly increases the cost of offline password guessing even if the database is compromised.

Users sometimes choose weak passwords made up of common strings such as password or 123456. Some people collect these common passwords, compute their hashes, and compile the results into dictionaries. A hash can then serve as a lookup key to recover the original password quickly. Attacks that trade storage space for time include dictionary attacks and rainbow table attacks. Rainbow tables save space compared with dictionaries by storing only the first and last values of each hash chain.

Defending against these attacks requires salting. A salt need not be secret. It must be random, unique to each account, and stored alongside the hash. Salting prevents the use of precomputed rainbow tables and keeps identical passwords from producing identical hashes. Cost parameters should also be adjustable as hardware becomes more powerful. For example, OWASP recommends Argon2id as the first choice, with alternatives such as scrypt, bcrypt, or PBKDF2 when Argon2id is unavailable. Systems subject to FIPS requirements can use PBKDF2-HMAC-SHA-256 with a sufficiently high iteration count.

Higher-risk applications can also use a pepper, a secret value stored separately on the server and used in an HMAC or encryption step in addition to password hashing. A pepper cannot replace the salt or cost parameters and should never be stored in the same database as the password hashes. Ideally, it should reside in an HSM, a TEE, or a separate key management system.
