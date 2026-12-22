## 贡献代码

超级账本的各个项目都提供开发和提交代码的指南，一般放在代码仓库的 `docs` 目录或根目录的 `CONTRIBUTING.md` 中。本节以 Fabric 的 main 分支为例说明贡献流程，更多细节见 [Fabric 贡献指南](https://hyperledger-fabric.readthedocs.io/en/latest/CONTRIBUTING.html)。

### 安装环境

推荐在 Linux 或 macOS 中开发；Windows 用户可以使用 WSL2 中的 Linux 环境。

各项目的依赖见其文档。Fabric 开发者需要安装：

* Git：获取代码并管理版本；
* [GitHub CLI](https://cli.github.com/)（`gh`）：在命令行中 fork 仓库和创建合并请求。早期常用的 `hub` 已不再活跃维护；
* Go：版本以目标分支 `go.mod` 的声明为准，从 [go.dev](https://go.dev) 安装。依赖由 Go Modules 管理，无需配置 GOPATH；
* Docker：构建镜像和运行部分测试时使用，macOS 下可安装 [Docker Desktop](https://www.docker.com/products/docker-desktop)；
* Make、C 编译器和 jq：用于编译和测试。

首次使用 Git 时，需要配置提交所用的姓名和邮箱：

```bash
$ git config --global user.name "Your name"
$ git config --global user.email "Your-addr@some-email-server"
```

### 获取代码

注册 GitHub 账号，用 `gh auth login` 登录并按提示配置 SSH 或 HTTPS 凭据。外部贡献者从个人 fork 提交合并请求，无需加入 Hyperledger 的 GitHub 组织。

执行如下命令，把官方仓库 fork 到自己名下，并克隆到本地：

```sh
$ gh repo fork hyperledger/<PROJECT> --clone
$ cd <PROJECT>
```

本地仓库此时有两个远端：

* `origin`：指向自己的 fork，用于推送改动；
* `upstream`：指向官方仓库，用于同步更新。

### 编译和测试

编译和测试任务都由仓库根目录的 Makefile 定义。以下是 Fabric 的常用目标。

#### 生成命令文档

执行如下命令：

```sh
$ make help-docs
```

#### 安装 go tools

执行如下命令：

```sh
$ make gotools
```

#### 语法格式检查

执行如下命令：

```sh
$ make linter
```

#### 编译二进制文件

执行如下命令：

```sh
$ make native
```

该命令生成 orderer、peer、configtxgen、configtxlator、cryptogen、discover、ledgerutil 和 osnadmin 等可执行文件，位于 `build/bin` 目录。

也可以用可执行文件的名称单独编译。`make peer` 只生成本地可执行文件，对应的 Docker 镜像要用 `make peer-docker` 构建：

```sh
$ make peer
```

#### 生成 Docker 镜像

执行如下命令：

```sh
$ make docker
```

#### 执行所有的检查和测试

基础检查包括许可证头、行尾空格、代码规范和命令文档等：

```sh
$ make basic-checks
```

集成测试耗时较长，需要 Docker 环境，并会先构建所需镜像：

```sh
$ make integration-test
```

#### 执行单元测试

执行如下命令：

```sh
$ make unit-test
```

只想运行某个测试时，进入该测试所在的包目录执行：

```sh
$ go test -v -run=TestGetFoo
```

### 提交代码

先在项目的 GitHub Issues 中查找未分配的任务，留言或在 Discord 中说明意向，由维护者分配；也可以自行创建 Issue。较大的特性要先撰写 RFC 描述设计，可参考 [Fabric 的 RFC 仓库](https://github.com/hyperledger/fabric-rfcs)。

假设要处理编号为 1234 的 Issue，先创建新分支：

```sh
$ git switch -c issue-1234
```

完成代码和相应测试后，运行前述检查和单元测试，全部通过后提交到本地仓库：

```sh
$ git add <FILES>
$ git commit -s
```

`-s` 会在提交消息末尾添加 `Signed-off-by` 行，表示贡献者接受[开发者原创声明](https://github.com/hyperledger/fabric/blob/main/docs/source/DCO1.1.txt)（Developer Certificate of Origin，DCO）。Fabric 要求每个提交都带有这一行。

Git 随后打开编辑器，供填写提交消息，例如：

```text
Fix duplicate messages in gossip

This change fixes a bug that sends duplicate messages in the
gossip protocol.

Explain what the problem is, why the change is needed, what it
does, and any remaining issues.

Resolves #1234
```

标题不超过 55 个字符，与正文之间空一行。正文说明所解决的问题、修改理由、主要改动和遗留问题。写上 `Resolves #1234`，对应 Issue 会在 PR 合并后自动关闭。

将分支推送到自己的 fork，再创建合并请求（Pull Request，PR）：

```bash
$ git push --set-upstream origin issue-1234
$ gh pr create --base main
```

### 评审代码

PR 创建后会自动触发 CI 测试，并通知维护者评审。如果长时间没有回应，可以在 PR 中留言，或在 Hyperledger Discord 的对应频道内提醒。

需要按评审意见修改时，可以修订原提交并更新 PR：

```sh
$ git add <FILES>
$ git commit --amend
$ git push --force-with-lease
```

`--force-with-lease` 会在远端分支出现本地未知的新提交时拒绝覆盖。

每个 PR 只解决一个明确的问题，改动尽量控制在 200～300 行以内。超过 300 行的 PR 很可能被要求拆分。

PR 合并后，更新本地主分支，并删除不再使用的分支：

```bash
$ git switch main
$ git pull --ff-only upstream main
$ git push origin main
$ git push -d origin issue-1234
$ git branch -D issue-1234
```

如果 PR 以压缩（squash）方式合并，Git 会认为本地分支尚未合并，此时 `git branch -d` 会拒绝删除，所以这里使用 `-D`。执行前先确认 PR 已合并。

### 完整流程

![代码提交流程](_images/patchset-lifecycle.png)

上图概括了从认领任务到合并代码的流程：克隆并 fork 仓库，创建分支并提交改动，发起 PR，再根据评审意见反复修订，直至合并。图中使用的是早期的 `hub` 工具和 `master` 分支，实际操作以本节的 `gh` 命令和 `main` 分支为准。
