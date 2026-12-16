# 07｜竞品研究：收入对照与核心竞品

所属项目：[PostMovo｜多平台社媒发布 SaaS · 开源自部署、API/MCP 与完整 PRD](README.md)

# 2. 竞品收益与数据可信度

所有金额 USD；MRR 是月经常性收入，不等于过去 30 天实际入账，更不等于扣除成本、退款、税费后的净利润。TrustMRR 是支付服务商 API 接入验证的第三方展示，不能保证涵盖全部收入或利润；读数有更新延迟。官网公开财务为厂商自报。缺少公开可靠值就标示未披露，不通过下载量推收入，不把历史截图当作当前值。部分产品的页面标题与动态图表存在不同步，下表优先列有明确来源的 MRR 与页面标题的 30 日金额（若冲突，则标注）。

| 产品 | MRR | 近 30 日收入 | 证据与时间 |
| --- | --- | --- | --- |
| Buffer | $2.43M | 未在所查仪表盘披露实际流水 | [官方 Metrics](https://buffer.com/metrics)；2026-12-16 查阅，ARR $29.18M、88,953 客户；其他 Open 页面因缓存显示约 $2.5M，采用 Metrics |
| Postiz | $555,102 | $607,278 | [TrustMRR](https://trustmrr.com/startup/postiz)；2026-12-15 更新，Stripe，16,245 活跃订阅，累计 $2,522,995 |
| Post Bridge | $50,848 | 约 $55,000 | [TrustMRR](https://trustmrr.com/startup/post-bridge?offer=1)；2026-12-14 更新，Stripe，1,602 活跃订阅，累计 $637,165 |
| Followr | $4,745 | $14,636 | [TrustMRR](https://trustmrr.com/startup/followr)；2026-12-16 更新，Stripe，264 活跃订阅，累计 $444,600 |
| OpenPost | 未披露 | 未披露 | [官网](https://openpo.st/)；开源与商业托管均存在 |
| Publer | 未核实 | 未核实 | [官网](https://publer.com/)；未取得可信公开月度收入 |
| Metricool | 未核实 | 未核实 | [官网](https://metricool.com/) |
| [Repurpose.io](http://Repurpose.io) | 未核实 | 未核实 | [官网](https://repurpose.io/) |
| Zernio（基础设施对标） | 未核实 | 未核实 | [官网](https://zernio.com/)；非同一种终端订阅产品 |
| [Planpo.st](http://Planpo.st)（小型 AI/MCP 对标） | 无活跃订阅（该快照） | $0 | [TrustMRR](https://trustmrr.com/startup/planpost)；2026-11-18 更新，累计 $40 |
| BulletSocial（小型视频/排程对标） | $58 | 标题 $29、正文显示 $0，不能确认 | [TrustMRR](https://trustmrr.com/startup/bulletsocial)；2026-11-11 更新，2 活跃订阅，累计 $1,002 |

样本说明：以上不是市场全体、不是市场规模测算；头部收入与低收入样本并存。当前产品方向：Zernio 是线上客户后台功能/UI 和测试参考，Postiz 是官网首页 UI 参考，Postiz、OpenPost 是源码候选；Post for Me、Ayrshare 和 Zernio 的公开接口仅作 API/托管 OAuth 对标。Post Bridge、Buffer 等是运营和排程功能参考，所有竞品功能不自动成为需求。Post for Me 营收本轮未核实，不推算。

# 3. 竞品详细档案

注：平台列表表示连接/管理覆盖，不代表每个平台支持所有媒体、自动直发、数据分析或全部账号类型；以各渠道当前权限和功能表为准。价格为官网公开档位，若按年付折算则明确注明。App 未找到官方商店地址时不编造。

## 3.0 Post for Me（托管发布 API 对标）

- [官网](https://www.postforme.dev/)｜[定价](https://www.postforme.dev/pricing)｜[开发者入口](https://www.postforme.dev/developers)｜[首条发布](https://www.postforme.dev/resources/your-first-post)｜[MCP](https://www.postforme.dev/resources/let-ai-post-for-you)。
- 核心产品是发布基础设施，而非社媒聊天软件；统一 REST API、SDK、MCP、账号授权、定时发布、媒体处理、结果回调、内容读取与互动数据。
- 官网定价截至 2026-12-16：每月 10 美元起，包含最多 1,000 次成功发布，社媒账号、项目、成员、API Key 不限；超出计划可能在下个账单周期自动升级。此为竞品政策，不是我方价格承诺。
- 官方列出的 9 大平台：TikTok、Facebook、Instagram、X、LinkedIn、Pinterest、Bluesky、Threads、YouTube；TikTok Business 为独立集成模式。各平台能力和审核细节存在差异。
- 托管凭据模式由其提供官方应用，用户浏览器完成 OAuth 后获取稳定账号 ID，再通过 API 提交内容与账号；也支持自带应用凭据。其 MCP 可本地或远程运行，使用用户 API Key 调用发布服务。
- 借鉴：开发者注册→Key→托管授权链接→目标账号 ID→提交素材与文案→异步任务和结果回调；按成功发布量计费。我们的 MVP 不开发内置大模型、不依赖 Post for Me 生产代理，不承诺每个平台所有内容类型或未获批准的转售用途；读取 feeds/分析不作为首发必需。

## 3.1 Postiz（主要开源代码基础候选）

- 官网：[postiz.com](https://postiz.com/)｜[定价](https://postiz.com/pricing)｜[开源仓库](https://github.com/gitroomhq/postiz-app)｜[文档](https://docs.postiz.com/)｜[收入](https://trustmrr.com/startup/postiz)。
- 收费：Standard $29/月（5 渠道）、Team $39（10）、Pro $49（30）、Ultimate $99（100）；年付折算 $23/$31/$39/$79 每月；7 天试用。官网宣传无限月发帖；开源版 README 对 Cloud 的限额措辞与官网不同，以实际套餐为准。自部署的基础设施和各平台 API 自付。
- 支持平台：官网确认 X、LinkedIn、Instagram、Facebook、TikTok、YouTube、Threads、Pinterest、Reddit、Bluesky、Mastodon 等，宣传 30+ 网络；完整当前版本要以源码渠道注册表和文档为准。
- 功能：多渠道定时、日/周/月日历、草稿、跨发时分渠道改写、渠道组合 Sets、客户分组、签名、重复发布、RSS 与自动化、媒体库、视频/图片生成、AI 剪辑分钟、数据分析、团队协作。
- 多账号：社交渠道按连接计数；客户组/发布集合用于批量选账号，不应把平台当成唯一账号。适合复用发布设置和任务模型。
- AI/MCP：托管 MCP、CLI、公共 API、Webhook 在公开套餐内；Agent 创建草稿、排程、查询，用户可以在日历审阅；内置 AI 文案/内容生成。注意其 MCP 是供外部 AI 调用，不等于它在定时任务中自动调用外部 Composio。
- App：官方 Google Play [Postiz: Agentic Scheduler](https://play.google.com/store/apps/details?id=postiz.com.mob)，支持复核、跨发、手机相册；[条款](https://postiz.com/terms-of-service)也提及 iOS，但本次未核实官方 iOS 商店直链；不将第三方 Postio 客户端当作官方 App。
- 借鉴：渠道注册/策略、Postiz Temporal 定时机制、媒体与状态、Agent API、日历。避免复制不必要的 AI 生视频或剪辑功能。

## 3.2 OpenPost（源码候选，尚未选定）

- 官网：[openpo.st](https://openpo.st/)｜[定价](https://openpo.st/pricing)｜[源码](https://github.com/getopenpost/openpost)｜[更新](https://github.com/getopenpost/openpost/releases)。
- 收费：Solo $29、Team $59、Agency $99/月；分别 1/3/10 工作区，每工作区 10 社交账号、500 排程/月、10GB 媒体存储及 10GB 月上传；每工作区 1/5/10 人。14 天绑卡试用，年付省两个月；Paddle 作为 MoR。自部署软件无额外软件订阅费，基础设施/API 自付。
- 支持：YouTube、TikTok、Instagram、Facebook、X、Threads、LinkedIn、Pinterest、Google Business、Bluesky、Mastodon、Discord、Slack、Telegram、PeerTube、Pixelfed、Lemmy、PieFed 等；Snapchat 仅既有 Zernio 连接；WhatsApp Business 侧重消息，不计入一般发布；dev/null 用于测试。见 [集成清单](https://openpo.st/docs/self-hosting/integrations)。
- 功能：账号组 Social Sets、按账号编辑与预览、日历与队列、低队列提醒、媒体库与标签、自动转发、RSS/GitHub 工作流、AI 写作、统计与收件箱，图片/视频编辑/录制及链接管理。多数编辑器和收件箱本项目不做。
- 多账号：在工作区单独连接账号、组合 Social Sets。支持原生应用与 Zernio 混接，Zernio 配置是工作区 profile 与平台开关，可参考 [配置 API](https://openpo.st/docs/api-reference/accounts/configure-zernio)。不是证明可以无约束配置多个 Zernio key；我们测试层按显式连接和目标核对。
- AI/MCP：支持 AI 写作、API/SDK/CLI/MCP/n8n 外部调用草稿、排程、查询结果。Zernio 集成参考 [文档](https://openpo.st/docs/self-hosting/integrations/zernio)：到点上传素材后发布；其文档比 2026-12-14 v9.15.0 发布说明的媒体能力表更保守，开发前按固定源码版本核验，不根据旧表断言当前 Reels 等能力。
- App：Android APK 在 [GitHub Releases](https://github.com/getopenpost/openpost/releases)（选择含 mobile 资产的发行版，文件 openpost-app-android.apk），支持自部署 server 配对；iOS 暂无原生发行，可用 [手机网页](https://app.openpo.st/)；[安装说明](https://openpo.st/docs/guides/mobile-app)。
- 借鉴：第三方托管发布集成与直连并存、官方目标 ID、到点上传、投递结果排错、工作区与明确限制。不开两套排程服务。

## 3.3 Post Bridge（最接近简洁视频 SaaS）

- [官网](https://www.post-bridge.com/)｜[定价](https://www.post-bridge.com/pricing)｜[收入](https://trustmrr.com/startup/post-bridge?offer=1)。
- Marketer $39/月：15 个连接；Operator $99/月：99 个连接，之后每账号 $1，支持邀请团队；两档均宣传不限帖子，7 天试用；年付优惠两个月。
- 10 平台：X、Instagram、LinkedIn、Facebook、TikTok、YouTube、Bluesky、Threads、Pinterest、Google Business。
- 功能：一键跨发、分渠道内容、定时和队列、批量视频排程、轮播、内容管理、分析 beta、API、MCP Agent Connect；主要面向一人运营而非复杂团队。
- 多账号：定价明确支持 multiple accounts per platform，以社媒账号数量计费；同平台无需新增产品登录账号。
- AI/MCP：套餐包含 MCP 及 API，官网宣传从外部 Agent 发布；不能仅凭宣传推定所有 Agent 能直接上传本地视频或自动审批。应参考其批量视频和简化流程。
- App：未查到可靠官方 iOS/Android 商店入口；[官网 Web](https://www.post-bridge.com/)作为核实入口。

## 3.4 Buffer（成熟市场和移动端参考）

- [官网](https://buffer.com/)｜[定价](https://buffer.com/pricing)｜[公开收益](https://buffer.com/metrics)｜[功能说明](https://support.buffer.com/en-us/articles/buffer-pricing-and-features-6pJrOPuzIt)。
- Free 3 渠道/每渠道同时排队 10 条，可发布后补充；Essentials $6/月/单渠道，年付折 $5；Team $12/月/单渠道，年付折 $10。账号多时分阶梯降低单价。付费排队上限 5,000/渠道，另有每日发布限制，X 验证 100/日、未验证 50/日，YouTube 等另有规则；并非真正无限 API 调用。[排队规则](https://support.buffer.com/en-us/articles/how-many-posts-can-i-schedule-in-advance-Kmy2IEecqm)｜[日限额](https://support.buffer.com/en-us/articles/daily-posting-limits-kJ0JtpsdvD)。
- 支持：Facebook Pages、Instagram 专业账号、X、LinkedIn、Pinterest、Google Business、YouTube Shorts、Threads、TikTok、Mastodon、Bluesky、Substack（具体能力不同）。[渠道表](https://support.buffer.com/en-us/articles/supported-channels-LM3P7Y4zsp)。
- 功能：日历/队列、想法库、草稿、预览、标签、AI Assistant、基础/高级分析、社区互动、素材和内容复用、付费首评、Team 审批和成员权限。
- 多账号：每个 profile/channel 单独连接、独立队列，以 channel 数付费；AI 通过明确渠道 ID 选择，不必共用账号。
- AI/MCP：[官方 MCP](https://buffer.com/mcp)，远程地址 [https://mcp.buffer.com/mcp；OAuth](https://mcp.buffer.com/mcp%EF%BC%9BOAuth) 授权为主，跨 12 渠道，可创建草稿、排程、改期、查看队列、想法和统计；外部 AI 提交给 Buffer 队列，Buffer 到点执行。[开发文档](https://developers.buffer.com/guides/integrations/mcp.html)。
- App：iOS/Android 均有；[官方安装帮助](https://support.buffer.com/en-us/articles/getting-started-with-buffers-mobile-app-PUyYrVDE4U)，[Google Play](https://play.google.com/store/apps/details?id=org.buffer.android)。iOS 通过官方帮助所述 App Store 搜索 Buffer，本次未确认直链。
