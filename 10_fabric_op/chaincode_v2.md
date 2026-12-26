## 管理链上代码（Lifecycle）

Fabric 2.0 引入了新的链码生命周期（Chaincode Lifecycle）。在 1.x 的旧生命周期中，满足实例化策略的一方执行实例化后，链码即在整个通道生效；新生命周期则要求足够多的组织批准同一份链码定义后，才能启用链码。

本节介绍如何使用 `peer lifecycle chaincode` 命令族管理 Fabric 2.5 LTS 和 Fabric 3.x 网络的链码。旧命令的用途和限制见 [管理链上代码（旧生命周期）](chaincode.md)。

### 链码生命周期概览

在 Fabric 2.5 LTS 和 Fabric 3.x 中，部署一个链码需要经历以下四个步骤，流程如图 10-1 所示。

1.  **打包（Package）**：生成 `.tar.gz` 链码包。包内包含源码与元数据，或外部链码服务的连接信息与元数据。
2.  **安装（Install）**：将链码包安装到每个需要运行该链码的 Peer 节点上。
3.  **批准（Approve）**：各组织的管理员分别批准链码定义，包括名称、版本、序列号和背书策略等。
4.  **提交（Commit）**：批准的组织满足生命周期背书策略（默认为多数组织）后，将链码定义提交到通道，正式生效。

若定义要求初始化，且当前版本尚未初始化，先完成初始化，再调用或查询链码。

![现行链码生命周期：各组织分别安装和批准，由一个组织提交，Peer 验证区块时检查是否达到多数批准](_images/chaincode_lifecycle_v2.svg)

图 10-1：Fabric 2.x 及以后版本的链码部署流程。

提交时有两道检查：Peer 先核对本组织是否已批准同一份定义，批准过才背书；各 Peer 验证区块时，再检查这些背书是否满足生命周期背书策略。提交前可用 `peer lifecycle chaincode checkcommitreadiness` 查看哪些组织已经批准。

### 在实验网络中部署 exp02

先完成 [容器方式启动 Fabric 网络](../09_fabric_deploy/start_docker.md)，让排序节点和 Peer 加入 `businesschannel`，并设置锚节点。以下命令仍在同一份示例仓库的 `hyperledger_fabric/v3.1.4` 目录运行。实验使用链码 `exp02`，定义版本为 `1.0`，初始序列号为 `1`。

#### 1. 打包、启动服务和安装

```bash
make -j1 test_cc_install
make -j1 test_cc_queryinstalled
```

本实验将链码作为外部服务运行（Chaincode as a Service，简称 CCAAS）。打包脚本把 `exp02-ccaas:9999` 等连接信息写入链码包，构建并启动相应容器。脚本随后调用 `peer lifecycle chaincode install`，将包安装到两个组织的四个 Peer。查询安装结果时，可以在输出中看到 `exp02:` 后跟包哈希的包标识符（Package ID）。它由包内容决定，无须手动复制到环境变量。生成包、启动服务和安装包的操作可在 [示例脚本](https://github.com/yeasy/docker-compose-files/blob/e9003ad54ef000d39f9c9c0e8d154dbc0e4d5e32/hyperledger_fabric/v3.1.4/scripts/test_cc_install_host.sh) 中查看。

源码打包与外部服务打包使用同一套批准和提交机制。源码打包把代码和元数据交给 Peer 的构建器。外部服务打包只提供连接信息，服务镜像由实验脚本独立构建，Peer 通过容器网络连接服务。

#### 2. 两个组织批准相同的定义

```bash
(
  set -e
  make -j1 test_cc_approveformyorg

  ready=$(docker exec -i fabric-cli bash -se <<'FABRIC'
cd /tmp
source scripts/func.sh >&2
setEnvs 1 0 >&2
peer lifecycle chaincode queryapproved \
  --channelID "$APP_CHANNEL" --name "$CC_02_NAME" --sequence 1 --output json >&2
peer lifecycle chaincode checkcommitreadiness \
  --channelID "$APP_CHANNEL" --name "$CC_02_NAME" \
  --version "$CC_INIT_VERSION" --sequence 1 --init-required \
  --signature-policy "OR ('Org1MSP.member','Org2MSP.member')" --output json
FABRIC
  )
  printf '%s\n' "$ready"
  printf '%s\n' "$ready" | python3 -c '
import json, sys
approvals = json.load(sys.stdin)["approvals"]
for org in ("Org1MSP", "Org2MSP"):
    if approvals.get(org) is not True:
        sys.exit(f"{org} has not approved this definition")
'
)
```

脚本分别以两个组织的管理员身份运行 `peer lifecycle chaincode approveformyorg`。先核对 Org1 批准的版本 `1.0` 和序列号 `1`。就绪检查使用与批准时相同的初始化要求和背书策略。查询成功也可能返回 `false`。只有检查通过，且 `Org1MSP` 和 `Org2MSP` 都为 `true`，才执行第 3 步。

各组织批准的定义参数需要一致。包标识符是组织本地选择，批准定义但不运行链码的组织可以不绑定本地包标识符。

#### 3. 提交定义并查看结果

```bash
make -j1 test_cc_commit

docker exec fabric-cli bash -lc \
  'cd /tmp && source scripts/func.sh && setEnvs 1 0 &&
   peer lifecycle chaincode querycommitted --channelID "$APP_CHANNEL" --name "$CC_02_NAME"'
```

脚本调用 `peer lifecycle chaincode commit`，收集满足生命周期背书策略的组织签名，并将定义提交通道。查询结果应包含 `exp02`、版本 `1.0` 和序列号 `1`。安装只改变目标 Peer，提交才让定义在通道上生效。

#### 4. 初始化、转账和查询

```bash
make -j1 test_cc_invoke_query
```

本例的链码定义要求初始化，脚本首次调用时会使用 `--isInit`，为账户 `a`、`b` 分别设置余额 100 和 200。之后脚本用 `peer chaincode invoke` 执行两笔转账，每笔从 `a` 转 10 到 `b`，并用 `peer chaincode query` 在不同组织的 Peer 上读取 `a`。新账本上的三个查询结果应依次是 **100、90、80**。两个组织在交易提交后查询同一账本，都能读到 `a` 为 80、`b` 为 220。

本实验使用尚未初始化的账本。在同一账本上重复初始化版本 `1.0` 会失败，重复转账也会改变预期余额。确需重做时，先按[实验清理说明](../09_fabric_deploy/start_docker.md)清理本次实验，再启动网络并加入通道。

### 升级链码

在 Fabric 2.x 和 3.x 中，升级链码需要更新链码定义。下面是通用流程，本实验并未执行升级：

1.  **打包和安装**：打包并安装新版本的代码（如 1.1），得到新的包标识符。
2.  **批准**：各组织批准新的定义，其中序列号加 1（如 `--sequence 2`），更新版本号，并指向新的包标识符。
3.  **提交**：提交新的定义。

如果只改背书策略，递增序列号，重新批准和提交定义即可。各 Peer 继续运行本组织指定的链码包，版本不变，无须重新打包和安装。

启用 `--init-required` 后，Fabric 会比较当前版本和初始化时记录的版本。假设序列号为 `1` 时已初始化版本 `1.0`。只改策略，把序列号增至 `2`，版本仍为 `1.0`，就不要再带 `--isInit` 调用，否则 Fabric 会拒绝重复初始化。若升级到 `1.1` 且仍要求初始化，则先带 `--isInit` 调用初始化函数。

### 总结

新生命周期把部署链码的决定权分给通道内的各个组织：安装只影响本组织的 Peer，批准由各组织独立完成，提交须满足生命周期背书策略。升级和修改背书策略也遵循同样的流程。
