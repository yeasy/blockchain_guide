## Public Key Infrastructure

The X.509 specification defines the formats of certificates and revocation lists. It does not cover how to request, review, issue, or distribute certificates. Managing certificates securely throughout their lifecycle requires a public key infrastructure (PKI).

PKI is a general framework that uses public and private keys to transmit messages securely and verify identities. It does not prescribe a particular cryptographic technique or procedure. Several specifications and implementations exist, including RSA’s Public Key Cryptography Standards (PKCS) and open source tools such as OpenSSL.

### Basic PKI Components

A PKI typically includes at least the following core components:

* Certification authority (CA): The central component of a PKI. It receives requests from the RA and issues and revokes certificates.
* Registration authority (RA): Verifies users’ identities, validates their data, and forwards approved requests to the CA.
* Certificate database: Stores certificates, typically in formats defined by the X.500 family of standards. It can work with an LDAP directory service to manage user information.

In a typical workflow, a user applies for a certificate through the RA and provides identity and authentication information. After approval, the CA creates the certificate and issues it to the user. To revoke the certificate, the user must submit another request to the CA.

### Certificate Issuance

To issue a certificate, a CA signs the user’s public key and identity information with its own private key. Anyone can then verify the certificate with the CA’s public key. Successful verification establishes trust in the user’s public key.

Users should generally generate their own key pairs. The CA signs only the public key and never sees the private key. For publicly trusted TLS server certificates, the [CA/B Forum Baseline Requirements](https://github.com/cabforum/servercert/blob/main/docs/BR.md) explicitly prohibit a CA from generating a key pair on a subscriber’s behalf. They also prohibit the CA from accepting a request that uses a key pair it previously generated. If a private PKI genuinely requires key escrow or key generation on a user’s behalf, it must have explicit authorization, a clearly defined scope of use, and safeguards. Neither practice is appropriate for private signing keys that require nonrepudiation.

The user first creates a private key and a certificate signing request (CSR) file. The CSR contains the public key and basic information such as the domain name, organization, and geographic location. It is signed with the corresponding private key to prove that the applicant holds that key. After reviewing the request, the CA issues the certificate without ever learning the private key.

For example, the open source openssl tool can generate both the private key and the CSR file:

```bash
$ openssl req -new -newkey rsa:2048 -sha256 \
    -keyout private.key -out for_request.csr \
    -subj "/C=CN/ST=Beijing/L=Beijing/O=Blockchain/OU=Dev/CN=example.com" \
    -addext "subjectAltName=DNS:example.com"
```

The command prompts for a pass phrase that encrypts the stored private key. Browsers check domain names against the Subject Alternative Name (SAN), so the CSR should include `subjectAltName`. Filling in the Common Name (CN) alone is not enough. Without `-subj`, openssl prompts for each part of the subject.

By default, openssl stores the private key and CSR files in PEM format. The CSR file looks like this:

```text
-----BEGIN CERTIFICATE REQUEST-----
...base64-encoded CSR...
-----END CERTIFICATE REQUEST-----
```

The following command displays its decoded contents:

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

This example uses 2048-bit RSA and SHA-256. Neither 1024-bit RSA nor SHA-1 signatures can be used for new certificates. [NIST SP 800-131A](https://csrc.nist.gov/pubs/sp/800/131/a/r2/final) disallows generating signatures with SHA-1 or with RSA keys shorter than 2048 bits.

If you generate your own private key, the CA has no copy. If you lose the file, no one can recover it, and you will be unable to decrypt anything encrypted with the corresponding public key.

### Certificate Revocation

A certificate becomes invalid when it expires. Before then, a user can ask the CA to revoke it, for example, if the private key leaks or the information in the certificate changes.

A CA cannot take back certificates it has already issued, so it regularly publishes a certificate revocation list (CRL) that records the serial numbers of revoked certificates. When verifying a certificate, check that it is not on the list, in addition to checking its signature and validity period.

CRLs grow as more certificates are revoked, and updates lag behind revocations. The IETF therefore developed the Online Certificate Status Protocol (OCSP, RFC 6960), which allows a client to query a server for the status of a single certificate in real time. However, OCSP tells the CA which websites a user visits, and it is costly to operate. In March 2024, the CA/B Forum made OCSP optional for public TLS certificates and required CRLs. Let’s Encrypt [shut down its OCSP service](https://letsencrypt.org/2025/08/06/ocsp-service-has-reached-end-of-life) in August 2025.
