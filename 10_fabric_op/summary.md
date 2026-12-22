## 本章小结

**通道配置和链码定义由多个组织共同管理，修改须满足相应的策略；节点、证书和备份则由各组织自行运维。**

* 使用多通道：排序节点通过通道参与 API 加入通道，Peer 用 `peer channel join` 加入；修改配置要先计算差异，再按 `mod_policy` 收集签名；
* 管理节点：Peer 负责背书和提交，Orderer 负责排序，CA 负责身份；增减排序节点还须更新通道配置；
* 管理链上代码：旧生命周期由一方执行实例化，已在 Fabric 3.0 中移除；新生命周期依次打包、安装、批准和提交，默认须多数组织批准；
* 监听网络事件：应用通过 Gateway API 获取提交状态、链码事件和区块事件；
* 自动探测网络信息：discover 工具向 Peer 查询节点、通道配置和满足背书策略的节点组合；
* 使用运维服务：Peer 和 Orderer 通过独立的 HTTP 接口提供日志级别、健康检查和指标，应限制访问范围；
* 如何升级版本：先升级全部节点，再提升通道的能力版本；Chaguar（原 Fabric-X）不能由经典 Fabric 原地升级而来；
* SDK 支持：新应用使用 Fabric Gateway，Node.js、Java 和 Go 的旧 SDK 已归档；
* 最佳实践：按角色规划资源，提前轮换证书，定期做完整备份，账本快照不能替代备份。

如果要继续学习编写链码，可以在本机独立运行 [下一章的 Go 示例](../11_app_dev/README.md)。

---
> 📝 **发现错误或有改进建议？** 欢迎提交 [Issue](https://github.com/yeasy/blockchain_guide/issues) 或 [PR](https://github.com/yeasy/blockchain_guide/pulls)。
