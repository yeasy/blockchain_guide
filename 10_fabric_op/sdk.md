## SDK 支持

除命令行客户端外，应用还可以通过 SDK 与 Fabric 网络交互。自 Fabric 2.4 起，官方推荐使用 Fabric Gateway 客户端 API 开发应用；此前各语言的 SDK 只用于维护旧系统。

### Fabric Gateway（推荐）

Gateway 是 Peer 内置的服务，负责收集背书、向排序服务提交交易和查询提交状态，原先这些工作都由客户端 SDK 完成。应用只需连接一个可信的 Gateway Peer，并用自己的私钥对提案和交易签名。

Gateway 客户端 API 支持 Go、Node.js 和 Java 三种语言，源码仓库为 [hyperledger/fabric-gateway](https://github.com/hyperledger/fabric-gateway)。

下面以资产合约说明 Go API 的调用结构。该示例需要预先部署资产合约，并准备客户端证书和私钥，不沿用前文 `exp02` 的函数名。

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
	// 1. 加载 TLS 证书，建立 gRPC 连接到 Gateway Peer
	certPEM, _ := os.ReadFile("path/to/tls-ca-cert.pem")
	certPool := x509.NewCertPool()
	certPool.AppendCertsFromPEM(certPEM)
	tlsCreds := credentials.NewClientTLSFromCert(certPool, "peer0.org1.example.com")

	clientConnection, _ := grpc.NewClient("peer0.org1.example.com:7051",
		grpc.WithTransportCredentials(tlsCreds))
	defer clientConnection.Close()

	// 2. 用 MSP 证书和私钥创建客户端身份和签名函数
	clientCertPEM, _ := os.ReadFile("path/to/client-cert.pem")
	clientCert, _ := identity.CertificateFromPEM(clientCertPEM)
	clientID, _ := identity.NewX509Identity("Org1MSP", clientCert)
	keyPEM, _ := os.ReadFile("path/to/client-key.pem")
	privateKey, _ := identity.PrivateKeyFromPEM(keyPEM)
	sign, _ := identity.NewPrivateKeySign(privateKey)

	// 3. 创建 Gateway 连接
	gw, _ := client.Connect(clientID, client.WithSign(sign),
		client.WithClientConnection(clientConnection))
	defer gw.Close()

	// 4. 获取网络和合约引用
	network := gw.GetNetwork("mychannel")
	contract := network.GetContract("mychaincode")

	// 5. 提交交易（完成背书、排序，并等待提交到账本）
	result, _ := contract.SubmitTransaction("CreateAsset", "asset1", "blue", "10", "Alice", "500")
	fmt.Printf("Transaction result: %s\n", string(result))

	// 6. 查询账本（只在 Peer 上模拟执行，不提交）
	result, _ = contract.EvaluateTransaction("ReadAsset", "asset1")
	fmt.Printf("Query result: %s\n", string(result))
}
```

*注：为突出调用结构，示例省略了错误处理。完整可运行的样例参见 [fabric-samples/asset-transfer-basic](https://github.com/hyperledger/fabric-samples/tree/main/asset-transfer-basic/application-gateway-go)。*

Gateway 借助发现服务确定满足背书策略的 Peer 组合，应用无需了解网络拓扑。某个 Peer 或排序节点不可用时，Gateway 会[改用其他符合条件的节点重试](https://hyperledger-fabric.readthedocs.io/en/latest/gateway.html)；仍然失败时，把出错节点和所属组织的信息返回给客户端。

### 历史 SDK

下列 SDK 早于 Gateway，新项目不应再选用。

SDK | 源码仓库 | 状态
--- | --- | ---
Node.js | [fabric-sdk-node](https://github.com/hyperledger/fabric-sdk-node) | 已归档，末版为 2.2.20
Java | [fabric-sdk-java](https://github.com/hyperledger/fabric-sdk-java) | 已归档，末版为 2.2.26
Go | [fabric-sdk-go](https://github.com/hyperledger/fabric-sdk-go) | 已归档，末版为 1.0.0
Python | [fabric-sdk-py](https://github.com/hyperledger/fabric-sdk-py) | 未归档，主要支持 Fabric 1.4.x

其中，Node.js 和 Java SDK 还支持访问 Fabric CA 服务，Gateway 客户端 API 不包含这部分功能。Python SDK 的示例代码位于源码的 `test/integration` 目录。
