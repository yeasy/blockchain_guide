## 数字证书

使用非对称加密和数字签名，首先要解决公钥的分发问题。公钥虽然公开，但如果有人在传输途中将其替换为自己的公钥，建立在其上的安全性就不复存在。

数字证书由可信的机构证明某个公钥属于某个实体（个人或组织），并使任何篡改都能被检测出来，从而实现公钥的安全分发。

根据公钥的用途，数字证书可以分为加密数字证书（Encryption Certificate）和签名验证数字证书（Signature Certificate）。每个证书只包含一个公钥，同一个公钥也可以同时标明多种用途。

一般情况下，证书由证书认证机构（Certification Authority，CA）签发和背书。公开信任的 TLS 证书 CA 包括 DigiCert、GlobalSign、Sectigo、Let's Encrypt 等。用户也可以自行搭建本地 CA 系统，在私有网络中使用。

### X.509 证书规范

数字证书一般由三部分组成：证书域（版本、序列号、签名算法类型、签发者信息、有效期、被签发主体、**签发的公开密钥**等），CA 使用的签名算法，以及 CA 的签名值。

目前使用最广泛的是 ITU 和 ISO 联合制定的 X.509 标准第 3 版，互联网上的用法由 RFC 5280 规定。其中定义了如下证书信息域：

* 版本号（Version Number）：目前为版本 3，值为 0x2；
* 序列号（Serial Number）：由 CA 为它所颁发的每个证书分配的唯一编号，用来追踪和撤销证书，最大不能超过 20 个字节。签发者信息和序列号一起，可以唯一标识一个证书；
* 签名算法（Signature Algorithm）：CA 签名所采用的算法，如 sha256WithRSAEncryption 或 ecdsa-with-SHA256；
* 颁发者（Issuer）：颁发证书单位的信息，如 “C=CN, ST=Beijing, L=Beijing, O=org.example.com, CN=ca.org.example.com”；
* 有效期（Validity）：证书的起止时间（如 Not Before 2026-04-25-00-00UTC，Not After 2026-10-22-00-00UTC）。对公开信任的 TLS 服务器证书，[CA/B Forum Baseline Requirements](https://cabforum.org/2025/04/11/ballot-sc081v3-introduce-schedule-of-reducing-validity-and-data-reuse-periods/) 规定的最长有效期自 2026-03-15 起为 200 天，2027-03-15 起为 100 天，2029-03-15 起为 47 天；私有 PKI 可按自身策略设置；
* 被签发主体（Subject）：证书拥有者的标识信息（Distinguished Name），如 “C=CN, ST=Beijing, L=Beijing, CN=personA.org.example.com”；
* 主体的公钥信息（Subject Public Key Info）：
    * 公钥算法（Public Key Algorithm）：公钥采用的算法；
    * 主体公钥（Subject Public Key）：公钥的内容；
* 颁发者唯一号（Issuer Unique Identifier）和主体唯一号（Subject Unique Identifier）：可选，仅版本 2、3 支持，RFC 5280 不允许 CA 在新证书中使用；
* 扩展（Extensions）：可选，仅版本 3 支持。常见的包括：
    * Subject Key Identifier：主体公钥的标识符，用于区分同一实体的多对密钥；
    * Authority Key Identifier：颁发者公钥的标识符；
    * Basic Constraints：指明该证书是否为 CA 证书，以及其下允许的中间证书层数；
    * Authority Information Access：与颁发者相关的服务地址，如颁发者证书的获取地址和 OCSP 查询地址；
    * CRL Distribution Points：证书吊销列表的发布地址；
    * Key Usage：证书的用途，如 Digital Signature、keyCertSign。`keyCertSign` 只能用于 CA 证书，TLS 服务器证书不能声明该用途；
    * Subject Alternative Name：证书所代表的身份，可以有多个，如 *.org.example.com、org.example.com 等。浏览器根据该字段检查域名。

证书的颁发者用自己的私钥对上述内容签名，以防止他人篡改。

### 证书格式

X.509 证书采用 DER（Distinguished Encoding Rules）二进制编码。为便于用文本方式保存和传输，常将其转换为 PEM（Privacy Enhanced Mail）格式，即对 DER 内容作 Base64 编码，并加上首尾标记。两种格式可以互相转换。

证书文件的后缀一般为 `.crt` 或 `.cer`，对应的私钥文件一般为 `.key`，证书请求文件为 `.csr`。PEM 格式的文件有时也统一用 `.pem` 作为后缀。

例如，证书文件的 PEM 格式如下所示：

```text
-----BEGIN CERTIFICATE-----
...base64-encoded certificate...
-----END CERTIFICATE-----
```

可以通过 openssl 工具来查看其内容。下面是一个自签名的测试证书，颁发者与主体相同。

```bash
$ openssl x509 -in example.com-cert.pem -noout -text
Certificate:
    Data:
        Version: 3 (0x2)
        Serial Number:
            02:b7:34:8a:19:fe:f8:8f:83:e1:b4:32:2c:4d:90:cc:8c:5e:95:78
        Signature Algorithm: ecdsa-with-SHA256
        Issuer: C=US, ST=California, L=San Francisco, O=example.com, CN=example.com
        Validity
            Not Before: Dec 22 15:32:38 2026 GMT
            Not After : Jun 20 15:32:38 2027 GMT
        Subject: C=US, ST=California, L=San Francisco, O=example.com, CN=example.com
        Subject Public Key Info:
            Public Key Algorithm: id-ecPublicKey
                Public-Key: (256 bit field, 128 bit security level)
                pub:
                    04:52:d8:10:4f:30:70:8c:33:38:49:85:e2:90:6a:8b:
                    34:7c:ef:40:b4:0f:15:97:64:b2:6f:44:a7:cb:5d:7a:
                    8f:5f:3f:9f:bd:92:16:93:31:4c:6b:52:55:9a:c5:7f:
                    2f:35:6b:b3:3a:3e:28:e5:6f:70:3f:c1:03:e7:f8:6f:
                    bb
                ASN1 OID: prime256v1
                NIST CURVE: P-256
        X509v3 extensions:
            X509v3 Subject Key Identifier:
                17:3F:75:0F:D8:AA:00:E8:4D:96:64:F5:7C:DA:F0:14:55:51:24:82
            X509v3 Subject Alternative Name:
                DNS:example.com
            X509v3 Basic Constraints: critical
                CA:FALSE
            X509v3 Key Usage: critical
                Digital Signature
            X509v3 Extended Key Usage:
                TLS Web Server Authentication
    Signature Algorithm: ecdsa-with-SHA256
    Signature Value:
        30:45:02:20:1f:b2:cb:8f:b3:c8:65:cd:4c:16:25:53:36:df:52:f6:f8:e1:c6:f9:
        1c:53:a9:3c:a2:a3:d5:8a:5c:06:72:a4:02:21:00:fc:88:75:e8:37:bb:4c:71:9a:
        1e:0c:9a:aa:93:da:d7:34:5b:9c:6d:08:65:d3:f9:44:57:e7:46:d1:ba:72:fd
```

### 证书信任链

证书中最重要的是 `签发的公开密钥` 和 `CA 数字签名` 两个信息。用 CA 的公钥验证通过证书上的 CA 签名，就能确认所记录的公钥是可信的。

那么，CA 的公钥自身又如何确认？它在获取过程中同样可能被篡改。

CA 的公钥可以由更上层的 CA 颁发证书来认证，最顶层的根 CA（Root CA）则通过预先分发证书来建立信任。主流操作系统和浏览器会预置一些权威根 CA 的证书，它们由根 CA 用自己的私钥签名，系统直接将其视为可信。经这些根 CA 认证的中间层 CA（Intermediate CA）和后继 CA 也会得到信任。从根证书，经过中间层证书，到最底层的实体证书，就构成一条完整的证书信任链。

浏览器访问网站时，如果提示证书不受信任，常见原因是该证书无法通过系统中的信任链验证，需要进行额外检查。信任链上任一证书不可靠，依赖它的所有后继证书都将失去保障。

可见，证书是公钥信任的基础，其生成、颁发、撤销都需要安全管理。下一节的 PKI 体系提供了这样一套完整的框架。
