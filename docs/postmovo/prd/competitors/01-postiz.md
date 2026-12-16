# 01｜Postiz：开源排程与 Agent 发布

# 1. 定位和用户

面向创作者、独立开发者、代理商的综合社媒排程平台；有托管云与开源自部署。我们重点复用日历、渠道适配、视频素材、Temporal 发布任务和结果，而非重做整个系统。官网 [Postiz](https://postiz.com/)；[开源仓库](https://github.com/gitroomhq/postiz-app)。

# 2. 收费（Cloud）

| 计划 | 月付 | 年付总额 | 渠道 | 图片/视频AI额度 | 剪辑分钟 | Webhook |
| --- | --- | --- | --- | --- | --- | --- |
| Standard | $29 | $278 | 5 | 20/3 | 60 | 2 |
| Team | $39 | $374 | 10 | 100/10 | 120 | 10 |
| Pro | $49 | $470 | 30 | 300/30 | 300 | 30 |
| Ultimate | $99 | $950 | 100 | 500/60 | 600 | 10000 |
| 全部标示无限月发帖、API/CLI/MCP；Standard 不支持团队成员、图片生成及RSS，虽表列图片额度20但图片生成不可用，按权限为准。其余团队协作、RSS可用。7天试用。自部署无云套餐费用，但服务器、存储、各社媒开发者应用和AI自付。来源：[官方计划源码](https://github.com/gitroomhq/postiz-docs/blob/main/cloud/plans.mdx)、[官网定价](https://postiz.com/pricing)。 |  |  |  |  |  |  |

# 3. 功能拆解

- 账号：授权每个真实 profile/page/channel，按渠道计费；通过渠道集合与客户组批量选择账号。一个平台可接多个渠道。
- 内容编辑：从媒体库或上传视频/图片建立草稿，选择目标，支持跨发后按渠道调整文字与设置；同平台不同视频可建独立草稿，是否在一张复合帖子里逐账号替换视频须检查当前源码和表单。
- 日历：创建、保存草稿、安排日期时间、查看已发与待发，改期及取消；重复发布、签名、延迟、RSS自动发帖。Temporal 工作流执行是我们代码参考，不等于所有社媒提供精确到点成功。
- 核心视频平台：YouTube Shorts/普通视频（以当前渠道字段为准）、Instagram Reels、Facebook 专页、TikTok 视频；其他支持 X、LinkedIn、Threads、Pinterest、Reddit、Bluesky、Mastodon 等，宣传30+。并非所有网络支持全部视频格式。授权、视频尺寸、音乐限制需按官方API检查。
- 媒体与AI：文案生成、图视频生成、从长YouTube视频抽取短片及字幕并保存至媒体库；剪辑不等于发布，AI生成单独计额度。
- 分析和协作：查看发布后的渠道/帖子指标；团队账号协作。具体每平台分析字段需要验证。

# 4. AI/API/MCP

[官方 MCP](https://postiz.com/mcp)；用户将 MCP 接入 ChatGPT、Claude、Cursor、Codex，OAuth 后可列账号、草拟、排程、查询等；所有付费计划含公共API、CLI及Webhook。外部AI调用Postiz，Postiz排程后执行，不是Postiz主动调用Composio。

# 5. App 与参考

[Android 官方](https://play.google.com/store/apps/details?id=postiz.com.mob)，iOS 商店直链未确认；[文档](https://docs.postiz.com/)。MRR详见07。建议借鉴渠道参数表单、日历、状态、分渠道数据结构；不要首期做视频生成、复杂剪辑。实际并发多目标、重试与远端状态须源码/实测。
