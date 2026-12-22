## 安装客户端

本节介绍如何安装 Geth（Go 语言实现的以太坊客户端）。Geth 是使用最广泛的执行层客户端。

*注：2022 年“合并”（The Merge）之后，运行完整的以太坊节点需要同时安装执行层客户端（如 Geth）和共识层客户端（如 Prysm、Lighthouse），只安装 Geth 无法同步网络。*

### 快速安装（推荐）

#### macOS

使用 Homebrew 安装：

```bash
brew tap ethereum/ethereum
brew install ethereum
```

#### Ubuntu

添加 PPA 源并安装（Debian 用户可从源码编译）：

```bash
sudo add-apt-repository -y ppa:ethereum/ethereum
sudo apt-get update
sudo apt-get install ethereum
```

#### Windows

从 [Geth 官方下载页面](https://geth.ethereum.org/downloads/) 下载 Windows 版本安装包。

#### 验证安装

```bash
geth version

# 输出示例：
# Geth
# Version: 1.17.x-stable
# ...
```

### 从源码编译

如需使用最新开发版本或修改代码，可从源码编译。

#### 1. 安装 Go 语言环境

从 [Go 官方下载页](https://go.dev/dl/)获取并安装 Go 1.25 或更高版本。具体要求以所编译源码的 `go.mod` 为准。

```bash
# 验证安装
go version
```

*注：Go 使用 Go Modules 管理依赖，无需配置 GOPATH。*

#### 2. 克隆并编译

```bash
git clone https://github.com/ethereum/go-ethereum.git
cd go-ethereum
make geth
```

编译完成后，可执行文件位于 `build/bin/geth`。

```bash
./build/bin/geth version
```

### 运行节点

节点需要同时运行 Geth 和共识层客户端，两者使用同一个 JWT 密钥文件相互认证。

Geth 的基本启动命令如下：

```bash
# 连接主网（需配合共识层客户端）
geth --http --http.api eth,net --authrpc.addr localhost --authrpc.port 8551 --authrpc.vhosts localhost --authrpc.jwtsecret /path/to/jwtsecret

# 连接 Sepolia 测试网
geth --sepolia --http --http.api eth,net --authrpc.addr localhost --authrpc.port 8551 --authrpc.vhosts localhost --authrpc.jwtsecret /path/to/jwtsecret
```

更多配置和同步选项见 [Geth 官方文档](https://geth.ethereum.org/docs/)。
