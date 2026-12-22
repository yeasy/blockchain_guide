### Installing and Configuring Go

You can install Go with a package manager or download it from the official website. Package managers may lag behind, so download it yourself if you need the latest version.

#### 1. Download Go

Visit the [official download page](https://go.dev/dl/) and select the package for your operating system and processor architecture.

For Linux on x86-64, for example, download `go1.xx.y.linux-amd64.tar.gz`, where `1.xx.y` is the version number.

#### 2. Install Go

**Linux (Tarball):**

Set the variables below to the name of the file you downloaded and the SHA256 checksum listed on the download page. If the checksum matches, the commands remove any existing installation and extract the new archive to `/usr/local/go`.

```bash
$ GO_TARBALL=go1.xx.y.linux-amd64.tar.gz
$ GO_SHA256=<SHA256 copied from go.dev/dl>
$ printf '%s  %s\n' "$GO_SHA256" "$GO_TARBALL" | sha256sum -c - &&
    sudo rm -rf /usr/local/go &&
    sudo tar -C /usr/local -xzf "$GO_TARBALL"
```

**macOS (PKG):**
Double-click the downloaded `.pkg` file and follow the installation wizard.

**Windows (MSI):**
Double-click the downloaded `.msi` file and follow the installation wizard.

#### 3. Configure Environment Variables

If you installed Go from the tarball, add the directory containing the `go` command to your `PATH`. The PKG and MSI installers do this for you. Tools installed with `go install` go to `$HOME/go/bin` by default, so you may want to add that directory as well.

Add the following line to your shell configuration file, such as `$HOME/.bashrc`, `$HOME/.zshrc`, or `/etc/profile`:

```bash
export PATH=$PATH:/usr/local/go/bin:$HOME/go/bin
```

Save the file and reload the configuration, for example, by running `source ~/.bashrc`.

**Verify the Installation:**

Run the following command in a terminal. If it prints a version number, the installation succeeded.

```bash
$ go version
go version go1.xx.y linux/amd64
```

#### 4. Project Workspaces

Early versions of Go required all project code to live under `$GOPATH/src`. Go modules, introduced in Go 1.11, removed this restriction. You can create a project anywhere:

```bash
mkdir my-project
cd my-project
go mod init example.com/my-project
```

To add and clean up dependencies, see [Dependency Management with Go Modules](package.md). For more on installation, see the [official documentation](https://go.dev/doc/install).
