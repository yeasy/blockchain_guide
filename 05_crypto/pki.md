## PKI 体系

X.509 规范定义了证书和吊销列表的格式，但没有规定证书如何申请、审核、签发和分发。要安全地管理证书的整个生命周期，还需要公钥基础设施（Public Key Infrastructure，PKI）。

PKI 是基于公私钥实现安全传递消息和身份确认的通用框架，并不特指某种密码学技术或流程。相关的规范和实现有多种，例如 RSA 公司制定的 PKCS（Public Key Cryptography Standards）标准，以及 OpenSSL 等开源工具。

### PKI 基本组件

一般情况下，PKI 至少包括如下核心组件：

* CA（Certification Authority）：负责证书的颁发和吊销（Revoke），接收来自 RA 的请求，是最核心的部分；
* RA（Registration Authority）：验证用户身份，校验数据合法性，审核通过后发给 CA；
* 证书数据库：存放证书，多采用 X.500 系列标准格式，可以配合 LDAP 目录服务管理用户信息。

常见的操作流程为：用户通过 RA 申请证书，提供身份和认证信息；审核通过后，CA 生成证书并颁发给用户。用户如果需要撤销证书，再次向 CA 发出申请。

### 证书的签发

CA 签发证书，就是用自己的私钥对用户的公钥和身份信息签名。任何人都可以用 CA 的公钥验证该证书，验证成功即可信任其中的用户公钥。

公钥和私钥通常应由用户自己生成，CA 只对公钥签名，不接触私钥。对于公开信任的 TLS 服务器证书，[CA/B Forum Baseline Requirements](https://github.com/cabforum/servercert/blob/main/docs/BR.md) 明确禁止 CA 代替订阅者生成密钥对，也禁止接受使用由该 CA 先前生成的密钥对的申请。私有 PKI 如确需托管或代生成密钥，必须有明确的授权、用途边界和保护措施，并且不能用于需要不可抵赖性的签名私钥。

用户首先生成私钥和证书申请文件（Certificate Signing Request，CSR）。该文件包括公钥和一些基本信息，如域名、组织信息、地理位置等，并用对应的私钥签名，证明申请者确实持有私钥。CA 审核后据此签发证书，整个过程不会获知用户的私钥。

例如，使用开源软件 openssl 可以同时生成私钥和 CSR 文件：

```bash
$ openssl req -new -newkey rsa:2048 -sha256 \
    -keyout private.key -out for_request.csr \
    -subj "/C=CN/ST=Beijing/L=Beijing/O=Blockchain/OU=Dev/CN=example.com" \
    -addext "subjectAltName=DNS:example.com"
```

执行时会提示输入口令，用于加密保存私钥。浏览器以主体别名（Subject Alternative Name，SAN）检查域名，因此 CSR 中应包含 `subjectAltName`，只填写通用名（Common Name，CN）是不够的。如果省略 `-subj`，openssl 会逐项询问主体信息。

生成的私钥和 CSR 文件默认以 PEM 格式存储。CSR 文件的内容形如：

```text
-----BEGIN CERTIFICATE REQUEST-----
...base64-encoded CSR...
-----END CERTIFICATE REQUEST-----
```

可以用如下命令查看其明文：

```bash
$ openssl req -in for_request.csr -noout -text
Certificate Request:
    Data:
        Version: 1 (0x0)
        Subject: C=CN, ST=Beijing, L=Beijing, O=Blockchain, OU=Dev, CN=example.com
        Subject Public Key Info:
            Public Key Algorithm: rsaEncryption
                Public-Key: (2048 bit)
                Modulus:
                    ...2048-bit modulus omitted...
                Exponent: 65537 (0x10001)
        Attributes:
            Requested Extensions:
                X509v3 Subject Alternative Name:
                    DNS:example.com
    Signature Algorithm: sha256WithRSAEncryption
    Signature Value:
        ...signature omitted...
```

示例使用 2048 位 RSA 和 SHA-256。1024 位 RSA 和 SHA-1 签名不能再用于新的证书：[NIST SP 800-131A](https://csrc.nist.gov/pubs/sp/800/131/a/r2/final) 不允许用低于 2048 位的 RSA 或 SHA-1 生成签名。

用户自行生成私钥时，CA 没有备份。私钥文件一旦丢失便无法恢复，用对应公钥加密的内容也将无法解密。

### 证书的吊销

证书超出有效期后会失效。在此之前，如果私钥泄露或证书信息发生变化，用户可以向 CA 申请吊销。

CA 无法收回已经颁发出去的证书，因此需要定期发布证书吊销列表（Certificate Revocation List，CRL），记录已经吊销的证书序列号。验证证书时，除检查签名和有效期外，还应确认它不在吊销列表中。

CRL 会随吊销的证书增多而变大，更新也有延迟。为此，IETF 制定了在线证书状态协议（Online Certificate Status Protocol，OCSP，RFC 6960），支持向服务器实时查询单个证书的状态。不过，OCSP 会让 CA 获知用户访问了哪些网站，运营成本也较高。CA/B Forum 自 2024 年 3 月起将公开 TLS 证书的 OCSP 改为可选，并要求提供 CRL；Let's Encrypt 则在 2025 年 8 月[关闭了 OCSP 服务](https://letsencrypt.org/2025/08/06/ocsp-service-has-reached-end-of-life)。
