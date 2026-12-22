## 安装 Fabric

本节介绍如何安装 Hyperledger Fabric 的二进制工具、镜像和官方示例。[本书的 Compose 实验](start_docker.md)自带演示身份，并从容器内运行 Fabric 工具，可以直接从该实验开始。

Fabric 官方提供的 `install-fabric.sh` 脚本可以按需下载 Docker 镜像、二进制文件（`peer`、`orderer`、`configtxgen`、`osnadmin` 等）以及示例代码（`fabric-samples`）。

## 准备工作

### 1. 操作系统

Linux、macOS 或 Windows（通过 WSL2）。

### 2. 安装 Git 和 cURL

确保系统已安装 `git` 和 `curl`。以 Ubuntu 为例：

```bash
sudo apt-get install git curl
```

### 3. 安装 Docker

下载镜像和运行测试网络需要 Docker 与 Docker Compose，安装方法和版本要求见[配置容器环境](install_docker.md)。

## 使用官方脚本安装（推荐）

### 步骤 1：创建工作目录

```bash
mkdir -p $HOME/hyperledger
cd $HOME/hyperledger
```

### 步骤 2：运行安装脚本

以下命令先从官方仓库下载脚本，再执行安装。在生产或受控环境中，应先审查脚本内容，不要通过短链接获取脚本，也不要把远程脚本直接用管道交给 Bash 执行。

```bash
curl -sSLO https://raw.githubusercontent.com/hyperledger/fabric/main/scripts/install-fabric.sh
chmod +x install-fabric.sh
./install-fabric.sh docker binary samples
```

脚本默认安装内置的 Fabric 与 Fabric CA 版本，其中 CA 版本未必是最新补丁版。需要固定版本时可以显式指定，例如 Fabric v2.5.17 和 Fabric CA v1.5.24：

```bash
./install-fabric.sh --fabric-version 2.5.17 --ca-version 1.5.24 docker binary samples
```

该脚本会执行以下操作：
1.  克隆 `fabric-samples` 仓库，如果没有与 Fabric 版本对应的标签，则使用 main 分支。
2.  下载 Fabric 二进制文件（`peer`、`orderer`、`configtxgen` 等）到 `fabric-samples/bin`，默认配置文件放在 `fabric-samples/config`。
3.  下载 Fabric CA 客户端和服务端二进制文件到 `fabric-samples/bin`。
4.  拉取 `fabric-peer`、`fabric-orderer`、`fabric-ccenv`、`fabric-baseos` 和 `fabric-ca` 镜像。脚本不拉取 `fabric-tools`。

### 步骤 3：配置环境变量

将二进制文件所在目录添加到 `PATH`：

```bash
export PATH=$HOME/hyperledger/fabric-samples/bin:$PATH
```

验证安装是否成功：

```bash
peer version
```

## 从源码编译安装（高级）

参与 Fabric 开发，或需要测试尚未发布的改动时，可以从源码编译。

### 1. 安装 Go 语言环境

按目标版本 `go.mod` 的声明安装 Go。例如 Fabric v2.5.17 声明 Go 1.27.5，v3.1.5 声明 Go 1.26.4。

### 2. 获取源码

```bash
git clone https://github.com/hyperledger/fabric.git
cd fabric
git checkout v2.5.17
```

不切换标签时，编译的是 main 分支的开发版本。

### 3. 编译

使用 `make` 命令编译，生成的二进制文件位于 `build/bin` 目录。

```bash
# 编译全部二进制文件
make native

# 或者单独编译
make peer
make orderer
make configtxgen
```

v2.5.17 的 `make all` 还会构建 Docker 镜像，并运行代码检查、单元测试和集成测试。只需要二进制文件时不必使用。

### 4. 安装

将编译好的二进制文件移到 `PATH` 包含的目录，或把 `build/bin` 加入 `PATH`。
