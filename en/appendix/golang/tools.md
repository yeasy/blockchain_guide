### Tools for Efficient Development

Go comes with a range of tools and commands that simplify program maintenance, compilation, and debugging.

#### go doc and godoc

go doc displays documentation for a specified package.

godoc is a similar but more powerful command. It serves documentation over HTTP so you can browse package documentation in a web browser.

To install it, run:

```bash
$ go install golang.org/x/tools/cmd/godoc@latest
```

The godoc command has the following syntax:

```bash
$ godoc package [name ...]
```

Useful command-line flags include:

* `-http=:PORT` specifies the address to listen on. The default is `:6060`.
* `-index` enables keyword indexing.
* `-play` enables the Go Playground so you can test Go code in your browser.

For example, the following command starts a local site similar to [https://go.dev/](https://go.dev/), complete with documentation for local packages and a playground.

```bash
$ godoc -http=:6060 -index -play
```

![Local website started by godoc](_images/godoc.png)

#### go build

Compiles packages. For example, to compile the current package, run:

```sh
$ go build .
```

Supported flags include:

* `-x` prints detailed information about the commands executed to help with debugging.
* `-gcflags` specifies compiler flags.
* `-ldflags` specifies linker flags. A common use is to set the value of a package variable at link time with -X.

#### go clean

Cleans up a project by removing binaries and temporary files generated during compilation. The command has the following syntax:

```sh
$ go clean
```

Supported flags include:

* `-i` removes files installed by go install.
* `-n` prints the removal commands without executing them so you can check what would happen.
* `-r` recursively cleans up dependencies as well.
* `-x` prints the removal commands as it executes them so you can check what happens.

#### go env

Prints Go environment variables. The command has the following syntax:

```bash
$ go env [var ...]
```

For example, run the following command to display all Go environment variables.

```bash
$ go env

GOARCH="amd64"
GOBIN=""
GOEXE=""
GOHOSTARCH="amd64"
GOHOSTOS="darwin"
GOOS="darwin"
GOPATH="/opt/Go"
GORACE=""
GOROOT="/usr/local/go/1.23.5/libexec"
GOTOOLDIR="/usr/local/go/1.23.5/libexec/pkg/tool/darwin_amd64"
GCCGO="gccgo"
CC="clang"
GOGCCFLAGS="-fPIC -m64 -pthread -fno-caret-diagnostics -Qunused-arguments -fmessage-length=0 -fdebug-prefix-map=/var/folders/d8/3h28zg552853gpp7ymrxl2r80000gn/T/go-build128111214=/tmp/go-build -gno-record-gcc-switches -fno-common"
CXX="clang++"
CGO_ENABLED="1"
PKG_CONFIG="pkg-config"
CGO_CFLAGS="-g -O2"
CGO_CPPFLAGS=""
CGO_CXXFLAGS="-g -O2"
CGO_FFLAGS="-g -O2"
CGO_LDFLAGS="-g -O2"
```

#### go fmt and gofmt

Both commands check and correct code formatting.

go fmt wraps the gofmt tool and runs `gofmt -l -w` by default.

The gofmt command has the following syntax:

```sh
$ gofmt [flags] [path ...]
```

Supported flags include:

* `-d` displays formatting differences without changing the files.
* `-e` prints all errors. The default is to print only 10 lines.
* `-l` lists the paths of files that need formatting.
* `-r` specifies a rewrite rule.
* `-s` attempts to simplify the code.
* `-w` reformats code to match the default style and writes the changes to the files.

#### go get

With Go modules, `go get` primarily adds or updates dependencies in the current module. For example:

```sh
$ go get google.golang.org/grpc@latest
```

Supported flags include:

* `-u` forces an update to the latest version.

Note: The `-d` flag originally meant “download without installing.” Since Go 1.18, this has been the default behavior in all cases, and the flag is deprecated. Current versions display the warning `-d flag is deprecated`.

Note: To install a command-line tool, use `go install` with an explicit version instead (for example, `go install google.golang.org/protobuf/cmd/protoc-gen-go@latest`). This keeps the tool out of your project’s dependencies.

#### go install

Compiles local packages and installs the resulting binaries in $GOPATH/bin.

This is equivalent to running `go build` and then copying the binaries.

#### go list

Lists all import dependencies of local packages.

The command has the following syntax:

```sh
$ go list [-e] [-f format] [-json] [build flags] [packages]
```

The -e flag lets you ignore package errors.

#### go run

Compiles and runs a main package directly.

You can use `go run` only with a main package, which must define a main function named main as its entry point.

#### go test

Runs the tests included in a package (`*_test.go` files). For example, the following command recursively runs all tests in the current package and its subpackages.

```sh
$ go test ./...
```

Supported flags include:

* `-v` enables verbose test logs to help with debugging.

#### golangci-lint

Checks code style and reports code that deviates from Go’s recommended style.

Note: golint has been deprecated and archived. The recommended replacement, golangci-lint, provides more comprehensive code checks.

To install the tool, run:

```bash
$ go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
```

To use it, specify a package path. For example, the following command checks the style of all code in the Hyperledger Fabric project.

```bash
$ golangci-lint run ./...
```

The trailing `...` tells the tool to check all subdirectories recursively.

#### goimports

goimports is another code style checker. It focuses on import formatting and can automatically correct problems.

To install the tool, run:

```bash
$ go install golang.org/x/tools/cmd/goimports@latest
```

To use it, specify a package path.

goimports also supports several useful flags.

`-d` displays the proposed changes without writing them to the files.
`-e` displays all errors.
`-l` lists the paths of files with errors.
`-w` writes changes directly to the files without displaying them.
`-srcdir` specifies the directory relative to which the tool looks up packages.

#### go vet

go vet performs basic correctness checks. It looks for problems such as missing function arguments, unreachable code, and mismatches between format strings and arguments. To use it, pass the path of the package you want to check.

#### go tool

The `go tool` command provides many useful subcommands, including addr2line, api, asm, cgo, compile, cover, dist, doc, fix, link, nm, objdump, pack, pprof, and trace.

Commonly used subcommands include fix and trace.

The fix command automatically updates older code to use features of newer Go versions.

The trace command analyzes trace files to track events during program execution. These include goroutine creation, activity, and termination, as well as low-level events such as system calls and network I/O. It also provides a graphical interface. For example, the following commands open a web page that shows how the program ran.

```bash
$ go test -bench=. -trace trace.out
$ go tool trace trace.out
```

Use `go tool cmd -h` to see the flags supported by a particular subcommand. We won’t cover them in detail here.

#### The pprof Packages

Go includes profiling tools that let you examine a program’s CPU, memory, and other resource usage at runtime.

Go currently provides two profiling packages. To view runtime information such as goroutines and call stacks in a browser while the program runs, import `net/http/pprof` and start a web server in your code, as shown below.

```go
import (
	"net/http"
	_ "net/http/pprof"
)

func main() {
	// Serve the profiling web interface at localhost:6060/debug/pprof
	go func() {
		http.ListenAndServe("localhost:6060", nil)
	}()

	// Application code
}
```

Once the program starts, visit localhost:6060/debug/pprof to view live information about goroutines, threads, stack usage, and more.

To analyze the results after the program finishes, use the `runtime/pprof` package and enable profiling in your code.

For example, the following main.go file uses goroutines to start several timers without releasing them.

```go
package main

import (
    "flag"
    "fmt"
    "log"
    "os"
    "runtime"
    "runtime/pprof"
    "time"
    "github.com/pkg/errors"
)

func testTimeout() error{
    incChan := make(chan int, 1)
    errChan := make(chan error, 1)
    timeout := 10 * time.Millisecond

    go func() {
        incChan <- 1
    }()

    select {
    case <-time.NewTicker(timeout).C:
        fmt.Println("Ticker")
        return errors.Errorf("Timed out waiting for connection message")
    case m := <-incChan:
        fmt.Printf("incChan: %d\n", m)
        return nil
    case err := <-errChan:
        fmt.Println("errChan")
        return errors.WithStack(err)
    }
}

var cpuprofile = flag.String("cpuprofile", "cpu.prof", "write cpu profile to `file`")
var memprofile = flag.String("memprofile", "mem.prof", "write memory profile to `file`")

func main() {
    // Enable CPU profiling
    flag.Parse()
    if *cpuprofile != "" {
        f, err := os.Create(*cpuprofile)
        if err != nil {
            log.Fatal("could not create CPU profile: ", err)
        }
        if err := pprof.StartCPUProfile(f); err != nil {
            log.Fatal("could not start CPU profile: ", err)
        }
        defer pprof.StopCPUProfile()
    }

    // Application code
    i := 1
    for i = 1; i <= 100; i++ {
        fmt.Println(i)
        go testTimeout()
        time.Sleep(time.Duration(1) * time.Second)
    }

    // Export memory statistics
    if *memprofile != "" {
        f, err := os.Create(*memprofile)
        if err != nil {
            log.Fatal("could not create memory profile: ", err)
        }
        runtime.GC() // get up-to-date statistics
        if err := pprof.WriteHeapProfile(f); err != nil {
            log.Fatal("could not write memory profile: ", err)
        }
        f.Close()
    }
}
```

Compile the program with `go build -o main .` and run `./main`. You’ll see CPU usage gradually increase. We avoid `go run` here because pprof will need to read the binary’s symbol table later.

When the program finishes, it creates cpu.prof and mem.prof in the same directory. These files record information about calls made during execution. You can analyze them with the pprof tool or, in newer versions of Go, with `go tool pprof`. Here we’ll examine CPU usage.

*Note: If you don’t have pprof installed, run `go install github.com/google/pprof@latest`.*

One of the most common uses of pprof is to provide an interactive web interface for exploring call graphs, flame graphs, and CPU usage. To open it, run:

```bash
$ pprof -http=localhost:6060 main cpu.prof
```

You can explore runtime information from different perspectives to identify the parts of the program that consume the most resources, as shown below.

![pprof web interface](_images/pprof.png)

The runtime package also includes tools such as `runtime/trace`, which generates trace files for event analysis. Its usage is similar to that of `runtime/pprof`, so we won’t cover it in detail here.
