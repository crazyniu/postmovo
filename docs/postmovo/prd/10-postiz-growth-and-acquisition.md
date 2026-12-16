# 10｜Postiz 推广复盘与我们的获客方案

所属项目：[PostMovo｜多平台社媒发布 SaaS · 开源自部署、API/MCP 与完整 PRD](README.md)

# 15. Postiz 专项：早期推广获客与可复用推广策略

## 15.1 创始人做过什么（按阶段）

### 上线前与冷启动（2024 年）

- 2024 年早期曾用 SEO 内容和竞品替代页面尝试获客，创始人案例称新域名的 SEO 早期未见预期成效；没有证据表明仅 SEO 促成首轮增长。随后更依赖开源差异化以及他过去在 Novu 的开源增长经验。
- 将开源发布作为主要入口：把原本竞争密集的社媒排程产品以可自部署方式提供，GitHub README、Docker 一键部署和公开更新吸引开发者；自部署免费，卖托管服务，解决审核、运维、使用门槛等痛点。
- Reddit r/selfhosted、DEV Community、LinkedIn、少量 X：随着功能更新持续发布有实际价值的进展与技术内容，反馈驱动产品调整。第一批 Reddit 反馈要求 Docker，创始人很快补上。Awesome Selfhosted/开源替代品目录、OpenAlternative 等为用户发现和反链提供入口。
- 2024-11-20 Product Hunt 首发：发布演示视频、X/LinkedIn 介绍，利用已有社区和通讯稿曝光；创始人 2024-12-09 复盘称该轮贡献约 $1,000 MRR，并获数十份 newsletter 推荐。他还试过付费大账号转发，个人判断效果不明显。历史文章提及群组自动消息等高风险手段，不得照搬：我们只做许可式社区推广、真实互动，不群发骚扰、不操纵投票。
- 2024-11-26 创始人报告 Docker 约 26,000 次下载但仅约 $700/月；2024-12 初报告接近 14,000 GitHub Stars。Docker 下载包含重复行为，Stars 不等于付费用户；证明早期曝光高不代表商业转换高。

一手资料：[2024 Product Hunt/开源复盘](https://gitroom.com/blog/from-3k-stars-to-14k-in-3-months)、[2024-11 收入复盘](https://dev.to/nevodavid/i-am-making-700-monthly-with-my-open-source-scheduling-tool-you-can-do-it-too-33o7)、[2024-12 开源复盘](https://dev.to/nevodavid/i-built-an-open-source-social-media-scheduling-and-it-blew-up-415e)。

### 扩大付费人群（2025 年）

- 持续小版本发布、开发文档和真实用例，把社区建议变成新集成，获取更多传统排程工具未覆盖的使用群体。
- 在 2025-04 公开 MCP 功能、2025-05 上架 Product Hunt v2；但早期已有 MCP 并未立即产生爆发式收入，不应以为只开发 MCP 就能增长。
- 2025 年中识别 n8n 社媒自动化需求：推出官方 n8n 节点，改进公共 API，围绕自动化工作流让其他人制作教学视频/模板。创始人接触 Skool 自动化社区运营者，以产品使用权益和协作帮助换取真实教学/模板曝光；发展分销伙伴计划。[合作入口](https://affiliate.postiz.com/)。
- 据创始人 2025-11 复盘，自动化工作流长期跑在后台，付费用户更可能持续订阅，这才是自动化功能的商业意义。7 月到 8 月创始人自述订阅收入从约 $6.5k 到 $12.6k；不应把所有增长仅归因于 n8n。
- 随着开源目录、文章、创作者教程带来自然链接，持续建设 SEO/AI 搜索可发现性。搜索用户已具备特定需求，创始人认为留存更好，但本次未获得分渠道转化率。
- Discord 获客与客服双向：形成社区帮其他用户、问题反馈和帮助文档循环；不是只有拉新。

一手资料：[2025-11 完整经营复盘](https://dev.to/nevodavid/i-did-it-my-open-source-company-now-makes-142k-monthly-as-a-single-developer-1179)、[Product Hunt](https://www.producthunt.com/products/postiz)、[创始人 LinkedIn 分阶段复盘](https://www.linkedin.com/posts/nevo-david_mrr-journey-activity-7458738241517785088-oHl2)。

### Agent 增长阶段（2026 年）

- 2026-02 第三方用户介绍用 OpenClaw 将短视频内容制作和发布串联的流程，创始人称该 X 文章达约 700 万浏览。Postiz 已有社媒渠道和 MCP，这一外部事件推动他快速增加低摩擦的 CLI、Agent 技能、OAuth/接入文档和生态目录曝光。
- 将营销重点从单纯管理排程转成可复现的业务结果（例如若干平台同时发布、为应用持续获客、自动化重复工作），向 X、YouTube 和 AI 自动化社区展示真实演示；提供易安装的 Agent 接入及模板，让内容创作者自己教学。
- 推广形式延伸：X 文字/视频复盘、长文章、访谈、短视频 UGC、合作创作者、推荐返佣；官网持续发布具体场景的教程。部分曝光来自第三方自发内容或返佣合作，而不是单靠付费广告。创始人原话无法验证每条流量的归因，协作、付费内容均应披露。
- 优化付款路径：创始人经营的 [Nevo's Brain](https://nevo.md/pricing) 称 2026-01 在试用数不变的情况下通过付款/演示等转化改善，MRR 由约 $15k 到 $18k（自述单次案例，不能作为我们预测）。
- 收入快速增长后仍需确保渠道鉴权、任务可靠性、平台审核、服务稳定；真正商业差异在于日常工作可持续执行。

资料：[创始人产品官方介绍](https://postiz.com/about)、[2026-04 Agent 使用趋势](https://postiz.com/blog/how-ai-agents-automate-your-entire-marketing-stack-in-2026)、[创始人 $80k MRR 回顾](https://www.linkedin.com/posts/nevo-david_%F0%9D%90%92%F0%9D%90%AE%F0%9D%90%A9%F0%9D%90%9E%F0%9D%90%AB-%F0%9D%90%A1%F0%9D%90%9A%F0%9D%90%A9%F0%9D%90%A9%F0%9D%90%B2-%F0%9D%90%AD%F0%9D%90%A8-%F0%9D%90%9A%F0%9D%90%A7%F0%9D%90%A7%F0%9D%90%A8%F0%9D%90%AE%F0%9D%90%A7%F0%9D%90%9C-activity-7447700501854519297-30DA)、[2026-09 创始人长访谈，含获客策略](https://www.youtube.com/watch?v=Ul2LaZIPqMY)、[官方营销教程](https://postiz.com/blog/saas-marketing-strategy-chatgpt-astra-2-2m-arr)。

## 15.2 我们的获客执行方案（建议，尚未启动）

适用于欧美短视频创作者和独立开发者；坚持开源项目复用、官方应用上线、Paddle 网站订阅。不是要求另做复杂营销系统。

| 阶段 | 时间（相对正式上线） | 主要执行 | 验收或观察 |
| --- | --- | --- | --- |
| 基础建设 | 上线前 4–8 周 | 英文官网、公开仓库与 AGPL 合规准备、README/Docker、真实发布 demo、平台能力表、候补名单 | 所有承诺与申请通过能力一致；有可演示的核心流程；记录候补来源 |
| 开源冷启动 | 上线前 2 周至上线后 4 周 | GitHub Releases、r/selfhosted 与合规子版块、DEV 技术文章、Show HN、开源目录、Discord/反馈入口 | README 可复现；用户问题真实处理；跟踪访问、安装、注册而非只追 Stars |
| 产品发布 | 官方渠道可用后 | Product Hunt、社区许可的发布帖、创作者短视频，展示外部 Agent/MCP 或 API→授权→上传→校验→不同账号发布→Webhook 回写 | 首次授权成功率、首条发布成功率、试用/付费转化 |
| 自动化生态 | 上线后 1–3 个月 | 自有 MCP、API、n8n 模板或节点（建议优先复用）、OpenClaw/其他 Agent 集成教程、合作创作者 | 模板安装、集成来源注册；API/MCP 有效投递数及首次成功率 |
| 内容与自然搜索 | 从上线前持续 | 为每个渠道和具体问题建立英文教程及可验证 FAQ，内部互链；展示真实流程反馈 | Search Console 收录、非品牌关键词流量及注册转化 |
| 分销与付费 | 有自然转化/稳定留存后 | 推荐返佣、签约教程作者和小预算分渠道广告试验，披露合作，不购买虚假评论或群发 | CAC、激活、付费留存、退款和贡献毛利；没有正向证据不扩大预算 |

推荐的英文内容主题（需平台实际能力支撑）：Schedule YouTube Shorts and Instagram Reels together；Post different videos to multiple YouTube channels；Social media posting API；MCP for social media publishing；Schedule TikTok via API；n8n social media video scheduling；Postiz alternative（真实比较、不得冒用商标或夸大功能）。

演示素材方案：15–40 秒视频，展示同一工作区多个频道，不同视频，外部 AI 提供分平台文案，明确 OAuth 与必要用户确认，API/MCP 请求和发布状态回调；每周制作一个深度教程并拆成短视频与文章。首先使用自有测试账号的真实流程与授权内容。不要用尚未过审的 TikTok 等公开自动发布做虚假演示。

获客数据模型与监控：网站使用带 UTM 的链接、推荐来源与用户自愿反馈；记录 visitor → signup → social account connected → first valid API/MCP submission → first successful delivery → trial/paid → 30/60/90 天留存。按来源和套餐分组看转化率、费用、收入及退款；把 API/媒体/执行/支付实际成本纳入贡献毛利。尊重隐私、退订与各平台政策。

## 15.3 需要从竞品吸取的教训

- 早期应先把发布做可靠，而不是被同行总收入吸引后堆叠视频剪辑等功能；同时从开发第一天就准备真实教程、英文站和可复现 demo。
- 同平台多账号不同素材、平台要求的明确用户确认、按时准确发布、清晰失败回写，是本项目宣传可落地的四个点，不做虚假“全自动无限量”承诺。
- MCP 必须是用户可见的工作流能力，并与可靠授权、队列、文档、可复用 AI Agent 示例结合；Agent 集成带来的新增需求是机会，不是保证。
- 自部署用户和云付费用户分开衡量。开源可信度、及时响应和明确的源码/商业条款可引导用户付费购买托管便利，而不是锁定免费功能或阻碍用户迁移。
- 暂未核实 Postiz 各阶段的真实广告花费、渠道获客成本、试用转化率或完整月度净利润；不可把宣传数据当成运营预算依据。我们的营销计划与收入目标另做实际验证。
