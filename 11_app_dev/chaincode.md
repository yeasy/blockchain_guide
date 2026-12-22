## 链码概念与结构

超级账本 Fabric 中的链码（Chaincode）响应应用程序的交易请求，执行合约逻辑并访问账本状态。

链码读取自身命名空间中的状态，并提出修改；交易经过背书、排序和验证后，修改才会写入账本。在权限允许时，链码也可以调用其他链码。从 Fabric 2.0 起，链码既可以由 Peer 构建和启动，也可以作为外部服务独立运行。

### 推荐：Contract API

Contract API 用普通 Go 方法描述交易函数，框架负责参数映射、返回值序列化、错误处理和交易上下文注入。本章示例使用 v2 模块：

```go
require github.com/hyperledger/fabric-contract-api-go/v2 v2.2.4
```

下面的合约可以初始化、读取和写入键值对。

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

### 可选：底层 shim API

需要直接控制 Fabric 响应对象时，可以使用 shim API。Go v2 包路径如下：

```go
import (
	"github.com/hyperledger/fabric-chaincode-go/v2/shim"
	pb "github.com/hyperledger/fabric-protos-go-apiv2/peer"
)
```

底层接口只包含 `Init` 和 `Invoke`：

```go
type Chaincode interface {
	Init(stub shim.ChaincodeStubInterface) *pb.Response
	Invoke(stub shim.ChaincodeStubInterface) *pb.Response
}
```

读取和写入都经由 `Invoke` 进入链码，再根据函数名分派。Fabric v0.6 的接口中还有独立的 `Query` 方法，从 v1.0 起已移除。只读查询通常由客户端通过 Gateway 的 evaluate 类调用发起。
