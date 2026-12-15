### Installing and Configuring Go

You can install Go with a package manager or download it yourself. To get the latest version, download the installer from the official Go website.

#### 1. Download the Installer

Visit the official Go download page at [https://go.dev/dl/](https://go.dev/dl/) and select the package for your operating system (Linux, macOS, or Windows).

For Linux, download the latest `tar.gz` archive. The filename typically looks like `go1.xx.y.linux-amd64.tar.gz`. Check the official download page for the latest version number.

#### 2. Install Go

**Linux (Tarball):**

Remove any existing installation and extract the new archive to `/usr/local/go`. First, set the variables below to the name of the Linux tarball you downloaded and the SHA256 checksum listed on the Go download page.

```bash
$ GO_TARBALL=go1.xx.y.linux-amd64.tar.gz
$ GO_SHA256=<SHA256 copied from go.dev/dl>
$ test -f "$GO_TARBALL"
$ printf '%s  %s\n' "$GO_SHA256" "$GO_TARBALL" | sha256sum -c -
$ sudo rm -rf /usr/local/go
$ sudo tar -C /usr/local -xzf "$GO_TARBALL"
```

**macOS (PKG):**
Double-click the downloaded `.pkg` file and follow the installation wizard.

**Windows (MSI):**
Double-click the downloaded `.msi` file and follow the installation wizard.

#### 3. Configure Environment Variables

Add the directory containing the Go binaries to your system’s `PATH` environment variable so you can run the `go` command directly from the terminal.

Add the following line to your shell configuration file, such as `$HOME/.bashrc`, `$HOME/.zshrc`, or `/etc/profile`.

```bash
export PATH=$PATH:/usr/local/go/bin
```

Save the file and reload the configuration, for example, by running `source ~/.bashrc`.

**Verify the Installation:**

Run the following command in a terminal. If it displays a version number, the installation succeeded. The output should look like this:

```bash
$ go version
go version go1.xx.y linux/amd64
```

#### 4. Project Workspaces

Earlier versions of Go required you to set the `GOPATH` environment variable and place all project code under `$GOPATH/src`.

**Go 1.11 introduced Go modules, eliminating this requirement.**

The recommended practice is now to use **Go modules** to manage dependencies. You can create a Go project **anywhere** in the file system.

To create a project, run:

```bash
mkdir my-project
cd my-project
go mod init example.com/my-project
```

This simplifies setup and helps prevent version conflicts.

For more installation details, see the official documentation at [https://go.dev/doc/install](https://go.dev/doc/install).
