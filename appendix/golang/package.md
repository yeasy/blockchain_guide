### 依赖管理：Go Modules

Go 早期没有统一的依赖管理机制，社区先后出现过 `glide`、`govendor`、`dep` 等工具。Go 1.11 引入 **Go Modules**，Go 1.16 起默认启用模块模式，取代了上述工具。

#### 什么是 Go Modules

模块（Module）是一组共同发布、统一标注版本的 Go 包，由根目录下的 `go.mod` 文件定义。`go` 命令负责记录和解析模块之间的依赖关系。

#### 核心命令

**1. 初始化模块**

在项目根目录下运行：

```bash
$ go mod init <module-name>

# 例如：go mod init github.com/myuser/myproject
```

该命令创建 `go.mod` 文件，写入模块路径和 Go 版本。

**2. 添加/更新依赖**

Go 1.16 起，`go build` 和 `go test` 默认不再修改 `go.mod`，如果源码导入了尚未记录的包就会报错。可以用 `go get` 添加指定的依赖，也可以用 `go mod tidy` 按源码补齐。

添加依赖，或把它升级到最新版本：

```bash
$ go get example.com/pkg@latest
```

指定版本：

```bash
$ go get example.com/pkg@v1.2.3
```

**3. 整理依赖**

`tidy` 命令添加缺失的模块，移除不再使用的模块，使 `go.mod` 与源代码保持一致：

```bash
$ go mod tidy
```

#### 配置文件

*   **go.mod**：记录模块路径、Go 版本和所依赖模块的版本。声明 Go 1.17 或更高版本的模块还会列出构建所需的间接依赖，并用 `// indirect` 注释标明。
*   **go.sum**：记录依赖模块的 Hash 值，用于校验下载内容是否被篡改。

两个文件都应提交到版本库。

#### 代理配置 （GOPROXY）

`go` 命令默认通过 `proxy.golang.org` 下载模块，在中国大陆可能无法正常访问。可以设置 `GOPROXY` 环境变量，改用国内的代理服务。

**七牛云代理：**

```bash
go env -w GOPROXY=https://goproxy.cn,direct
```

**阿里云代理：**

```bash
go env -w GOPROXY=https://mirrors.aliyun.com/goproxy/,direct
```

#### 离线构建

需要离线构建，或者希望把依赖的源码与项目一起保存时，可以运行 `go mod vendor`，将依赖复制到项目的 `vendor` 目录。
