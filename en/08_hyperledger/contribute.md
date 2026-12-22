## Contributing Code

Each Hyperledger project provides guidelines for developing and submitting code, usually in the repository’s `docs` directory or in a `CONTRIBUTING.md` file at its root. This section uses Fabric’s main branch to illustrate the process. See the [Fabric contribution guide](https://hyperledger-fabric.readthedocs.io/en/latest/CONTRIBUTING.html) for details.

### Setting Up the Development Environment

Linux or macOS is recommended for development. Windows users can work in a Linux distribution under WSL2.

Each project lists its dependencies in its documentation. Fabric developers need to install the following:

* Git to retrieve code and manage versions.
* [GitHub CLI](https://cli.github.com/) (`gh`) to fork repositories and create pull requests from the command line. The older `hub` tool is no longer actively maintained.
* Go, in the version specified by the target branch’s `go.mod` file. Install it from [go.dev](https://go.dev). Go Modules manages dependencies, so you do not need to configure GOPATH.
* Docker to build images and run some of the tests. On macOS, you can install [Docker Desktop](https://www.docker.com/products/docker-desktop).
* Make, a C compiler, and jq for building and testing.

If you are using Git for the first time, set the name and email address for your commits:

```bash
$ git config --global user.name "Your name"
$ git config --global user.email "Your-addr@some-email-server"
```

### Getting the Code

Create a GitHub account, sign in with `gh auth login`, and follow the prompts to set up SSH or HTTPS credentials. External contributors submit pull requests from their own forks and do not need to join the Hyperledger organization on GitHub.

Run the following commands to fork the official repository to your account and clone it:

```sh
$ gh repo fork hyperledger/<PROJECT> --clone
$ cd <PROJECT>
```

The local repository now has two remotes:

* `origin` points to your fork. Push your changes here.
* `upstream` points to the official repository. Pull updates from it.

### Building and Testing

The Makefile at the root of the repository defines the build and test tasks. The following targets are common in Fabric.

#### Generating Command Documentation

Run the following command:

```sh
$ make help-docs
```

#### Installing Go Tools

Run the following command:

```sh
$ make gotools
```

#### Checking Syntax and Formatting

Run the following command:

```sh
$ make linter
```

#### Building Binaries

Run the following command:

```sh
$ make native
```

This command builds executables including orderer, peer, configtxgen, configtxlator, cryptogen, discover, ledgerutil, and osnadmin in the `build/bin` directory.

You can also build an individual executable by name. `make peer` builds only the local executable. To build the corresponding Docker image, use `make peer-docker`:

```sh
$ make peer
```

#### Building Docker Images

Run the following command:

```sh
$ make docker
```

#### Running All Checks and Tests

The basic checks cover license headers, trailing spaces, code style, and command documentation:

```sh
$ make basic-checks
```

Integration tests take longer. They require Docker and first build the images they need:

```sh
$ make integration-test
```

#### Running Unit Tests

Run the following command:

```sh
$ make unit-test
```

To run a single test, change to its package directory and use a command like this:

```sh
$ go test -v -run=TestGetFoo
```

### Submitting Code

Look for unassigned tasks in the project’s GitHub issues. Leave a comment or say on Discord that you would like to work on one, and a maintainer will assign it to you. You can also open your own issue. For larger features, first write a request for comments (RFC) describing the design. See the [Fabric RFC repository](https://github.com/hyperledger/fabric-rfcs) for examples.

To work on issue 1234, for example, first create a branch:

```sh
$ git switch -c issue-1234
```

Write the code and its tests, then run the checks and unit tests described above. Once they all pass, commit the changes to your local repository:

```sh
$ git add <FILES>
$ git commit -s
```

The `-s` option adds a `Signed-off-by` line to the end of the commit message. It indicates that you accept the [Developer Certificate of Origin](https://github.com/hyperledger/fabric/blob/main/docs/source/DCO1.1.txt) (DCO). Fabric requires this line on every commit.

Git then opens an editor for the commit message. For example:

```text
Fix duplicate messages in gossip

This change fixes a bug that sends duplicate messages in the
gossip protocol.

Explain what the problem is, why the change is needed, what it
does, and any remaining issues.

Resolves #1234
```

Keep the title to 55 characters or fewer and leave a blank line after it. In the body, describe the problem, the reason for the change, what changed, and any remaining issues. If you include `Resolves #1234`, GitHub closes the issue automatically when the pull request is merged.

Push the branch to your fork, then create a pull request (PR):

```bash
$ git push --set-upstream origin issue-1234
$ gh pr create --base main
```

### Code Review

Creating a PR automatically triggers continuous integration (CI) tests and notifies the maintainers. If you do not hear back for some time, comment on the PR or post a reminder in the project’s channel on Hyperledger Discord.

To address review comments, amend the original commit and update the PR:

```sh
$ git add <FILES>
$ git commit --amend
$ git push --force-with-lease
```

With `--force-with-lease`, Git refuses to overwrite the remote branch if it contains new commits that your local repository does not know about.

Limit each PR to one clearly defined problem and, if possible, fewer than 200 to 300 lines of changes. Maintainers are likely to ask you to split a PR of more than 300 lines.

After the PR is merged, update your local main branch and delete the branch you no longer need:

```bash
$ git switch main
$ git pull --ff-only upstream main
$ git push origin main
$ git push -d origin issue-1234
$ git branch -D issue-1234
```

If the PR was squash-merged, Git considers the local branch unmerged and `git branch -d` refuses to delete it, so this example uses `-D`. Confirm that the PR has been merged before you run it.

### Complete Workflow

![Code submission workflow: claim a task, create a branch, run checks, commit, and open a PR. A PR that is not approved is amended and reviewed again; an approved PR is merged.](_images/patchset-lifecycle.svg)

The diagram summarizes the process from claiming a task to merging the code. Fork and clone the repository, create a branch, commit the change, and open a PR. Then revise it in response to review comments until it is merged.
