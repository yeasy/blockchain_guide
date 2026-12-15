## Digital Certificates

Distributing public keys is a critical step in asymmetric encryption and digital signatures. In theory, anyone can obtain a public key. But could someone have forged the public key file? Could someone have tampered with it in transit? If the public key itself is compromised, all security guarantees that depend on it break down.

Digital certificates address this problem. Like everyday certificates, they attest to the validity of the information they contain. For example, a digital certificate can establish that a public key belongs to a particular entity (an individual or organization) and ensure that any tampering is detectable. This allows users to distribute their public keys securely.

Digital certificates fall into two categories based on the intended use of the public key they protect. Encryption certificates typically protect public keys used for encryption. Signature certificates protect public keys used to verify signatures. A single certificate can contain both types of public keys.

A certification authority (CA) generally issues and vouches for a certificate. CAs that issue publicly trusted TLS certificates include DigiCert, GlobalSign, Sectigo, and Let's Encrypt. VeriSign is a legacy brand, and its public TLS certificate business is no longer an appropriate example of a current commercial CA. Users can also set up a local CA for use on a private network.

### The X.509 Certificate Specification

A digital certificate typically contains a set of certificate fields (version, serial number, signature algorithm, issuer information, validity period, subject, and **certified public key**), the algorithm the CA used to sign the certificate, and the signature value.

The most widely used standard today is version 3 of X.509, developed jointly by the ITU and ISO and profiled in RFC 5280. It defines the following certificate fields:

* Version Number: The version of the specification. The current version is 3, encoded as 0x2.
* Serial Number: A unique number the CA assigns to each certificate it issues and maintains for tracking and revocation. Together, the issuer information and serial number uniquely identify a certificate. The serial number must not exceed 20 bytes.
* Signature Algorithm: The algorithm used to generate the digital signature, such as sha256WithRSAEncryption or ecdsa-with-SHA256.
* Issuer: Information about the organization that issued the certificate, such as “C=CN, ST=Beijing, L=Beijing, O=org.example.com, CN=ca.org.example.com”.
* Validity: The period during which the certificate is valid, including the start and end times (for example, Not Before 2026-04-25-00-00UTC, Not After 2026-10-22-00-00UTC). The CA/B Forum Baseline Requirements limit the validity of publicly trusted TLS server certificates to 200 days starting 2026-03-15, 100 days starting 2027-03-15, and 47 days starting 2029-03-15. Private PKIs can set their own policies, but the limits for public TLS certificates should still be taken into account.
* Subject: The certificate holder's distinguished name, such as “C=CN, ST=Beijing, L=Beijing, CN=personA.org.example.com”.
* Subject Public Key Info: Information about the public key the certificate protects.
    * Public Key Algorithm: The algorithm the public key uses.
    * Subject Public Key: The public key itself.
* Issuer Unique Identifier (optional): A value that uniquely identifies the issuer. Only versions 2 and 3 support this field.
* Subject Unique Identifier (optional): A value that uniquely identifies the entity that holds the certificate. Only versions 2 and 3 support this field.
* Extensions (optional): The certificate may include the following extensions:
    * Subject Key Identifier: An identifier that distinguishes among an entity's multiple key pairs.
    * Basic Constraints: Typically indicates whether the certificate belongs to a CA.
    * Authority Key Identifier: An identifier for the public key of the CA that issued the certificate.
    * Authority Information Access: Addresses of services related to certificate issuance, such as locations for retrieving the issuer's certificate and querying certificate revocation list information.
    * CRL Distribution Points: Locations where certificate revocation lists are published.
    * Key Usage: Indicates the certificate's intended uses or functions, such as Digital Signature or keyCertSign. Only CA certificates can specify `keyCertSign`. TLS server leaf certificates must not specify this usage.
    * Subject Alternative Name: Alternative names for the entity identified by the certificate. For example, the same certificate can represent *.org.example.com, org.example.com, *.example.com, and example.com.

The issuer must also sign the certificate contents with its private key to protect them against tampering.

### Certificate Formats

The X.509 specification generally recommends the PEM (Privacy Enhanced Mail) format for storing certificate-related files. Certificate files typically use the `.crt` or `.cer` extension, corresponding private key files use `.key`, and certificate request files use `.csr`. Sometimes all three use `.pem`.

PEM is a text format that typically consists of opening and closing markers surrounding a Base64-encoded content block.

Here is a simplified example of a PEM certificate file:

```text
-----BEGIN CERTIFICATE-----
...base64-encoded certificate...
-----END CERTIFICATE-----
```

You can use openssl to inspect its contents.

```bash

# openssl x509 -in example.com-cert.pem -noout -text
Certificate:
    Data:
        Version: 3 (0x2)
        Serial Number:
            22:13:22:47:3a:a4:0a:58:ea:dd:95:e7:b2:5e:84:8a
    Signature Algorithm: ecdsa-with-SHA256
        Issuer: C=US, ST=California, L=San Francisco, O=example.com, CN=example.com
        Validity
            Not Before: Apr 25 03:30:37 2026 GMT
            Not After : Oct 22 03:30:37 2026 GMT
        Subject: C=US, ST=California, L=San Francisco, O=example.com, CN=example.com
        Subject Public Key Info:
            Public Key Algorithm: id-ecPublicKey
                Public-Key: (256 bit)
                pub:
                    04:29:08:1d:9d:e6:24:21:0f:6c:86:d4:76:1f:ca:
                    cf:7c:d6:5b:50:bd:c3:19:d9:3b:07:f2:ca:b8:6b:
                    e9:a1:f0:59:11:16:dd:9a:4c:58:a5:1c:6e:c6:2e:
                    a7:99:1b:a2:e0:5c:d9:db:cc:15:48:28:3c:1a:1a:
                    15:82:7d:0f:44
                ASN1 OID: prime256v1
        X509v3 extensions:
            X509v3 Key Usage: critical
                Digital Signature
            X509v3 Extended Key Usage:
                TLS Web Server Authentication
            X509v3 Basic Constraints: critical
                CA:FALSE
            X509v3 Subject Alternative Name:
                DNS:example.com
            X509v3 Subject Key Identifier:
                48:03:F0:E6:7A:6C:13:1A:26:DB:19:EF:2E:5A:3B:79:86:79:44:EB:74:94:B1:7B:8D:28:EF:62:18:48:55:A8
    Signature Algorithm: ecdsa-with-SHA256
         30:45:02:21:00:ca:83:0e:d8:10:10:dd:cf:60:04:93:a4:d6:
         84:b2:5c:fe:f4:5d:19:38:75:3c:17:30:5e:ea:47:bd:a2:8c:
         b1:02:20:52:8b:00:da:60:58:5a:0c:a2:8d:d6:f7:5b:b3:25:
         e5:26:9d:b2:49:b7:c2:65:af:4d:01:ca:3b:ab:7c:0b:ef
```

Another format, DER (Distinguished Encoding Rules), stores certificates in binary form. You can convert certificates between DER and PEM.

### Certificate Chains of Trust

A certificate contains a great deal of information. Two of the most important items are the `certified public key` and the `CA's digital signature`. Verifying the CA's signature on the certificate with the CA's public key establishes the authenticity of the public key recorded in the certificate.

But how can you establish the authenticity of the CA public key used to verify the signature on an entity's certificate? After all, someone could have tampered with the CA's public key while you were obtaining it.

A certificate issued by a higher-level CA can authenticate a CA's public key. Certain root CAs establish a basis for trust by distributing their certificates in advance. For example, major operating systems and browsers typically come with certificates from several trusted CAs. These CAs sign their certificates with their own private keys, and the system recognizes the certificates as valid. The system can then validate intermediate CAs certified by those root CAs and any subordinate CAs further down the hierarchy. Together, the pretrusted root certificate, the intermediate certificates, and the end-entity certificate at the bottom form a complete chain of trust.

When you visit a website, your browser may ask whether you trust the site's certificate. This means the current system cannot validate the site's certificate through its chain of trust, so further checks are necessary. If any certificate in the chain is untrustworthy, all downstream certificates that depend on it lose that assurance.

Certificates form the basis for trusting public keys, so managing them securely throughout their lifecycle is critical. The PKI framework introduced in a later section covers the full range of certificate management activities, including generation, issuance, and revocation.
