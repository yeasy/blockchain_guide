## SDK Support

Hyperledger Fabric clients include command-line tools and libraries for Node.js, Python, Java, and Go. For applications targeting Fabric 2.4 or later, use **Fabric Gateway**.

The legacy SDKs below are relevant when maintaining older applications or assessing compatibility.

### Fabric Gateway (Recommended)

An application connects to a trusted peer running the Gateway service. The client signs proposals and transactions. Gateway coordinates proposal evaluation, collects the required endorsements, submits transactions, and reports commit status.

The Gateway API supports Go, Node.js, and Java. The source repository is at github.com/hyperledger/fabric-gateway.

The Go example calls `CreateAsset` and `ReadAsset` on an asset contract. It requires a client identity and access to a deployed contract that implements these functions. The `exp02` exercise uses different functions.

```go
package main

import (
	"crypto/x509"
	"fmt"
	"os"

	"github.com/hyperledger/fabric-gateway/pkg/client"
	"github.com/hyperledger/fabric-gateway/pkg/identity"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func main() {
	// 1. Load the TLS certificate and establish a gRPC connection to the Gateway peer
	certPEM, _ := os.ReadFile("path/to/tls-ca-cert.pem")
	certPool := x509.NewCertPool()
	certPool.AppendCertsFromPEM(certPEM)
	tlsCreds := credentials.NewClientTLSFromCert(certPool, "peer0.org1.example.com")

	clientConnection, _ := grpc.NewClient("peer0.org1.example.com:7051",
		grpc.WithTransportCredentials(tlsCreds))
	defer clientConnection.Close()

	// 2. Create the client identity from the MSP certificate and private key
	clientCertPEM, _ := os.ReadFile("path/to/client-cert.pem")
	clientCert, _ := identity.CertificateFromPEM(clientCertPEM)
	clientID, _ := identity.NewX509Identity("Org1MSP", clientCert)
	// ... Loading the private key and creating the Sign function are omitted here

	// 3. Create a Gateway connection
	gw, _ := client.Connect(clientID, client.WithSign(sign),
		client.WithClientConnection(clientConnection))
	defer gw.Close()

	// 4. Get references to the network and contract
	network := gw.GetNetwork("mychannel")
	contract := network.GetContract("mychaincode")

	// 5. Submit a transaction (endorsement, ordering, and commit are automatic)
	result, _ := contract.SubmitTransaction("CreateAsset", "asset1", "blue", "10", "Alice", "500")
	fmt.Printf("Transaction result: %s\n", string(result))

	// 6. Query the ledger (endorsement only, no submission)
	result, _ = contract.EvaluateTransaction("ReadAsset", "asset1")
	fmt.Printf("Query result: %s\n", string(result))
}
```

*Note: This simplified example omits error handling and private key loading. For a complete, runnable example, see [fabric-samples/asset-transfer-basic](https://github.com/hyperledger/fabric-samples/tree/main/asset-transfer-basic/application-gateway-go).*

Gateway uses service discovery to select endorsers, reducing the number of requests the application must coordinate. It can retry failed requests on other eligible peers and return the relevant errors to the client.

### Legacy Node.js SDK (Compatibility Reference)

The Node.js SDK was one of the earliest SDK projects. It supported the main Fabric chaincode operations and access to Fabric CA services. For current Fabric releases, it serves primarily as a historical reference. Use Fabric Gateway for new development.

The source repository is at github.com/hyperledger/fabric-sdk-node.

The `test/integration/e2e` directory contains end-to-end application examples.

### Legacy Python SDK (Historical Project)

The Python SDK is a legacy project. New production applications should use one of the supported Gateway client APIs.

The source repository is at github.com/hyperledger/fabric-sdk-py.

The `test/integration` directory contains application examples.

### Legacy Java SDK (Compatibility Reference)

The Java SDK supported the main Fabric chaincode operations and access to Fabric CA services. Fabric Gateway is also the preferred approach for modern Java application development.

The source repository is at github.com/hyperledger/fabric-sdk-java.

### Legacy Go SDK (Superseded by Gateway)

The original Go SDK predates the Fabric Gateway client. Use the Gateway API for new Go applications.

The source repository is at github.com/hyperledger/fabric-sdk-go.
