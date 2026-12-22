## SDK Support

Besides the command-line clients, applications can interact with a Fabric network through an SDK. Since Fabric 2.4, the recommended choice is the Fabric Gateway client API. The earlier language SDKs are relevant only when maintaining older applications.

### Fabric Gateway (Recommended)

Gateway is a service built into the peer. It collects endorsements, submits transactions to the ordering service, and reports commit status, all of which client SDKs previously had to do. The application connects to one trusted Gateway peer and signs proposals and transactions with its own private key.

The Gateway client API supports Go, Node.js, and Java. The source repository is [hyperledger/fabric-gateway](https://github.com/hyperledger/fabric-gateway).

The Go example calls `CreateAsset` and `ReadAsset` on an asset contract. It requires a deployed contract that implements these functions, along with a client certificate and private key. The `exp02` exercise uses different functions.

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

	// 2. Create the client identity and signing function from the MSP certificate and private key
	clientCertPEM, _ := os.ReadFile("path/to/client-cert.pem")
	clientCert, _ := identity.CertificateFromPEM(clientCertPEM)
	clientID, _ := identity.NewX509Identity("Org1MSP", clientCert)
	keyPEM, _ := os.ReadFile("path/to/client-key.pem")
	privateKey, _ := identity.PrivateKeyFromPEM(keyPEM)
	sign, _ := identity.NewPrivateKeySign(privateKey)

	// 3. Create a Gateway connection
	gw, _ := client.Connect(clientID, client.WithSign(sign),
		client.WithClientConnection(clientConnection))
	defer gw.Close()

	// 4. Get references to the network and contract
	network := gw.GetNetwork("mychannel")
	contract := network.GetContract("mychaincode")

	// 5. Submit a transaction (endorse, order, and wait for the commit)
	result, _ := contract.SubmitTransaction("CreateAsset", "asset1", "blue", "10", "Alice", "500")
	fmt.Printf("Transaction result: %s\n", string(result))

	// 6. Query the ledger (simulated on a peer, not submitted)
	result, _ = contract.EvaluateTransaction("ReadAsset", "asset1")
	fmt.Printf("Query result: %s\n", string(result))
}
```

*Note: This example omits error handling to keep the structure clear. For a complete, runnable example, see [fabric-samples/asset-transfer-basic](https://github.com/hyperledger/fabric-samples/tree/main/asset-transfer-basic/application-gateway-go).*

Gateway uses service discovery to find a set of peers that satisfies the endorsement policy, so the application does not need to know the network topology. If a peer or orderer is unavailable, Gateway [retries with another eligible node](https://hyperledger-fabric.readthedocs.io/en/latest/gateway.html). If the request still fails, it returns the failing endpoint and organization to the client.

### Legacy SDKs

The following SDKs predate Gateway. Do not choose them for new projects.

SDK | Source repository | Status
--- | --- | ---
Node.js | [fabric-sdk-node](https://github.com/hyperledger/fabric-sdk-node) | Archived. The last release is 2.2.20
Java | [fabric-sdk-java](https://github.com/hyperledger/fabric-sdk-java) | Archived. The last release is 2.2.26
Go | [fabric-sdk-go](https://github.com/hyperledger/fabric-sdk-go) | Archived. The last release is 1.0.0
Python | [fabric-sdk-py](https://github.com/hyperledger/fabric-sdk-py) | Not archived. Mainly supports Fabric 1.4.x

The Node.js and Java SDKs also support Fabric CA services, which the Gateway client API does not cover. The Python SDK’s example code is in the `test/integration` directory.
