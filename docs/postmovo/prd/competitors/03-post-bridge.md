# 03｜Post Bridge：批量视频、多账号、轻量排程

# 1. 定位

一人经营多个社媒账号、短视频创作者、创业者；主打从上传到排程少步骤，不主打复杂内容生产。[官网](https://www.post-bridge.com/)。

# 2. 收费

| 计划 | 月付 | 连接数 | 发布 | 自动化 |
| --- | --- | --- | --- | --- |
| Marketer | $39 | 15 | 不限月帖 | API/MCP/CLI |
| Operator | $99 | 99；额外$1/账号/月 | 不限月帖 | API/MCP/CLI、团队 |
| 7天试用，连接账号免费、发布需订阅；每一社交账号单独计数，官网表示同平台支持多个。年付折扣以结账为准。[定价帮助](https://support.post-bridge.com/account-and-billing/post-bridge-pricing-and-plans)。 |  |  |  |  |

# 3. 发布功能与限制

- 连接：OAuth 登录每一社媒账号，连接后选择真实账号。10个平台：Instagram、TikTok、YouTube、X、LinkedIn、Facebook、Pinterest、Threads、Bluesky、Google Business。
- 上传一个视频/图片，填写文案；许多平台可以共用素材但分别重写文案、标签；选择目标、指定时间、进入固定队列时段或保留草稿。批量上传多个视频并一次规划排程，减少逐条操作。
- 明确的产品限制：网页中每条帖子每个平台只选一个账号，同平台第二个账号需要复制帖子；API/Agent可跨多个账号调用。官网解释为避免相同内容被识别为垃圾信息。因此我们应参考批量任务而不是简单复制相同视频到同平台多账号。
- 日历/队列：查看计划日程、设定循环时段，草稿可在最终执行前复核。分析回收 TikTok、YouTube、Instagram、Facebook 的观看、喜欢、评论、分享等，实际字段取决于平台。
- 视频类型：核心四平台均覆盖视频；Shorts/Reels及Stories/轮播的具体选项与长度不能从网络列表直接推断，以对应发布帮助核实。其他平台不保证视频全部可用。

# 4. AI/MCP与API

官方 [排程说明](https://www.post-bridge.com/social-media-scheduler) 明确 native MCP、API、CLI均包含，外部Claude/ChatGPT可以草拟并安排一周的内容。强调使用用户提供的内容，而非必须 AI 生视频。是否强制每次确认、是否有MCP本地文件picker及私有文件上传接口、Webhook与幂等策略未实测。

# 5. App与我们

Web为主；没有查到可信官方iOS/Android商店直链，不当作不存在。高度参考批量视频、按账号收费和轻量日历。收入见07（TrustMRR）。
