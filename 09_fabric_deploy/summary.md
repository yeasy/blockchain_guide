## 本章小结

**部署 Fabric 时，先选定版本线，再准备身份材料和应用通道的初始区块，然后让排序节点和 Peer 分别加入通道。**

* 版本选择：新的生产部署优先采用 2.5.x 的最新补丁；需要 BFT 排序等功能时评估 3.x；Chaguar（原 Fabric-X）是独立项目，不能由经典 Fabric 原地升级而来；
* 安装：官方脚本可以按指定版本下载二进制文件、镜像和示例，生产环境应固定补丁版本；
* 容器部署：[容器实验](start_docker.md)启动 3 个 Raft 排序节点和 4 个 Peer，并将它们加入同一个应用通道；
* 手动部署：[本地启动](start_local.md)说明如何生成身份材料和初始区块，用 `osnadmin` 将排序节点加入通道，再让 Peer 加入。

后续章节在此基础上介绍链码部署和网络管理。

---
> 📝 **发现错误或有改进建议？** 欢迎提交 [Issue](https://github.com/yeasy/blockchain_guide/issues) 或 [PR](https://github.com/yeasy/blockchain_guide/pulls)。
