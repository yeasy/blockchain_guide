### 安装与配置 Golang 环境

Go 可以通过包管理器安装，也可以从官方网站下载安装包。包管理器提供的版本可能滞后，需要最新版本时推荐后一种方式。

#### 1. 下载安装包

访问 [Go 官方下载页面](https://go.dev/dl/)，选择与操作系统和处理器架构对应的安装包。

以 x86-64 架构的 Linux 为例，应下载名为 `go1.xx.y.linux-amd64.tar.gz` 的文件，其中 `1.xx.y` 为版本号。

#### 2. 安装

**Linux (Tarball):**

把下面的变量替换为实际下载的文件名和下载页面给出的 SHA256 值。校验通过后，删除旧的安装（如果存在），再将新包解压到 `/usr/local/go`：

```bash
$ GO_TARBALL=go1.xx.y.linux-amd64.tar.gz
$ GO_SHA256=<从 go.dev/dl 复制的 SHA256>
$ printf '%s  %s\n' "$GO_SHA256" "$GO_TARBALL" | sha256sum -c - &&
    sudo rm -rf /usr/local/go &&
    sudo tar -C /usr/local -xzf "$GO_TARBALL"
```

**macOS (PKG):**
直接双击下载的 `.pkg` 文件，按照向导完成安装。

**Windows (MSI):**
直接双击下载的 `.msi` 文件，按照向导完成安装。

#### 3. 配置环境变量

通过 tarball 安装时，需要把 `go` 命令所在的目录加入 `PATH`；PKG 和 MSI 安装程序会自动完成这一步。用 `go install` 安装的工具默认放在 `$HOME/go/bin`，可以一并加入。

编辑 Shell 配置文件（如 `$HOME/.bashrc`、`$HOME/.zshrc` 或 `/etc/profile`），添加：

```bash
export PATH=$PATH:/usr/local/go/bin:$HOME/go/bin
```

保存文件并使配置生效（例如 `source ~/.bashrc`）。

**验证安装：**

在终端运行以下命令，如果显示版本号，说明安装成功：

```bash
$ go version
go version go1.xx.y linux/amd64
```

#### 4. 关于项目工作区 （Workspace）

早期版本的 Go 要求把项目代码都放在 `$GOPATH/src` 目录下。Go 1.11 引入 Go Modules 后不再有此限制，可以在任意位置创建项目：

```bash
mkdir my-project
cd my-project
go mod init example.com/my-project
```

依赖的添加和整理见[依赖管理：Go Modules](package.md)，安装的更多细节见[官方文档](https://go.dev/doc/install)。
