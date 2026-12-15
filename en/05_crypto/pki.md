## Public Key Infrastructure

The X.509 specification provides a certificate mechanism for protecting public keys but does not cover procedures such as certificate generation, distribution, and revocation.

Secure certificate management and distribution require a public key infrastructure (PKI). A PKI handles authentication and management throughout the certificate lifecycle.

PKI is a general framework that uses public and private keys to transmit messages securely and reliably and to verify identities. It does not prescribe a particular cryptographic technique or procedure. Platforms that implement PKI specifications can securely and reliably manage users' keys and certificates across a network. Several specifications and implementations exist, including RSA's Public Key Cryptography Standards (PKCS) and open source tools such as OpenSSL.

### Basic PKI Components

A PKI typically includes at least the following core components:

* Certification authority (CA): The central component of a PKI. It receives requests from the RA and issues and revokes certificates.
* Registration authority (RA): Verifies users' identities, validates their data, handles registration, and forwards approved requests to the CA.
* Certificate database: Stores certificates, typically in formats defined by the X.500 family of standards. It can work with an LDAP directory service to manage user information.

The CA is the central component. Its primary responsibility is to maintain certificate information.

In a typical workflow, a user registers with the RA to apply for a certificate and provides identity and authentication information. After reviewing the request, the CA creates the certificate and issues it to the user. To revoke the certificate, the user must submit another request to the CA.

### Certificate Issuance

When a CA issues a certificate to a user, it signs the user's public key information with its own private key. Anyone can then use the CA's public key to verify the certificate. Successful verification establishes trust in the user's public key as recorded in the certificate, allowing secure distribution of that key.

Users should generally generate their own public and private keys. The CA then signs the public key information, and only the user holds the private key. For publicly trusted TLS server certificates, the CA/B Forum Baseline Requirements explicitly prohibit a CA from generating a key pair on a subscriber's behalf for a certificate containing `serverAuth` or `anyExtendedKeyUsage`. They also prohibit the CA from accepting a key pair it previously generated. If a private PKI genuinely requires key escrow or key generation on a user's behalf, it must have explicit authorization, a clearly defined scope of use, and safeguards. Neither practice is appropriate for private signing keys that require nonrepudiation.

When users generate their own keys, they typically start by creating a private key and a certificate signing request (CSR) file. The file contains the corresponding public key and basic information such as the common name (cn), organization, and geographic location. The CA need only sign the certificate request to generate a certificate file and issue it to the user. Throughout the process, the user can keep the private key confidential from all other parties, including the CA.

Creating a certificate signing request is straightforward. The open source openssl tool can generate both the CSR file and the corresponding private key file.

For example, after installing openssl, you can run the following command to generate a private key and the corresponding certificate request file:

```bash
$ openssl req -new -newkey rsa:2048 -sha256 -keyout private.key -out for_request.csr
Generating a 2048 bit RSA private key
................................................+++++
................................................+++++
writing new private key to 'private.key'
Enter PEM pass phrase:
Verifying - Enter PEM pass phrase:
-----
You are about to be asked to enter information that will be incorporated
into your certificate request.
What you are about to enter is what is called a Distinguished Name or a DN.
There are quite a few fields but you can leave some blank
For some fields there will be a default value,
If you enter '.', the field will be left blank.
-----
Country Name (2 letter code) [AU]:CN
State or Province Name (full name) [Some-State]:Beijing
Locality Name (eg, city) []:Beijing
Organization Name (eg, company) [Internet Widgets Pty Ltd]:Blockchain
Organizational Unit Name (eg, section) []:Dev
Common Name (e.g. server FQDN or YOUR name) []:example.com
Email Address []:

Please enter the following 'extra' attributes
to be sent with your certificate request
A challenge password []:
An optional company name []:
```

During generation, openssl prompts you for information such as your geographic location, organization, and common name. By default, it stores the private key and CSR files in PEM format with Base64-encoded contents.

The resulting CSR file might look like this:

```bash
$ cat for_request.csr
-----BEGIN CERTIFICATE REQUEST-----
...base64-encoded CSR...
-----END CERTIFICATE REQUEST-----
```

The openssl tool can display PEM files in human-readable form. For example, the following command displays the decoded contents of the CSR file you just generated:

```bash
$ openssl req -in for_request.csr -noout -text
Certificate Request:
    Data:
        Version: 0 (0x0)
        Subject: C=CN, ST=Beijing, L=Beijing, O=Blockchain, OU=Dev, CN=example.com
        Subject Public Key Info:
            Public Key Algorithm: rsaEncryption
            Public-Key: (2048 bit)
                Modulus:
                    ...2048-bit modulus omitted...
                Exponent: 65537 (0x10001)
        Attributes:
            a0:00
    Signature Algorithm: sha256WithRSAEncryption
        ...signature omitted...
```

This example uses 2048-bit RSA and SHA-256. Neither 1024-bit RSA nor SHA-1 signatures are suitable for new certificate requests or issuance. NIST SP 800-131A disallows generating RSA signatures with keys shorter than 2048 bits. SHA-1 should no longer be used to generate digital signatures either.

If you generate your own private key and lose the file, the CA cannot recover it because it has no copy. You will then be unable to decrypt anything encrypted with the public key in that certificate.

### Certificate Revocation

A certificate becomes invalid when it expires. A user can also ask the CA to revoke a certificate.

A CA cannot forcibly retrieve digital certificates it has already issued. To invalidate them, it typically maintains a certificate revocation list (CRL) that records the serial numbers of revoked certificates.

Certificate verification therefore usually begins by checking whether the certificate appears on the list. If it does, verification fails. Otherwise, verification proceeds to the remaining checks.

To make it easier to keep revocation information in sync, the IETF introduced the Online Certificate Status Protocol (OCSP). Services that support OCSP allow real-time online queries of certificate revocation status.
