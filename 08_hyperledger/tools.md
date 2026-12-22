## 开发必备工具

超级账本的贡献者用 GitHub 跟踪事项和评审代码，用 Discord 实时沟通，用邮件列表做较长的讨论。本节的 Jira 和 Rocket.Chat 截图展示的是早期流程，两者均已停用。

### Linux Foundation ID

Linux Foundation ID（LF ID）用于访问 Linux 基金会的部分社区资源，个人可以免费[注册](https://identity.linuxfoundation.org/)。通过 GitHub、Discord 和邮件列表参与 Fabric 开发则不需要 LF ID。

### GitHub Issues - 任务和进度管理

![Fabric 早期的 Jira 看板](_images/jira.png)

*Fabric 早期用 Jira 跟踪任务，看板分为 To Do、In Progress、Done 三列。*

从 [Hyperledger 的 GitHub 组织页面](https://github.com/hyperledger)进入具体仓库，在 Issues 页面可以查看当前事项。登录后可以报告缺陷、提出改进建议，或申请认领已有任务。

参与者通过评论、关联合并请求（Pull Request，PR）推进事项；维护者负责分配，并用 labels、milestones、project board 等标记进度。具体约定见各仓库的贡献说明。

### GitHub - 代码仓库和 Review 管理

![GitHub 的吉祥物 Octocat](_images/github.png)

GitHub 提供开源代码托管和代码评审服务。微软于 2018 年 10 月完成对它的收购，交易金额为 75 亿美元。

早期的 Fabric、Cello、Explorer 等项目使用自建的 Gerrit 服务，2019 年下半年陆续迁移到 GitHub。

每个 PR 的页面会记录改动内容和修改历史，评审人可以逐行批注、要求修改或批准合并。

### Discord - 在线沟通

![Rocket.Chat 中的 Cello 频道](_images/rocket_chat.png)

*截图为 2019 年 2 月 Cello 团队在 Rocket.Chat 中分享 Gerrit 评审链接。社区后来把实时沟通迁到了 Discord。*

按照 [Hyperledger Chat 页面](https://chat.hyperledger.org/)的说明加入 Discord 服务器后，可以选择项目或工作组的频道，发言前先看频道规则。社区建议使用桌面或移动客户端，在浏览器中使用 Discord 是求助最多的问题来源。

### 邮件列表 - 常见渠道

各个项目和工作组都有自己的邮件列表。不确定问题该报告到哪里时，可以先在邮件列表中询问。

用户可浏览[社区邮件列表](https://lists.lfdecentralizedtrust.org/g/main/subgroups)，选择感兴趣的列表加入。例如，大中华区技术工作组使用的列表是 [twg-china](https://lists.lfdecentralizedtrust.org/g/twg-china)。

### 提问的智慧

开源社区的许多开发者利用业余时间答疑。问题集中、信息足以复现时，更容易得到回答：

* 选对渠道：到对应项目的邮件列表或频道提问，不要发与主题无关的内容；
* 先行搜索：提问前查阅技术文档、邮件列表归档和已有 Issue，避免重复提问；
* 提供上下文：包括环境信息、软件版本、操作步骤、相关日志和已经尝试过的办法，只贴一条错误信息往往无法定位问题；
* 注意礼仪：直接说明问题，并感谢他人的帮助。
