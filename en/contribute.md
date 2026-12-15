## Contributing

[Contributors](https://github.com/yeasy/blockchain_guide/graphs/contributors)

Blockchain technology and the projects that use it change rapidly. Contributions to the [open-source manuscript](https://github.com/yeasy/blockchain_guide) are welcome.

Fork the repository on GitHub. The example below uses `docker_user/blockchain_guide`. Clone your fork and set the name and email address to use for your commits.

```sh
$ git clone git@github.com:docker_user/blockchain_guide.git
$ cd blockchain_guide
$ git config user.name "yourname"
$ git config user.email "your email"
```

After editing the manuscript, commit your changes and push them to your fork.

```sh
$ # Edit the manuscript
$ git commit -am "Fix issue #1: change helo to hello"
$ git push
```

Open a pull request on GitHub.

Keep your fork up to date with the original repository. Add the upstream remote once, then fetch and rebase whenever you need to sync.

```sh
$ git remote add upstream https://github.com/yeasy/blockchain_guide
$ git fetch upstream
$ git checkout master
$ git rebase upstream/master
$ git push --force-with-lease origin master  # Only on your own fork. If in doubt, use Sync fork on GitHub.
```
