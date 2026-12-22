## 参与贡献

本书源码托管在 [GitHub](https://github.com/yeasy/blockchain_guide) 上，欢迎参与维护。贡献者名单见[统计页面](https://github.com/yeasy/blockchain_guide/graphs/contributors)。

首先，在 GitHub 上将本项目 `fork` 到自己的账号下，如 `your_name/blockchain_guide`，然后 `clone` 到本地，并设置用户信息。

```sh
$ git clone git@github.com:your_name/blockchain_guide.git
$ cd blockchain_guide
$ git config user.name "yourname"
$ git config user.email "your email"
```

更新内容后提交，并推送到自己的仓库。

```sh
$ # 修改书稿
$ git commit -am "Fix issue #1: change helo to hello"
$ git push
```

最后，在 GitHub 网站上提交 pull request 即可。

建议定期将上游仓库的更新同步到自己的仓库。`git remote add` 只需执行一次。

```sh
$ git remote add upstream https://github.com/yeasy/blockchain_guide
$ git fetch upstream
$ git checkout master
$ git rebase upstream/master
$ git push --force-with-lease origin master  # 仅用于你自己的 fork；不确定时优先使用 GitHub 的 Sync fork
```
