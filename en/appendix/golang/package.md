### Managing Dependencies with Go Modules

Early versions of Go had no standard way to manage dependencies, and the community produced tools such as `glide`, `govendor`, and `dep`. Go 1.11 introduced **Go modules**, and Go 1.16 enabled module mode by default. Modules have replaced the older tools.

#### What Are Go Modules?

A module is a collection of Go packages that are released and versioned together. A `go.mod` file in the root directory defines the module. The `go` command records and resolves dependencies between modules.

#### Core Commands

**1. Initialize a Module**

Run the following command in the project’s root directory:

```bash
$ go mod init <module-name>

# Example: go mod init github.com/myuser/myproject
```

This creates a `go.mod` file containing the module path and Go version.

**2. Add or Update Dependencies**

Since Go 1.16, `go build` and `go test` no longer modify `go.mod` by default. They report an error if the source code imports a package that is not yet recorded there. Use `go get` to add a specific dependency, or `go mod tidy` to add everything the source code needs.

To add a dependency or upgrade it to the latest version:

```bash
$ go get example.com/pkg@latest
```

To request a specific version:

```bash
$ go get example.com/pkg@v1.2.3
```

**3. Clean Up Dependencies**

The `tidy` command adds missing modules and removes unused ones to keep `go.mod` in sync with the source code:

```bash
$ go mod tidy
```

#### Configuration Files

*   **go.mod** records the module path, the Go version, and the versions of the modules it depends on. Modules that specify Go 1.17 or later also list the indirect dependencies needed for a build, marked with an `// indirect` comment.
*   **go.sum** records cryptographic hashes of the dependencies, which are used to detect tampering in downloaded modules.

Commit both files to version control.

#### Proxy Configuration (GOPROXY)

By default, the `go` command downloads modules through `proxy.golang.org`, which may not be accessible in mainland China. Set the `GOPROXY` environment variable to use a proxy service based in China instead.

**Qiniu Cloud Proxy:**

```bash
go env -w GOPROXY=https://goproxy.cn,direct
```

**Alibaba Cloud Proxy:**

```bash
go env -w GOPROXY=https://mirrors.aliyun.com/goproxy/,direct
```

#### Offline Builds

If you need to build offline or want to keep the source code of dependencies with your project, run `go mod vendor` to copy them into the project’s `vendor` directory.
