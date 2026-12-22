## Digital Certificates

Anyone who uses asymmetric encryption or digital signatures must first solve the problem of distributing public keys. Public keys are not secret, but if someone replaces one with their own in transit, all security guarantees that depend on it break down.

In a digital certificate, a trusted authority attests that a public key belongs to a particular entity (an individual or organization). Any tampering is detectable, so public keys can be distributed securely.

Digital certificates fall into two categories based on the intended use of the public key. Encryption certificates contain keys used for encryption, and signature certificates contain keys used to verify signatures. Each certificate contains exactly one public key, which may be marked for more than one use.

A certification authority (CA) generally issues and vouches for a certificate. CAs that issue publicly trusted TLS certificates include DigiCert, GlobalSign, Sectigo, and Let’s Encrypt. Users can also set up a local CA for use on a private network.

### The X.509 Certificate Specification

A digital certificate typically has three parts. They are the certificate fields (version, serial number, signature algorithm, issuer information, validity period, subject, and **certified public key**), the algorithm the CA used to sign the certificate, and the signature value.

The most widely used standard today is version 3 of X.509, developed jointly by the ITU and ISO. RFC 5280 specifies how to use it on the Internet. It defines the following certificate fields:

* Version Number: The current version is 3, encoded as 0x2.
* Serial Number: A unique number the CA assigns to each certificate it issues, used for tracking and revocation. It must not exceed 20 bytes. Together, the issuer information and serial number uniquely identify a certificate.
* Signature Algorithm: The algorithm the CA used to sign the certificate, such as sha256WithRSAEncryption or ecdsa-with-SHA256.
* Issuer: Information about the organization that issued the certificate, such as “C=CN, ST=Beijing, L=Beijing, O=org.example.com, CN=ca.org.example.com”.
* Validity: The start and end times (for example, Not Before 2026-04-25-00-00UTC, Not After 2026-10-22-00-00UTC). The [CA/B Forum Baseline Requirements](https://cabforum.org/2025/04/11/ballot-sc081v3-introduce-schedule-of-reducing-validity-and-data-reuse-periods/) limit the validity of publicly trusted TLS server certificates to 200 days starting 2026-03-15, 100 days starting 2027-03-15, and 47 days starting 2029-03-15. Private PKIs can set their own policies.
* Subject: The certificate holder’s distinguished name, such as “C=CN, ST=Beijing, L=Beijing, CN=personA.org.example.com”.
* Subject Public Key Info:
    * Public Key Algorithm: The algorithm the public key uses.
    * Subject Public Key: The public key itself.
* Issuer Unique Identifier and Subject Unique Identifier: Optional fields that only versions 2 and 3 support. RFC 5280 does not allow CAs to use them in new certificates.
* Extensions: Optional fields that only version 3 supports. Common extensions include the following:
    * Subject Key Identifier: An identifier for the subject’s public key that distinguishes among an entity’s multiple key pairs.
    * Authority Key Identifier: An identifier for the issuer’s public key.
    * Basic Constraints: Indicates whether the certificate is a CA certificate and how many intermediate certificates may appear below it.
    * Authority Information Access: Addresses of services related to the issuer, such as locations for retrieving the issuer’s certificate and querying OCSP.
    * CRL Distribution Points: Locations where certificate revocation lists are published.
    * Key Usage: The certificate’s intended uses, such as Digital Signature or keyCertSign. Only CA certificates can specify `keyCertSign`. TLS server certificates must not specify this usage.
    * Subject Alternative Name: One or more identities that the certificate represents, such as *.org.example.com and org.example.com. Browsers check domain names against this field.

The issuer signs these contents with its private key to protect them against tampering.

### Certificate Formats

X.509 certificates use a binary encoding called DER (Distinguished Encoding Rules). To store and transmit them as text, they are often converted to PEM (Privacy Enhanced Mail) format, which Base64-encodes the DER content and adds opening and closing markers. You can convert certificates between the two formats.

Certificate files typically use the `.crt` or `.cer` extension, corresponding private key files use `.key`, and certificate request files use `.csr`. Files in PEM format sometimes all use `.pem`.

Here is what a PEM certificate file looks like:

```text
-----BEGIN CERTIFICATE-----
...base64-encoded certificate...
-----END CERTIFICATE-----
```

You can use openssl to inspect its contents. The example below is a self-signed test certificate, so its issuer and subject are the same.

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

### Certificate Chains of Trust

The two most important items in a certificate are the `certified public key` and the `CA's digital signature`. If the CA’s public key verifies the CA’s signature on the certificate, you can trust the public key recorded in it.

But how can you trust the CA’s public key? Someone could have tampered with it while you were obtaining it.

A certificate issued by a higher-level CA can authenticate a CA’s public key. At the top, root CAs establish trust by distributing their certificates in advance. Major operating systems and browsers come with certificates from several trusted root CAs. Each root CA signs its certificate with its own private key, and the system simply treats the certificate as trusted. The system then trusts the intermediate CAs certified by those root CAs and any subordinate CAs further down the hierarchy. Together, the root certificate, the intermediate certificates, and the end-entity certificate at the bottom form a complete chain of trust.

If your browser warns that a website’s certificate is not trusted, a common cause is that the system cannot validate the certificate through its chain of trust, so further checks are necessary. If any certificate in the chain is untrustworthy, all downstream certificates that depend on it lose that assurance.

Certificates form the basis for trusting public keys, so their generation, issuance, and revocation all need secure management. The next section introduces PKI, a framework that covers all of these steps.
