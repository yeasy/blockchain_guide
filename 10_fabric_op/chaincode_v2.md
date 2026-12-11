## 管理链上代码（Lifecycle）

从 Fabric 2.0 开始，引入了全新的链码生命周期管理机制（Chaincode Lifecycle），旨在支持更去中心化的治理模式。与 1.x 版本中“一旦实例化全网生效”的旧 LSCC 生命周期不同，新生命周期要求组织间达成共识才能启动链码。

本章将详细介绍如何使用 `peer lifecycle chaincode` 命令族来管理 Fabric 2.5 LTS 和 Fabric 3.x 网络的链码。旧的 `peer chaincode install/instantiate/upgrade/list` 仅作为历史网络和迁移背景理解，不应用于启用 `V2_0` 应用能力的通道。

## 链码生命周期概览

在 Fabric 2.5 LTS 和 Fabric 3.x 中，部署一个链码需要经历以下四个核心步骤：

1.  **打包（Package）**：生成 `.tar.gz` 链码包。包内包含源码与元数据，或外部链码服务的连接信息与元数据。
2.  **安装（Install）**: 将链码包安装到 **每个** 需要运行该链码的 Peer 节点上。
3.  **批准（Approve）**: 每个组织根据自己的意愿，为特定的链码定义（版本、背书策略等）投票（批准）。
4.  **提交（Commit）**: 当获得足够多组织（满足生命周期背书策略，默认是大多数）的批准后，链码定义被提交到通道，正式生效。

如果定义要求初始化，需要先完成初始化。之后便可调用或查询链码。

```mermaid
flowchart TD
    A["打包链码"] --> B["在需要运行链码的 Peer 上安装"]
    B --> C["运行链码的组织批准定义并关联本地包 ID"]
    E["其他组织可直接批准同一定义"] --> D["满足生命周期背书策略后，将定义提交通道"]
    C --> D
```

图 10-1：Fabric 2.x 及以后版本的链码部署流程。

## 在实验网络中部署 exp02

先完成 [容器方式启动 Fabric 网络](../09_fabric_deploy/start_docker.md)，让排序节点和 Peer 加入 `businesschannel`，并设置锚节点。以下命令仍在同一份示例仓库的 `hyperledger_fabric/v3.1.4` 目录运行。实验使用链码 `exp02`，定义版本为 `1.0`，初始序列号为 `1`。

### 1. 打包、启动服务和安装

```bash
make -j1 test_cc_install
make -j1 test_cc_queryinstalled
```

本实验将链码作为外部服务运行（Chaincode as a Service，简称 CCAAS）。打包脚本把 `exp02-ccaas:9999` 等连接信息写入链码包，构建并启动相应容器。脚本随后调用 `peer lifecycle chaincode install`，将包安装到两个组织的四个 Peer。查询安装结果时，可以在输出中看到 `exp02:` 后跟包哈希的包标识符（Package ID）。它由包内容决定，无须手动复制到环境变量。生成包、启动服务和安装包的操作可在 [示例脚本](https://github.com/yeasy/docker-compose-files/blob/e9003ad54ef000d39f9c9c0e8d154dbc0e4d5e32/hyperledger_fabric/v3.1.4/scripts/test_cc_install_host.sh) 中查看。

源码打包与外部服务打包使用同一套批准和提交机制。源码打包把代码和元数据交给 Peer 的构建器。外部服务打包只提供连接信息，服务镜像由实验脚本独立构建，Peer 通过容器网络连接服务。

### 2. 两个组织批准相同的定义

```bash
make -j1 test_cc_approveformyorg

docker exec -i fabric-cli bash -se <<'FABRIC'
cd /tmp
source scripts/func.sh
setEnvs 1 0
peer lifecycle chaincode queryapproved \
  --channelID "$APP_CHANNEL" --name "$CC_02_NAME" --sequence 1 --output json
peer lifecycle chaincode checkcommitreadiness \
  --channelID "$APP_CHANNEL" --name "$CC_02_NAME" \
  --version "$CC_INIT_VERSION" --sequence 1 --init-required \
  --signature-policy "OR ('Org1MSP.member','Org2MSP.member')" --output json
FABRIC
```

脚本分别用 Org1 和 Org2 的管理员身份运行 `peer lifecycle chaincode approveformyorg`。查询批准结果时，核对版本 `1.0` 和序列号 `1`。检查提交就绪状态时，`Org1MSP` 和 `Org2MSP` 均应显示 `true`。就绪检查应在提交前执行，参数要与已批准定义一致，其中包括初始化要求和签名策略。

各组织批准的定义参数需要一致。包标识符是组织本地选择，批准定义但不运行链码的组织可以不绑定本地包标识符。

### 3. 提交定义并查看结果

```bash
make -j1 test_cc_commit

docker exec fabric-cli bash -lc \
  'cd /tmp && source scripts/func.sh && setEnvs 1 0 &&
   peer lifecycle chaincode querycommitted --channelID "$APP_CHANNEL" --name "$CC_02_NAME"'
```

脚本调用 `peer lifecycle chaincode commit`，收集满足生命周期背书策略的组织签名，并将定义提交通道。查询结果应包含 `exp02`、版本 `1.0` 和序列号 `1`。安装只改变目标 Peer，提交才让定义在通道上生效。

### 4. 初始化、转账和查询

```bash
make -j1 test_cc_invoke_query
```

本例的链码定义要求初始化，脚本首次调用时会使用 `--isInit`，为账户 `a`、`b` 分别设置余额 100 和 200。之后脚本用 `peer chaincode invoke` 执行两笔转账，每笔从 `a` 转 10 到 `b`，并用 `peer chaincode query` 在不同组织的 Peer 上读取 `a`。新账本上的三个查询结果应依次是 **100、90、80**。 两个组织在交易提交后查询同一账本，都能读到 `a` 为 80、`b` 为 220。

如果只想快速完成以上四步，可在创建通道并设置锚节点后运行 `make -j1 cc_test`，无需再执行分步命令。生命周期练习使用未初始化的实验账本。在同一账本上重跑转账测试会遇到余额断言失败。确需重做时，请先按 [实验清理说明](../09_fabric_deploy/start_docker.md) 停止并清理本次实验，再重新启动和加入通道。

## 升级链码

在 Fabric 2.x 和 3.x 中，升级链码需要更新链码定义。下面是通用流程，本实验并未执行升级：

1.  **Package & Install**: 打包并安装新版本的代码（如 v1.1）。这会生成一个新的 Package ID。
2.  **Approve**: 组织批准新的定义。注意：**增加序列号**（如 `--sequence 2`），更新版本号，并指向新的 `package-id`。
3.  **Commit**: 提交新的定义。

新定义提交生效后，各 Peer 按本组织批准时关联的包运行链码。若新定义仍要求初始化，需按新序列号的要求完成初始化。

## 总结

新的生命周期管理（Lifecycle）虽然步骤看起来繁琐（Install -> Approve -> Commit），但它带来了真正的**去中心化治理**能力。组织之间可以协商链码的升级策略，而不再是被动接受某个管理员的单方面操作。这对于企业级联盟链来说至关重要。
