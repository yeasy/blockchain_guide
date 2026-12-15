### Dependency Management with Go Modules

Before Go 1.11, Go lacked a standard, officially supported mechanism for managing dependencies. The community developed third-party tools such as `dep`, `govendor`, and `glide`. Go 1.11 introduced **Go modules**, and Go 1.16 enabled module mode by default.

#### What Are Go Modules?

A module is a collection of related Go packages. Modules are the units in which Go source code is distributed and versioned. The `go` command supports modules directly, including recording and resolving dependencies on other modules.

A `go.mod` file in the root directory defines the module.

#### Core Commands

For everyday work with Go modules, you’ll use the `go` command-line tool.

**1. Initialize a Module**

Run the following command in the project’s root directory:

```bash
$ go mod init <module-name>

# Example: go mod init github.com/myuser/myproject
```

This creates a `go.mod` file containing the module name and Go version.

**2. Add or Update Dependencies**

Since Go 1.16, `go build` and `go test` report an error by default if a newly imported package requires changes to `go.mod`. Use `go get` to add a specific dependency or `go mod tidy` to synchronize dependencies with the source code.

To add or upgrade a dependency to the latest version, specify `@latest` explicitly:

```bash
$ go get example.com/pkg@latest
```

To request a specific version:

```bash
$ go get example.com/pkg@v1.2.3
```

**3. Clean Up Dependencies**

During development, `go.mod` may accumulate dependencies you no longer use, for example, after you remove import statements. The `tidy` command cleans them up automatically.

```bash
$ go mod tidy
```

This command adds missing modules and removes unused ones to keep `go.mod` in sync with the source code.

#### Configuration Files

*   **go.mod**: Specifies the module path, the Go version, and the versions of the modules the project depends on directly.
*   **go.sum**: Records cryptographic hashes for all module dependencies, including indirect dependencies. These hashes help verify that downloaded modules haven’t been tampered with and keep builds consistent and secure. Commit both files to version control (Git).

#### Proxy Configuration (GOPROXY)

Access to official Go sources can be slow in mainland China. To speed up downloads, set the `GOPROXY` environment variable to use a proxy service based in China.

**Qiniu Cloud Proxy:**

```bash
go env -w GOPROXY=https://goproxy.cn,direct
```

**Alibaba Cloud Proxy:**

```bash
go env -w GOPROXY=https://mirrors.aliyun.com/goproxy/,direct
```

Once configured, `go get` uses the proxy server to download dependencies faster.

### Summary

For Go development today, you **no longer need** to manage a `vendor` directory unless you have special requirements for offline builds. You also **no longer need** to learn older tools such as `dep` or `glide`. The `go mod` commands are all you need to manage project dependencies.
