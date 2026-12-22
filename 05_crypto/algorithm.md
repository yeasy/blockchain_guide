## 加解密算法

加解密算法按加密和解密是否使用同一个密钥，分为对称加密和非对称加密两类。

算法类型 | 特点 | 优势 | 缺陷 | 代表算法
------  | --- | --- | --- | -------
对称加密 | 加解密的密钥相同 | 计算效率高 | 需提前共享密钥，易泄露 | AES、SM4、ChaCha20、DES、3DES、IDEA
非对称加密 | 加解密的密钥不相同 | 无需提前共享密钥 | 计算效率低，需确认公钥归属，否则可能遭受中间人攻击 | RSA、ElGamal、椭圆曲线算法

### 加解密系统基本组成

现代加解密系统的核心是算法和密钥。算法一般是公开的，安全性依靠对密钥的保护，必要时可以使用特殊硬件。密钥需要用安全的随机源生成。对同一种算法来说，密钥越长，越难暴力破解。

加解密的典型过程如下图所示。加密算法用加密密钥把明文变成密文，解密算法用解密密钥把密文恢复为明文。

![加解密的基本过程：加密算法用加密密钥把明文变成密文，解密算法用解密密钥恢复明文](_images/basic_flow.svg)

对称加密（Symmetric Cryptography，又称共有密钥加密，Common-key Cryptography）和非对称加密（Asymmetric Cryptography，又称公钥加密，Public-key Cryptography）适用于不同的需求，也可以组合使用，形成混合加密机制。

### 对称加密算法

对称加密速度快，空间占用小，适合处理大量数据。

缺点是参与方需要提前持有同一个密钥，任何一方泄露都会破坏安全性。在不安全的通道中分发密钥，需要借助 Diffie–Hellman 协商协议或非对称加密算法。

对称密码从实现原理上分为两种：分组加密将明文切分为定长数据块，以块为单位加密；序列加密则用不断变化的密钥流逐位或逐字节处理数据，可以边接收边加密。

**分组加密**的代表算法包括：

* DES（Data Encryption Standard）：1977 年被美国采纳为联邦信息处理标准 FIPS PUB 46，最后一版为 1999 年的 FIPS 46-3，[2005 年撤销](https://csrc.nist.gov/pubs/fips/46-3/final)。分组长度为 64 位，密钥为 64 位，其中 8 位用于校验，有效长度只有 56 位，已经很容易被暴力破解；
* 3DES：依次执行加密 --> 解密 --> 加密三次 DES 操作，强度优于 DES，但效率低、分组短。美国国家标准与技术研究院（NIST）从 2024 年起[不再允许](https://csrc.nist.gov/news/2023/nist-to-withdraw-sp-800-67-rev-2)用它加密新数据；
* AES（Advanced Encryption Standard）：1997~2000 年 NIST 从 15 个候选算法中评选出 Rijndael 算法（由比利时密码学家 Joan Daemen 和 Vincent Rijmen 发明）作为 AES，取代 DES，标准为 FIPS 197。分组长度固定为 128 位，支持 128、192、256 位三种密钥长度，分别称为 AES-128、AES-192、AES-256。AES 处理速度快，目前没有实用的破解方法；
* IDEA（International Data Encryption Algorithm）：1991 年由密码学家来学嘉与 James Massey 提出，用于替代 DES，分组长度为 64 位，密钥长度为 128 位，现在已较少使用；
* SM4：中国商用密码标准（GB/T 32907-2016）中的分组算法，分组和密钥长度均为 128 位。

**序列加密**又称流加密。1949 年，香农证明，如果每次都用与明文等长且不重复使用的随机密钥对明文加密（即“一次性密码本”），就可以实现完善保密性（Perfect Secrecy）。序列密码借鉴了这一思路，用较短的密钥生成伪随机密钥流，因此不具备完善保密性。目前常用的是 ChaCha20；早期流行的 RC4 已被发现存在严重偏差，2015 年起[禁止用于 TLS](https://datatracker.ietf.org/doc/rfc7465/)。

对称加密的双方持有同一个密钥，无法证明消息出自哪一方，因此不能用于数字签名。

*注：分组加密每次只能处理固定长度的明文，对于更长的内容需要采用一定模式进行分割。CBC（Cipher Block Chaining）和 CTR（Counter）等模式只提供机密性，单独使用时无法防止密文被篡改。实践中应优先使用同时提供认证的 AEAD 算法（如 AES-GCM、ChaCha20-Poly1305），确有必要时采用正确的 Encrypt-then-MAC 组合。*

### 非对称加密算法

非对称加密使用一对不同的密钥：公钥（Public Key）可以公开，任何人都能用它加密；私钥（Private Key）由接收者自己保管，用于解密。私钥一般随机生成，公钥由私钥计算得到。

公钥可以在公开通道中传输，但发送者需要确认它确实属于接收者。非对称加密的处理速度往往比对称加密慢几个数量级；要达到相同的安全强度，所需的密钥也更长。

非对称加密算法的安全性建立在大数质因子分解、离散对数等数学难题之上。代表算法包括：

* RSA：1978 年由 Ron Rivest、Adi Shamir、Leonard Adleman 共同发表，三人因此获得 2002 年图灵奖。算法利用了大数难以分解质因子的特性，但还没有证明破解 RSA 与大数分解同样困难，或许存在绕过大数分解的解密方法；
* ElGamal：由 Taher ElGamal 设计，利用了模运算下难以求解离散对数的特性，被应用在 PGP 等安全工具中；
* 椭圆曲线算法（Elliptic Curve Cryptography，ECC）：1985 年由 Neal Koblitz 和 Victor Miller 分别独立提出，基于椭圆曲线上的离散对数难题，用较短的密钥就能达到较高的安全强度，已进入 NIST FIPS 186-5、ISO/IEC 14888-3 等标准。密码学家 Daniel J. Bernstein 于 2006 年提出 Curve25519 曲线，构建在其上的 X25519 密钥交换算法和 2011 年提出的 Ed25519 签名算法，因设计公开、性能好而得到广泛应用；
* SM2：中国国家密码管理局于 2010 年 12 月 17 日发布的椭圆曲线公钥密码算法，包括数字签名、密钥交换和公钥加密，国家标准为 GB/T 32918。

密钥长度不能跨算法直接比较。按照 [NIST 的估计](https://nvlpubs.nist.gov/nistpubs/SpecialPublications/NIST.SP.800-57pt1r5.pdf)，2048 位 RSA 约相当于 112 位对称密钥的强度，3072 位 RSA 和 256 位椭圆曲线算法约为 128 位。目前商用场景的 RSA 密钥至少应为 2048 位。

非对称算法适合签名和密钥协商，不适合加密大量数据。签名与验签的相对开销随算法而异：RSA 的公钥指数很小，验签比签名快 1~2 个数量级；ECDSA、Ed25519、SM2 等椭圆曲线算法则通常签名快于验签。

#### 选择明文攻击

公钥是公开的，任何人都可以用它加密任意明文。如果同样的明文总是得到同样的密文，攻击者就可以加密自己猜测的明文，再与截获的密文比对。这是一种选择明文攻击。

因此，实用的公钥加密方案都会引入随机性，使同样的明文每次加密得到不同的结果。一种做法是先在明文中加入随机填充，再进行加密，如 RSA-OAEP；另一种做法是每次随机生成一个对称密钥来加密明文，再用公钥加密这个对称密钥。

### 混合加密机制

混合加密机制先用计算开销较高的非对称算法建立临时的对称密钥（又称会话密钥），再用开销较低的对称加密处理大量数据。

最常见的应用是安全超文本传输协议（Hypertext Transfer Protocol Secure，HTTPS）。HTTP 以明文传输数据，HTTPS 则用传输层安全协议（Transport Layer Security，TLS）加密 HTTP 通信，TLS 的前身是安全套接层协议（Secure Sockets Layer，SSL）。

SSL 由 Netscape 于 1994 年设计，v2.0 和 v3.0 曾得到大量应用，但都存在严重缺陷，IETF 分别在 2011 年和 2015 年将两者废弃。2014 年公开的 POODLE 攻击针对 SSL 3.0；2016 年公开的 DROWN 攻击则表明，服务器只要仍支持 SSL 2.0，使用同一私钥的 TLS 连接也会受到威胁。IETF 在 SSL 3.0 的基础上制定了 TLS：2008 年 8 月发布 TLS 1.2（RFC 5246），2018 年 8 月发布 TLS 1.3（RFC 8446，2026 年 7 月由 [RFC 9846](https://www.rfc-editor.org/info/rfc9846/) 取代，协议版本不变）。TLS 1.3 减少了握手往返，并删去了不安全的算法。除 Web 服务外，TLS 也用于电子邮件、实时消息、音视频通话等场景。

早期版本的 TLS 支持 RSA 密钥传输（TLS_RSA），其握手过程可以简化为如下步骤：

![RSA 密钥传输方式的 TLS 握手：R1、R2 以明文交换，R3 用服务器公钥加密后传送，双方由三者算出相同的主密钥](_images/tls_handshake.svg)

*此图适用于 TLS 1.2 及更早版本，TLS 1.3 已移除这种方式。编号对应下面的步骤，蓝线为加密传送的 R3。*

1. 客户端浏览器向服务器发送随机数 R1、支持的加密算法套件（Cipher Suite）、协议版本、压缩算法等，内容为明文。
2. 服务器返回随机数 R2、选定的加密算法套件和协议版本，以及服务器证书，内容同样为明文。
3. 浏览器用预置的根证书验证证书链，并检查证书是否对应要访问的域名。
4. 浏览器生成随机数 R3（又叫 Pre-Master Secret），用证书中的公钥加密后发送给服务器，服务器用私钥解密。双方用伪随机函数，由 R1、R2 和 R3 计算出相同的主密钥（Master Secret）。
5. 双方再由主密钥派生出会话密钥，用选定的对称加密算法（如 AES）保护后续通信。

R1 和 R2 都是公开的，会话的安全性完全取决于 R3。因此这种方式不具备前向安全性：服务器私钥一旦泄露，被记录下来的历史会话就可能被解密。TLS 1.3 移除了静态 RSA 和静态 Diffie–Hellman 密码套件，只保留具备前向安全性的公钥密钥交换。双方通过临时椭圆曲线 Diffie–Hellman（ECDHE）等算法协商密钥，证书中的 RSA、ECDSA 或 EdDSA 公钥只用于验证握手签名，确认服务器身份。

TLS 1.2 的加密算法套件指定了如下几类算法：

* 密钥交换算法：负责协商对称密钥，应选择 ECDHE。2026 年 7 月发布的 [RFC 10015](https://www.rfc-editor.org/info/rfc10015/) 禁止在 TLS 1.2 中使用 RSA 密钥传输和有限域 Diffie–Hellman（包括 DHE），也不建议使用静态 ECDH；
* 身份认证算法：负责验证身份，常见类型包括 RSA、ECDSA；
* 数据加密算法：对通信内容进行对称加密，常见类型包括 AES、ChaCha20；
* 消息认证算法：验证消息的完整性和真实性。旧式套件使用 HMAC，AEAD 套件则由 GCM 或 Poly1305 产生认证标签。SHA 本身只是摘要算法，不等同于 MAC。

以 TLS 1.2 套件 “TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384” 为例：

* 密钥交换算法是 ECDHE（Elliptic Curve Diffie–Hellman Ephemeral），每次会话都用新的临时密钥，保障前向安全性；
* 身份认证算法是 ECDSA（Elliptic Curve Digital Signature Algorithm），服务器用它对密钥交换参数签名；
* 数据加密算法是 AES-256-GCM，密钥长度为 256 位，分组长度仍为 128 位；GCM 同时提供机密性和认证标签；
* SHA384 是该套件的 Hash 算法，用于伪随机函数派生密钥和握手完整性校验。

新系统应优先使用 TLS 1.3，需要兼容旧客户端时再启用 TLS 1.2。推荐的加密算法套件如下，前三个用于 TLS 1.3，后三个用于 TLS 1.2：

* TLS_AES_256_GCM_SHA384
* TLS_CHACHA20_POLY1305_SHA256
* TLS_AES_128_GCM_SHA256
* TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384
* TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384
* TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256

*注：TLS 1.0 和 TLS 1.1 已被 IETF 废弃，与 SSL 一样不应再启用。*

### 离散对数与 Diffie–Hellman 密钥交换协议

Diffie–Hellman（DH）密钥交换协议由惠特菲尔德·迪菲（Bailey Whitfield Diffie）和马丁·赫尔曼（Martin Edward Hellman）于 1976 年提出，可以在不安全的信道中协商对称密钥。

该协议基于离散对数问题（Discrete Logarithm Problem，DLP）：对于一个很大的素数 p，已知 g 为模 p 乘法群的原根，给定任意 x，可以很快算出 X=g^x mod p；但已知 p、g 和 X，逆向求解 x 很难，目前没有已知的高效经典算法。ECC 类算法则基于椭圆曲线上的同类问题。

以 Alice 和 Bob 两人协商为例，基本交换过程如下：

* Alice 和 Bob 先公开商定 p，g；
* Alice 自行选取私密的整数 x，计算 X=g^x mod p，发送 X 给 Bob；
* Bob 自行选取私密的整数 y，计算 Y=g^y mod p，发送 Y 给 Alice；
* Alice 根据 x 和 Y，求解共同密钥 Z_A=Y^x mod p；
* Bob 根据 X 和 y，求解共同密钥 Z_B=X^y mod p。

在 mod p 的前提下，Y^x=(g^y)^x=g^(xy)=(g^x)^y=X^y，因此两人得到的结果相同。信道监听者即使知道 p、g、X 和 Y，也难以算出 Z。

DH 协议本身不认证对方身份。主动攻击者可以分别与 Alice 和 Bob 协商密钥，从中转发消息，因此实际使用时要用数字签名或证书认证双方交换的参数。

### 安全性

密码算法的安全性证明大多依赖数学难题足够困难这一假设，也不涵盖实现错误、参数不当或误用。

应选用公开且经过长期检验的算法和实现，不要自行设计。安全的算法即使公开全部细节，也不会影响其强度；靠隐藏算法来保密，往往经不起分析和攻击。

### 抗量子密码算法（Post-Quantum Cryptography）

Shor 算法表明，足够强大的量子计算机可以在多项式时间内求解大数分解和离散对数问题，RSA 和 ECC 都会因此失效。区块链的交易签名普遍依赖 ECC，需要提前规划向抗量子密码算法（PQC）迁移。

2024 年 8 月，NIST 发布了首批抗量子密码标准 FIPS 203、204 和 205。按照 NIST 2026 年 10 月发布的[迁移指南](https://csrc.nist.gov/pubs/ir/8547/final)，RSA、ECDSA、EdDSA 等算法将在 2030 年后弃用，2035 年后不再允许使用。

主要的抗量子算法路线包括：

*   **基于格的密码（Lattice-based Cryptography）**：标准化进展最快，包括由 **Kyber** 演变而来的 ML-KEM（FIPS 203，用于密钥封装）和由 **Dilithium** 演变而来的 ML-DSA（FIPS 204，用于数字签名）。计算速度快，公钥、密文和签名的尺寸适中。同类的签名算法 Falcon（FN-DSA）仍在标准化。
*   **基于哈希的签名（Hash-based Signature）**：如由 **SPHINCS+** 演变而来的 SLH-DSA（FIPS 205）。安全性只依赖哈希函数，比较稳健，但签名体积较大。
*   **基于编码的密码（Code-based Cryptography）**：McEliece 算法历史悠久且从未被攻破，但公钥达数百 KB 至 1 MB 以上，限制了应用。NIST 于 2025 年选定同类的 [HQC](https://www.nist.gov/news-events/news/2025/03/nist-selects-hqc-fifth-algorithm-post-quantum-encryption) 作为 ML-KEM 的备份，标准计划于 2027 年完成。
*   **多变量密码（Multivariate Cryptography）**：签名速度快且较短，但公钥较大。曾进入 NIST 决选的 Rainbow 在 2022 年[被攻破](https://eprint.iacr.org/2022/214)，UOV 等方案仍在评估。

在 TLS 1.3 中，已有把 ML-KEM 与椭圆曲线算法组合使用的[标准](https://datatracker.ietf.org/doc/rfc10024/)，只要其中一种未被攻破，会话密钥仍然安全。区块链的迁移更困难，因为签名要上链保存并由所有节点验证：secp256k1 签名约 64 字节，ML-DSA-44 为 2420 字节，SLH-DSA 的 128 位参数集至少为 7856 字节。以太坊的[路线图](https://ethereum.org/roadmap/security/quantum-resistance/)是先通过账户抽象（Account Abstraction）让钱包选用新的签名类型，再升级验证者签名。
