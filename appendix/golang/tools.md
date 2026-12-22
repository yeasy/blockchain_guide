### 高效开发工具

Go 自带文档查询、编译、测试、代码检查和性能分析等命令。本节介绍其中常用的命令，以及 golangci-lint 和 goimports 两款独立安装的工具。

#### go doc 和 godoc

`go doc` 显示指定包或符号的文档，例如：

```bash
$ go doc net/http
$ go doc net/http.Client
```

从 Go 1.25 起，加上 `-http` 参数可以启动本地文档服务，并在浏览器中打开对应页面：

```bash
$ go doc -http net/http
```

早期教程常用独立的 `godoc` 工具提供 Web 文档，该工具现已弃用。公开模块的文档也可以在 [pkg.go.dev](https://pkg.go.dev/) 在线查阅。

#### go build

编译软件包，例如编译当前目录下的包：

```sh
$ go build .
```

常用参数如下：

* `-x`：打印执行的命令，用于排查编译问题。
* `-gcflags`：指定编译器参数。例如，`-gcflags="all=-N -l"` 关闭优化和内联，便于使用调试器。
* `-ldflags`：指定链接器参数。例如，`-ldflags="-X main.version=1.0.0"` 设置包变量 `main.version` 的值。

#### go clean

删除当前包目录下由 `go build`、`go test -c` 等命令生成的文件：

```sh
$ go clean
```

常用参数如下：

* `-i`：同时删除 `go install` 安装的文件。
* `-n`：只打印将要执行的删除命令，不实际执行。
* `-r`：递归清理所依赖的包。
* `-x`：执行并打印删除命令。
* `-cache`、`-modcache`：分别清空编译缓存和模块缓存。

#### go env

打印与 Go 相关的环境变量。不带参数时打印全部，例如（节选）：

```bash
$ go env
GOARCH='arm64'
GOOS='darwin'
GOPATH='/Users/user/go'
GOPROXY='https://proxy.golang.org,direct'
GOROOT='/usr/local/go'
```

`go env GOPATH` 只打印指定的变量，`go env -w NAME=VALUE` 修改默认值。

#### go fmt 和 gofmt

gofmt 按统一风格格式化代码。`go fmt` 是对它的封装，相当于对指定的包执行 `gofmt -l -w`。

gofmt 命令的使用格式如下：

```sh
$ gofmt [flags] [path ...]
```

常用参数如下：

* `-d`：显示修改前后的差异，不写入文件。
* `-e`：报告所有错误。默认只报告不同行上的前 10 个错误。
* `-l`：列出格式不符合规范的文件。
* `-r`：按指定规则重写代码，例如 `'a[b:len(a)] -> a[b:]'`。
* `-s`：尝试简化代码。
* `-w`：将结果写回文件。

#### go get

为当前模块添加、升级或降级依赖，例如：

```sh
$ go get google.golang.org/grpc@latest
```

加上 `-u` 参数，会把所指定包的依赖也更新到较新的次版本或补丁版本。早期用于“只下载不安装”的 `-d` 参数，自 Go 1.18 起成为默认行为，现已弃用。

安装命令行工具应使用 `go install`。

#### go install

编译软件包，并把生成的可执行文件安装到 `GOBIN` 指定的目录，默认为 `$GOPATH/bin`。

带版本后缀时，`go install` 会忽略当前目录的 `go.mod`，因此安装工具不会影响项目的依赖：

```sh
$ go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
```

#### go list

列出包或模块的信息，默认输出包的导入路径。例如，下面的命令分别列出当前模块的所有包和构建所涉及的全部模块：

```sh
$ go list ./...
$ go list -m all
```

`-f` 和 `-json` 参数用于指定输出格式，`-e` 参数使命令遇到有错误的包时继续执行。

#### go run

编译并直接运行某个主程序包，例如 `go run .`。包名必须为 `main`，并且包含入口函数 `main`。

#### go test

执行软件包的测试用例（`*_test.go` 文件）。例如，测试当前目录及其子目录下的所有包：

```sh
$ go test ./...
```

常用参数如下：

* `-v`：输出每个测试的详细日志。
* `-run`：只运行名称匹配指定正则表达式的测试。
* `-race`：启用数据竞争检测。

#### golangci-lint

golangci-lint 可以并行运行多种代码检查工具，并汇总结果。早期常用的 golint 已弃用并归档。

[官方文档](https://golangci-lint.run/docs/welcome/install/local/)推荐安装预编译的二进制文件，不保证通过 `go install` 安装的版本能正常工作。macOS 用户也可以使用 Homebrew：

```bash
$ brew install golangci-lint
```

在项目根目录下运行以下命令，检查所有包：

```bash
$ golangci-lint run ./...
```

其中 `...` 表示递归包含子目录。

#### goimports

goimports 自动补全缺失的 import，删除未使用的 import，并按 gofmt 的风格格式化代码。安装命令如下：

```bash
$ go install golang.org/x/tools/cmd/goimports@latest
```

使用时指定文件或目录，常用参数如下：

* `-d`：显示差异，不写入文件。
* `-e`：报告所有错误。
* `-l`：列出需要修改的文件。
* `-w`：将结果写回文件。
* `-srcdir`：解析 import 时，视代码位于指定目录。

#### go vet

检查编译器不会报错的可疑代码，如 Printf 的格式字符串与参数不匹配、按值复制锁，以及不可达代码等：

```bash
$ go vet ./...
```

#### go fix

Go 1.26 重写了 `go fix`，用于将代码改为较新的语言和标准库写法。加上 `-diff` 参数时只显示差异，不修改文件：

```bash
$ go fix -diff ./...
```

#### go tool

运行 Go 自带的底层工具，如 compile、link、cover、nm、objdump、pprof 和 trace。从 Go 1.24 起，它还可以运行 `go.mod` 中用 `tool` 指令声明的工具。

例如，trace 可以分析程序运行过程中的事件，包括 goroutine 的创建、阻塞和结束，以及系统调用和网络 I/O 等。以下命令记录基准测试的事件，并在浏览器中展示：

```bash
$ go test -bench=. -trace trace.out
$ go tool trace trace.out
```

各工具支持的参数可以通过 `go tool <工具名> -h` 查看。

#### pprof 工具包

pprof 用于分析程序的 CPU、内存等资源消耗。标准库提供了两个采集数据的包。

长期运行的服务可以导入 `net/http/pprof` 包，通过 HTTP 提供实时数据：

```go
import (
	"log"
	"net/http"
	_ "net/http/pprof"
)

func main() {
	// 只监听本地地址，避免对外暴露运行数据
	go func() {
		log.Println(http.ListenAndServe("localhost:6060", nil))
	}()

	// 应用程序代码
}
```

程序运行后，访问 `http://localhost:6060/debug/pprof/`，即可查看 goroutine、线程和堆内存等信息。

运行后自行结束的程序可以使用 `runtime/pprof` 包，将数据写入文件后再分析。例如，下面的程序模拟挖矿过程，反复计算 Hash 值，同时采集 CPU 和内存数据：

```go
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/pprof"
)

// mine 查找一个随机数，使 SHA-256 结果的前 bits 位为 0
func mine(data []byte, bits int) uint64 {
	buf := append(append([]byte{}, data...), make([]byte, 8)...)
	for nonce := uint64(0); ; nonce++ {
		binary.BigEndian.PutUint64(buf[len(data):], nonce)
		sum := sha256.Sum256(buf)
		if binary.BigEndian.Uint64(sum[:8])>>(64-bits) == 0 {
			return nonce
		}
	}
}

func main() {
	cpu, err := os.Create("cpu.prof")
	if err != nil {
		log.Fatal("could not create CPU profile: ", err)
	}
	defer cpu.Close()
	if err := pprof.StartCPUProfile(cpu); err != nil {
		log.Fatal("could not start CPU profile: ", err)
	}

	// 应用代码
	for i := 0; i < 10; i++ {
		fmt.Println(mine([]byte(fmt.Sprintf("block %d", i)), 22))
	}
	pprof.StopCPUProfile()

	// 导出内存统计
	mem, err := os.Create("mem.prof")
	if err != nil {
		log.Fatal("could not create memory profile: ", err)
	}
	defer mem.Close()
	runtime.GC() // 先触发垃圾回收，使统计反映当前存活的对象
	if err := pprof.WriteHeapProfile(mem); err != nil {
		log.Fatal("could not write memory profile: ", err)
	}
}
```

将代码保存为 main.go，编译并运行，当前目录下会生成 cpu.prof 和 mem.prof 文件。随后用 `go tool pprof` 列出 CPU 消耗最多的函数：

```bash
$ go build -o main main.go
$ ./main
$ go tool pprof -top main cpu.prof
```

结果显示，时间几乎都花在 `crypto/sha256.Sum256` 及其调用的函数上。

加上 `-http` 参数，可以在浏览器中交互查看火焰图、调用图和源码等，其中调用图需要安装 [Graphviz](https://graphviz.org/)：

```bash
$ go tool pprof -http=localhost:8080 main cpu.prof
```

下图按这个程序的采样结果绘制了火焰图。上层函数调用下层函数，每一格的宽度表示该函数及其调用的函数所占的 CPU 时间比例。

![挖矿示例程序的 CPU 火焰图：Sum256 及其调用的函数约占 92% 的 CPU 时间](_images/pprof.svg)

*浅蓝为 `Sum256` 及其调用的函数，占比低于 3% 的函数未画出。采样使用 Go 1.27，具体比例因机器和 Go 版本而异。*

如需记录 trace 文件，可以在代码中使用 `runtime/trace` 包，再用前面介绍的 `go tool trace` 分析。
