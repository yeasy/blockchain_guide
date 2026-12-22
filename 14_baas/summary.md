## 本章小结

BaaS 平台把云资源管理与区块链网络的创建、运维和监控结合起来，设计时应考虑性能、可扩展性、资源调度、安全性、可观测性和兼容性。

**托管服务可能早于业务系统终止。** Azure Blockchain Service 已停用，IBM Blockchain Platform 已结束支持，Amazon Managed Blockchain 也已公布终止日期。选用托管服务时，应同时准备好迁移方案。

**在 Kubernetes 或虚拟机上自建 Fabric 网络**可以自行控制网络策略和节点，但也要自行承担监控、升级和安全更新等运维工作。

**Cello 可用于在自有基础设施上搭建区块链服务平台。** v1.2.0 由服务端和 Agent 组成，可以通过界面创建 Fabric 网络和部署链码；其默认配置只适合隔离环境中的测试。

---
> 📝 **发现错误或有改进建议？** 欢迎提交 [Issue](https://github.com/yeasy/blockchain_guide/issues) 或 [PR](https://github.com/yeasy/blockchain_guide/pulls)。
