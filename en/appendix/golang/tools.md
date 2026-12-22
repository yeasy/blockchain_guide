### Development Tools

Go comes with commands for reading documentation, compiling, testing, checking, and profiling code. This section covers the most common ones, along with two tools that you install separately, golangci-lint and goimports.

#### go doc and godoc

`go doc` displays the documentation for a package or symbol. For example:

```bash
$ go doc net/http
$ go doc net/http.Client
```

Since Go 1.25, the `-http` flag starts a local documentation server and opens the page in your browser:

```bash
$ go doc -http net/http
```

Older tutorials often use a separate tool, `godoc`, to serve documentation over HTTP. It is now deprecated. Documentation for public modules is also available online at [pkg.go.dev](https://pkg.go.dev/).

#### go build

Compiles packages. For example, to compile the package in the current directory:

```sh
$ go build .
```

Common flags include:

* `-x` prints the commands as they run, which helps when diagnosing build problems.
* `-gcflags` passes flags to the compiler. For example, `-gcflags="all=-N -l"` turns off optimization and inlining to make debugging easier.
* `-ldflags` passes flags to the linker. For example, `-ldflags="-X main.version=1.0.0"` sets the package variable `main.version`.

#### go clean

Removes files that commands such as `go build` and `go test -c` created in the current package directory:

```sh
$ go clean
```

Common flags include:

* `-i` also removes files installed by `go install`.
* `-n` prints the removal commands without running them.
* `-r` cleans dependencies recursively.
* `-x` prints the removal commands as it runs them.
* `-cache` and `-modcache` clear the build cache and the module cache, respectively.

#### go env

Prints Go environment variables. With no arguments, it prints all of them. For example (excerpt):

```bash
$ go env
GOARCH='arm64'
GOOS='darwin'
GOPATH='/Users/user/go'
GOPROXY='https://proxy.golang.org,direct'
GOROOT='/usr/local/go'
```

`go env GOPATH` prints a single variable, and `go env -w NAME=VALUE` changes its default value.

#### go fmt and gofmt

gofmt formats code in a standard style. `go fmt` is a wrapper that runs `gofmt -l -w` on the packages you specify.

The gofmt command has the following syntax:

```sh
$ gofmt [flags] [path ...]
```

Common flags include:

* `-d` displays the differences without changing the files.
* `-e` reports all errors. By default, gofmt reports only the first 10 errors on different lines.
* `-l` lists the files whose formatting differs from the standard style.
* `-r` rewrites code according to a rule, such as `'a[b:len(a)] -> a[b:]'`.
* `-s` tries to simplify the code.
* `-w` writes the result back to the files.

#### go get

Adds, upgrades, or downgrades dependencies of the current module. For example:

```sh
$ go get google.golang.org/grpc@latest
```

The `-u` flag also updates the dependencies of the packages you name to newer minor or patch releases. The `-d` flag once meant “download without installing.” That has been the default since Go 1.18, and the flag is now deprecated.

To install command-line tools, use `go install` instead.

#### go install

Compiles packages and installs the resulting executables in the directory named by `GOBIN`, which defaults to `$GOPATH/bin`.

When you include a version suffix, `go install` ignores the `go.mod` file in the current directory, so installing a tool does not affect your project’s dependencies:

```sh
$ go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
```

#### go list

Lists information about packages or modules. By default, it prints package import paths. For example, the following commands list all packages in the current module and all modules involved in the build:

```sh
$ go list ./...
$ go list -m all
```

The `-f` and `-json` flags control the output format. The `-e` flag lets the command continue when it encounters packages with errors.

#### go run

Compiles and runs a main package directly, as in `go run .`. The package must be named `main` and define a `main` function as its entry point.

#### go test

Runs a package’s tests (`*_test.go` files). For example, to test all packages in the current directory and its subdirectories:

```sh
$ go test ./...
```

Common flags include:

* `-v` prints detailed output for each test.
* `-run` runs only the tests whose names match a regular expression.
* `-race` enables the data race detector.

#### golangci-lint

golangci-lint runs many code checkers in parallel and combines their results. The older golint has been deprecated and archived.

The [official documentation](https://golangci-lint.run/docs/welcome/install/local/) recommends installing a prebuilt binary and does not guarantee that builds made with `go install` will work. On macOS, you can also use Homebrew:

```bash
$ brew install golangci-lint
```

Run the following command from the project root to check all packages:

```bash
$ golangci-lint run ./...
```

The `...` includes subdirectories recursively.

#### goimports

goimports adds missing imports, removes unused ones, and formats code in the same style as gofmt. To install it, run:

```bash
$ go install golang.org/x/tools/cmd/goimports@latest
```

Pass it the files or directories to process. Common flags include:

* `-d` displays the differences without changing the files.
* `-e` reports all errors.
* `-l` lists the files that need changes.
* `-w` writes the result back to the files.
* `-srcdir` resolves imports as if the code were in the specified directory.

#### go vet

Finds suspicious code that the compiler accepts, such as Printf calls whose arguments do not match the format string, locks copied by value, and unreachable code:

```bash
$ go vet ./...
```

#### go fix

Rewritten in Go 1.26, `go fix` updates code to use newer language and standard library features. With the `-diff` flag, it displays the changes without modifying the files:

```bash
$ go fix -diff ./...
```

#### go tool

Runs the low-level tools that come with Go, such as compile, link, cover, nm, objdump, pprof, and trace. Since Go 1.24, it can also run tools declared with `tool` directives in `go.mod`.

For example, trace analyzes events that occur while a program runs. These include the creation, blocking, and termination of goroutines, as well as system calls and network I/O. The following commands record the events of a benchmark and display them in a browser:

```bash
$ go test -bench=. -trace trace.out
$ go tool trace trace.out
```

Run `go tool <name> -h` to see the flags that a tool supports.

#### The pprof Packages

pprof analyzes how much CPU, memory, and other resources a program uses. The standard library provides two packages for collecting the data.

A long-running service can import `net/http/pprof` to serve live data over HTTP:

```go
import (
	"log"
	"net/http"
	_ "net/http/pprof"
)

func main() {
	// Listen on the local interface only so that runtime data is not exposed
	go func() {
		log.Println(http.ListenAndServe("localhost:6060", nil))
	}()

	// Application code
}
```

While the program is running, visit `http://localhost:6060/debug/pprof/` for information about goroutines, threads, and heap memory.

A program that finishes on its own can use `runtime/pprof` to write the data to files for later analysis. For example, the following program imitates mining by computing hashes repeatedly while it collects CPU and memory data:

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

// mine finds a nonce for which the SHA-256 hash starts with the given number of zero bits.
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

	// Application code
	for i := 0; i < 10; i++ {
		fmt.Println(mine([]byte(fmt.Sprintf("block %d", i)), 22))
	}
	pprof.StopCPUProfile()

	// Export memory statistics
	mem, err := os.Create("mem.prof")
	if err != nil {
		log.Fatal("could not create memory profile: ", err)
	}
	defer mem.Close()
	runtime.GC() // Collect garbage first so the profile reflects live objects
	if err := pprof.WriteHeapProfile(mem); err != nil {
		log.Fatal("could not write memory profile: ", err)
	}
}
```

Save the code as main.go, then build and run it to create cpu.prof and mem.prof in the current directory. Then use `go tool pprof` to list the functions that use the most CPU time:

```bash
$ go build -o main main.go
$ ./main
$ go tool pprof -top main cpu.prof
```

The results show that nearly all the time goes to `crypto/sha256.Sum256` and the functions it calls.

Add the `-http` flag to explore flame graphs, call graphs, and source code in a browser. Call graphs require [Graphviz](https://graphviz.org/):

```bash
$ go tool pprof -http=localhost:8080 main cpu.prof
```

The flame graph below is drawn from a profile of this program. Each function is called by the one above it, and the width of each box shows the share of CPU time used by a function and the functions it calls.

![CPU flame graph of the mining example. Sum256 and the functions it calls take about 92% of the CPU time.](_images/pprof.svg)

*Light blue marks `Sum256` and the functions it calls. Functions below 3% are omitted. The profile was taken with Go 1.27, and the shares vary with the machine and Go version.*

To record a trace file from your own code, use the `runtime/trace` package, then analyze the file with `go tool trace` as described above.
