## Contributing Code

Each Hyperledger subproject provides extensive guides and documentation on developing and submitting code. You can usually find them in the repository’s `docs` directory. All projects use GitHub for source control and integration testing.

This section uses Fabric to illustrate the contribution process.

### Setting Up the Development Environment

Linux (such as Ubuntu 18.04+) or macOS is recommended for developing Hyperledger projects.

Each project lists its dependencies in its documentation. Fabric developers need to install the following:

* Git to retrieve code from repositories and manage versions.
* Hub, a Git-based tool developed by GitHub. You can use it in place of Git to simplify common operations on GitHub repositories.
* Go (use the version specified in the target branch’s `go.mod` file). Visit [go.dev](https://go.dev) to install it. Modern versions of Go use Go Modules to manage dependencies, so you do not need to configure GOPATH.
* Docker 24+ to run containers. On macOS, [Docker Desktop](https://www.docker.com/products/docker-desktop) is recommended.

If you have not configured your Git identity, run the following commands inside the project repository after cloning it. They set your name and email address for that repository.

```bash
$ git config user.name "Your name"
$ git config user.email "Your-addr@some-email-server"
```

Install hub to simplify interactions with GitHub repositories.

Linux users can [download `hub`](https://github.com/mislav/hub/releases) directly. The repository has moved to the mislav account and is now in maintenance mode. For new projects, use the official [GitHub CLI](https://cli.github.com/) instead.

On macOS, you can install hub with Homebrew:

```bash
$ brew install hub
```

### Getting the Code

If you do not have a Linux Foundation (LF) ID, you can [register for a free LF ID](https://identity.linuxfoundation.org).

Sign in to your GitHub account. For SSH access, add your public key to the account. For HTTPS, use a supported credential manager or a personal access token.

Enable two-factor authentication (2FA), then request to join the community organization on [Hyperledger’s GitHub page](https://github.com/hyperledger).

The first time you download a project, clone the official repository, then fork it to your account:

```sh
$ hub clone https://github.com/hyperledger/<PROJECT>.git
$ cd <PROJECT>
$ hub fork --remote-name=origin
$ git branch main --set-upstream-to origin/main
```

The project now has two remotes:

* `origin` points to your fork. The local main branch tracks the main branch on this remote.
* `upstream` points to the official repository, which you can use to pull in updates later.

### Building and Testing

You can use the Makefile for most build and installation tasks. See the project source for details.

The following are common tasks in Fabric.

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

This command automatically builds executables including orderer, peer, configtxgen, configtxlator, cryptogen, discover, and idemixgen.

You can also build an individual executable by specifying its name. Note that `make peer` builds only the local executable. If you also need the corresponding Docker image, use `make peer-docker`:

```sh
$ make peer
```

*Note: An unstable network connection can cause errors. If this happens, run `make clean` and try again.*

#### Building Docker Images

Run the following command:

```sh
$ make docker
```

#### Running All Checks and Tests

Run the following command:

```sh
$ make checks
```

#### Running Unit Tests

Run the following command:

```sh
$ make unit-test
```

To run a specific unit test, use a command like this:

```sh
$ go test -v -run=TestGetFoo
```

### Submitting Code

Look for unassigned tasks on the project’s Issues page. Claim a task if the repository allows it, or ask a maintainer to assign it to you. Anyone can open a new issue. For larger features, first write a request for comments (RFC) describing the design. See [Fabric RFCs](https://github.com/hyperledger/fabric-rfcs) for examples.

A typical project board tracks an issue from `TODO` through `In Progress` and `In Review` to `Done`. Follow the repository’s conventions for updating these states.

To work on an issue such as FAB-XXX, create a branch named FAB-XXX in your local clone:

```sh
$ git checkout -b FAB-XXX
```

Implement the change, then run the syntax and formatting checks, tests, and any other required checks. Make sure they all pass.

Commit the code to your local repository:

```sh
$ git commit -a -s
```

Git automatically opens an editor for you to enter a commit message. The usual format is as follows:

```bash
[FAB-XXX] Quick brief on the change

This pathset fixes a duplication msg bug in gossip protocol.

A more detailed description can be here, with several paragraphs and
sentences, including issue to fix, why to fix, what is done in the
patchset and potential remaining issues...
```

The commit message should clearly describe the problem, why the change is necessary, the main changes, and any remaining issues. Limit the first line to 50 characters and each line of the body to 72 characters.

Push the branch to your GitHub fork. For example:

```bash
$ git push --set-upstream origin FAB-XXX
```

Create a pull request (PR). For example:

```bash
$ hub pull-request [-b upstream:main] [-r <REVIEWERS> ]
```

### Code Review

After submitting the pull request, visit the project’s GitHub page to view it. Each new pull request automatically triggers continuous integration (CI) tests. Once all tests pass, you can invite the project maintainers to review the changes. To draw attention to the PR, link it from the corresponding GitHub issue and post it in the project’s channel on Hyperledger Discord.

If reviewers approve the changes, the PR will be merged into the main branch. Otherwise, revise the code to address their feedback. Follow the same submission process, except use the `-a --amend` options when committing:

```sh
$ git commit -a --amend
```

This command revises the previous commit.

To make reviews easier, keep each patch set small, ideally no more than 5 files and 200 lines. Give it a clear purpose and keep it within the scope of the corresponding GitHub issue.

After the patch is merged, switch back to your local main branch before updating it and deleting the feature branch.

```bash
$ git fetch upstream main && git rebase FETCH_HEAD
$ git push -d origin FAB-XXX
$ git branch -d FAB-XXX
```

### Complete Workflow

![Code submission workflow](_images/patchset-lifecycle.svg)

*Start at the upper left. Claim an issue, clone and fork the repository, create a branch, and commit the change. Open a pull request from your fork. The loop shows how to revise the patch until reviewers approve it for merging.*

The diagram uses the older branch name `master`. The commands above use `main`. Follow the default branch of the repository you are working in.

Use `git commit -a --amend` to revise the latest commit. Before updating your own pull request branch with `git push -f`, inspect the commit history with `git log` and make sure the update will not overwrite another contributor’s changes.
