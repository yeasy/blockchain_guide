## Chaincode Structure

Fabric chaincode handles transaction requests from applications. It executes contract logic and accesses ledger state.

Chaincode reads and proposes changes to state in its own namespace. Valid transactions update that state at commit time. Chaincode can also call other chaincode when permissions and business rules allow. Fabric 2.x supports both built-in chaincode runtimes and external chaincode services.

Fabric supports several chaincode development languages, including Go, JavaScript/TypeScript, and Java. Use the Contract API by default for new Go projects.

### The Contract API (Recommended)

The Contract API exposes ordinary Go methods as transaction functions. The framework maps arguments, serializes return values, handles errors, and supplies the transaction context. This example shows a v2 module declaration. For the exact dependency version used by the runnable examples, see `11_app_dev/go.mod` in the repository.

```go
require github.com/hyperledger/fabric-contract-api-go/v2 v2.2.2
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

Use the shim API when you need direct control over Fabric response objects. The current Go v2 package paths are:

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

The current shim interface routes both reads and writes through `Invoke`. The function name selects the operation. Early examples with a separate `Query` callback use an obsolete interface. For read-only queries, applications typically evaluate a transaction through Gateway.
