# 智能合约开发

**代码即律法（Code is law）。**

智能合约让分布式账本能够承载各种商业应用。开发区块链应用时，需要把业务规则写成智能合约，再编写调用合约的客户端程序。超级账本 Fabric 为 Go、Java 和 Node.js 提供了链码开发框架。

本章介绍 Fabric 链码的概念和结构，以及推荐使用的 Contract API 和底层的 shim API，并通过六个可独立运行的案例演示典型应用的实现方法。

六个链码示例分别位于 `examples/example01` 至 `examples/example06`，每个目录都是可独立编译和测试的 `main` 包。在本目录使用 `go.mod` 要求的 Go 版本运行 `go test ./examples/... -count=1`，即可验证全部示例，无须启动 Fabric 网络。在多个 Peer 上的部署方法见[上一章的生命周期练习](../10_fabric_op/chaincode_v2.md)。
