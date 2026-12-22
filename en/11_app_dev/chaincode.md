## Chaincode Structure

Fabric chaincode handles transaction requests from applications. It executes contract logic and accesses ledger state.

Chaincode reads state in its own namespace and proposes changes to it. The changes reach the ledger only after the transaction has been endorsed, ordered, and validated. Chaincode can also call other chaincode when permissions allow. Since Fabric 2.0, chaincode can be built and launched by a peer or run independently as an external service.

### The Contract API (Recommended)

The Contract API exposes ordinary Go methods as transaction functions. The framework maps arguments, serializes return values, handles errors, and supplies the transaction context. The examples in this chapter use the v2 module:

```go
require github.com/hyperledger/fabric-contract-api-go/v2 v2.2.4
```

The following contract initializes, reads, and writes a key-value pair.

```go
package main

import (
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

type SmartContract struct {
	contractapi.Contract
}

func (s *SmartContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
	return ctx.GetStub().PutState("hello", []byte("world"))
}

func (s *SmartContract) Read(ctx contractapi.TransactionContextInterface, key string) (string, error) {
	value, err := ctx.GetStub().GetState(key)
	if err != nil {
		return "", fmt.Errorf("failed to read %s: %w", key, err)
	}
	if value == nil {
		return "", fmt.Errorf("state %s does not exist", key)
	}
	return string(value), nil
}

func (s *SmartContract) Write(ctx contractapi.TransactionContextInterface, key string, value string) error {
	return ctx.GetStub().PutState(key, []byte(value))
}

func main() {
	chaincode, err := contractapi.NewChaincode(&SmartContract{})
	if err != nil {
		fmt.Printf("Error creating chaincode: %s", err)
		return
	}
	if err := chaincode.Start(); err != nil {
		fmt.Printf("Error starting chaincode: %s", err)
	}
}
```

### Optional: Low-Level shim API

Use the shim API when you need direct control over Fabric response objects. The Go v2 package paths are:

```go
import (
	"github.com/hyperledger/fabric-chaincode-go/v2/shim"
	pb "github.com/hyperledger/fabric-protos-go-apiv2/peer"
)
```

The low-level interface contains only `Init` and `Invoke`:

```go
type Chaincode interface {
	Init(stub shim.ChaincodeStubInterface) *pb.Response
	Invoke(stub shim.ChaincodeStubInterface) *pb.Response
}
```

Both reads and writes enter the chaincode through `Invoke`, and the function name selects the operation. The Fabric v0.6 interface also had a separate `Query` method, which was removed in v1.0. For read-only queries, applications typically evaluate a transaction through Gateway.
