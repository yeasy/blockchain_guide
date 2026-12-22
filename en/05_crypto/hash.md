## Hash Algorithms and Digital Digests

### Definition

Hash algorithms, also known as fingerprint or digest algorithms, map a binary plaintext string of arbitrary length to a shorter, usually fixed-length binary string called a hash value. It is difficult to find two different plaintexts that produce the same hash value.

For example, the following command computes the SHA-256 hash of “hello blockchain world, this is yeasy@github”.

```bash
$ printf '%s' "hello blockchain world, this is yeasy@github" | shasum -a 256
ea0dc185c59d967f4a19340ca9f18cb7bb5e2b2ce2c7522474ddd4903f44e061  -
```

The example avoids `echo`, which appends a newline and would produce a completely different hash.

If a file’s SHA-256 hash is also `ea0dc185c59d967f4a19340ca9f18cb7bb5e2b2ce2c7522474ddd4903f44e061`, you can conclude with very high probability that the file contains “hello blockchain world, this is yeasy@github” without inspecting its contents.

In addition to comparing content quickly, hashing is often used in content-based addressing and naming.

A good hash algorithm has the following properties:

* Fast computation. Given the original input and the hash algorithm, you can compute the hash value with limited time and resources.
* Difficulty of inversion. Given one or more hash values, recovering the original input in a limited amount of time is practically impossible.
* Input sensitivity. Any change to the original input should produce a substantially different hash value.
* Collision resistance. It is difficult to find two different plaintexts that produce the same hash value, an event known as a collision.

Collision resistance comes in two forms. An algorithm has *weak collision resistance* if, given a particular plaintext, it is infeasible to find another plaintext that collides with it. It has *strong collision resistance* if it is infeasible to find any two distinct plaintexts that collide.

### Common Algorithms

Common hash algorithms include the internationally used Message Digest (MD) and Secure Hash Algorithm (SHA) families, as well as China’s SM3 algorithm.

The two main algorithms in the MD family are MD4 and MD5. Ronald L. Rivest of MIT designed MD4 (RFC 1320) in 1990 and an improved version, MD5 (RFC 1321), in 1991. Both process input in 512-bit blocks and produce a 128-bit output. In 2004, Xiaoyun Wang’s team published actual collisions for both. Neither should be used where security matters.

The U.S. National Institute of Standards and Technology (NIST) publishes the SHA standards. The first version, now called SHA-0, was designed by the National Security Agency (NSA) and published in 1993. A theoretical attack followed in 1998 and an actual collision in 2004. The 1995 revision, SHA-1, produces a 160-bit hash value and uses design principles similar to those of MD4. In 2005, Xiaoyun Wang’s team reduced the complexity of a collision attack on SHA-1 from 2^80 to about 2^69. In 2017, Google and the Dutch research institute CWI found the first actual collision (SHAttered) with about 2^63.1 operations. NIST no longer allows SHA-1 for generating digital signatures and plans to retire it completely [by the end of 2030](https://www.nist.gov/news-events/news/2022/12/nist-retires-sha-1-cryptographic-algorithm).

The most widely used hash algorithms today belong to SHA-2, a later NIST family that includes SHA-224, SHA-256, SHA-384, and SHA-512. In 2015, NIST published the SHA-3 standard, based on Keccak, the winner of a public competition. Its internal structure differs from that of SHA-2, so it can serve as a replacement if SHA-2 runs into trouble. Ethereum adopted Keccak-256 before the standard was final. Its padding rule differs from that of the standardized SHA3-256, so the two produce different hashes for the same input and are not interchangeable.

On December 17, 2010, China’s State Cryptography Administration announced the [SM3 cryptographic hash algorithm](https://www.oscca.gov.cn/sca/xxgk/2010-12/17/content_1002389.shtml), which produces a 256-bit output. It later became the industry standard GM/T 0004-2012 and the national standard GB/T 32905-2016. SM3 is used in China for digital signatures, authentication, and other applications.

### Performance

Most hash algorithms are compute-bound and benefit from hardware acceleration. For example, a standard FPGA can achieve throughput of several Gbps when computing SHA-256 hashes. Dedicated chips are faster still.

Some hash algorithms deliberately use more memory. For example, scrypt requires so much memory that a faster processor alone does little to speed it up. This gives it some resistance to attacks that rely on dedicated chips.

### Digital Digests

One important use of hash algorithms is to generate digital digests. Hashing the original digital content produces a digest that stands in for it. Because hash functions resist collisions, a digest can reveal tampering.

For example, some websites publish a digest alongside each file available for download. After downloading a file, you can compute its digest and compare it with the published value to detect corruption or substitution. This works only if the digest comes from a trusted source. An attacker who can change both the file and the digest on the web page can defeat the check.

### Hash Attacks and Defenses

Hash algorithms do not encrypt data and cannot protect the confidentiality of information. They are useful, however, for storing login passwords. If a site stores passwords in plaintext, a database breach exposes every account.

A general-purpose fast hash, as in SHA-256(password), is also unsuitable for storing passwords. Users often choose weak passwords such as password or 123456. Attackers can compute the hashes of these passwords in advance and look up leaked hashes to recover the originals. Attacks that trade storage space for time include dictionary attacks and rainbow table attacks. Rainbow tables save space compared with dictionaries by storing only the first and last values of each hash chain.

The server should use a dedicated password hash or a password-based key derivation function (KDF), with a separate random salt and appropriate cost parameters for each password. A salt need not be secret and is stored alongside the hash. It defeats precomputed rainbow tables and keeps identical passwords from producing identical hashes. Cost parameters make each guess more expensive and can be raised as hardware improves. To verify a password, the server recomputes the hash with the same parameters and compares the results.

[OWASP](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html) recommends Argon2id as the first choice and scrypt when Argon2id is unavailable. It reserves bcrypt for legacy systems. Systems subject to FIPS requirements should use PBKDF2-HMAC-SHA-256 with at least 600,000 iterations.

Higher-risk applications can also use a pepper, a secret value stored separately on the server and used in an HMAC or encryption step. A pepper cannot replace the salt or cost parameters and should never be stored in the same database as the password hashes. Ideally, it should reside in an HSM, a TEE, or a separate key management system.
