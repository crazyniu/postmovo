# 02｜OpenPost：独立账号版本与本地媒体 MCP

# 1. 定位

本项目指 [openpo.st](https://openpo.st/) / [getopenpost/openpost](https://github.com/getopenpost/openpost)，不是同名 [openpost.so](http://openpost.so)，不能混用定价。开放源码、云端托管、自部署，集发布、内容管理、自动化与轻量编辑于一体。

# 2. 收费

| 计划 | 月付 | 工作区 | 每区成员 | 每区账号 | 每区月排程 |
| --- | --- | --- | --- | --- | --- |
| Solo | $29 | 1 | 1 | 10 | 500 |
| Team | $59 | 3 | 5 | 10 | 500 |
| Agency | $99 | 10 | 10 | 10 | 500 |
| 每工作区10GB媒体存储和10GB月上传，年付免两个月；14天绑卡试用。收费按工作区而非总帐号无限；三个档位均含核心功能，自部署费用另计。[定价](https://openpo.st/pricing)。 |  |  |  |  |  |

# 3. 功能与流程

- 账号连接：Settings → Workspace → Social accounts，选平台再授权真实账号；Social Sets可将同品牌多个账号组合。工作区负责成员、账号、媒体隔离；配额按区计算。
- Composer：一次选择多个独立目标时分别生成版本，可对每个账号单独调整文本和素材、预览。例：同一发布日期，YouTube A用视频A与标题A、B用视频B与标题B，分别看交付结果。实际UI同时选择同社媒账号待实测。
- 日历：立即发布或定时、可看队列及Publishing等阶段，查看目标交付结果；支持内容草稿、低队列提醒、重复发布、RSS/GitHub自动化、媒体库、素材标签、链接、统计、收件箱及图片视频编辑。
- 集成：YouTube、Instagram、Facebook、TikTok、Threads、X、LinkedIn、Pinterest、Google Business、Bluesky、Mastodon、Discord、Slack、Telegram、PeerTube等。自部署可能需要管理员先配OAuth应用；Zernio可混接部分平台。某些平台只支持有限媒体或特定连接方式，Snapchat仅既有Zernio连接的说法需跟随版本核查。PeerTube按具体频道连接并跟踪转码。

# 4. AI/API/MCP

官方 [MCP 指南](https://openpo.st/docs/mcp/mcp-guide)，远程 [https://app.openpo.st/mcp；mcp:read](https://app.openpo.st/mcp；mcp:read) 读工作区、账号、日历、媒体和结果；mcp:full 才允许建立草稿、修改、排程、发布等，所有操作受工作区权限和校验约束。 [媒体指南](https://openpo.st/docs/mcp/mcp-guide/media)：已有媒体使用media ID，公开网络文件可通过URL上传；兼容MCP Apps的客户端可打开本地文件选择器，经直接上传进入OpenPost，不需要把本地路径给远端，也不需暴露NAS。URL上传阻止访问私网地址。外部REST/CLI也支持，注意权限/签名。

# 5. App、借鉴及未测试

[快速开始](https://openpo.st/docs/guides/quickstart)、[Zernio 集成](https://openpo.st/docs/self-hosting/integrations/zernio)、[渠道集成](https://openpo.st/docs/self-hosting/integrations)、[Android APK及版本](https://github.com/getopenpost/openpost/releases)；iOS原生未确认，手机网页 [app.openpo.st](https://app.openpo.st/)。
最适合参考账号级版本、媒体ID、安全上传、第三方与原生渠道并存；定时只保留一个来源，不把自带MCP当成对外Composio客户端。
