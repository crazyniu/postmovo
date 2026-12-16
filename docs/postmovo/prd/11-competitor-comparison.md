# 11｜竞品功能与收费深度对比（13 款独立档案）

调查日期：2026-12-16。范围：欧美视频跨平台发布 SaaS，包含上一轮列出的 12 款及 OpenPost 开源候选。与原 07/08 收入及供应商章节互补，不替换旧记录。本章下每个竞品单独建档，便于独立阅读。

# 横向价格对比

对照时分别记账号数、工作区数、按目标投递数和媒体额度；不要当作等价套餐。渠道逐一注明账号类型、是否能发视频、是否支持定时及需要的审核；仅能授权不记为可发布。App 注明原生商店链接、Web/PWA 或未核实。收入资料见 07/09：MRR、滚动 30 日、自然月分列并带日期，未披露不估算。竞品快照不是 PostMovo 的产品承诺。

金额为 USD，除明确列 EUR 外；月付和年付折算分开；不含税、额外账号及 AI 费用。来源与细节见各档案。

| 产品 | 起始付费 | 账号计费单位 | 发布/队列 | 官方 MCP |
| --- | --- | --- | --- | --- |
| Post for Me（API 对标） | $10/月 | 不限社媒账号 | 1,000 次成功发布/月 | 有 |
| Postiz | $29/月 | 5渠道 | 不限月发帖；平台政策仍限 | 全付费档 |
| OpenPost ([openpo.st](http://openpo.st)) | $29/月 | 1工作区10账号 | 每区500排程/月、10GB上传 | 含；本地上传特定客户端 |
| Post Bridge | $39/月 | 15账号 | 不限月帖；网页单帖每平台1账号 | 付费均含 |
| Followr | $12/月 | 2 Company/Social Set | AI配额，月发布上限未核实 | 官方确认，具体档位待核实 |
| Blotato | $29/月 | 5账号 | 200在队；TikTok额外限制 | 付费均含 |
| Buffer | $6/月/渠道；免费3 | 每账号；阶梯价 | 免费10在队/渠道；付费有使用边界 | 免费也含 |
| [Repurpose.io](http://Repurpose.io) | $35/月 | 每平台3账号 | 1000条/月；来源驱动 | 未核实有官方MCP |
| Metricool | €16/月起（官网年付展示） | Brand内每平台1账号 | 免费20/月；付费公平使用 | 免费也含 |
| Publer | $5/月起 | 1账号；每10个第10个免费 | 付费不限排程；每日限制 | Business $10起 |
| Hootsuite | $69/人/月（年付） | 5账号+席位 | 无限排程宣传；平台限制 | 全档 |
| SocialBee | $29/月 | 5账号 | 类别队列、循环；平台限额 | 未核实 |
| Later | $25/月或年付$18.75/月 | 1组，每平台1账号 | 30条/账号/月 | 未核实 |
| Vista Social | $99/月 | 15账号、2用户 | 公平使用/平台配额需核实 | 全付费档 |

# 关键能力对比

“未核实”不等于不支持；产品支持某平台不保证对应的所有视频类型、自动直发、账号类型或移动端都支持。

| 产品 | 多同类账号 | 不同视频与文案 | AI定位 | 特色 |
| --- | --- | --- | --- | --- |
| Post for Me | 稳定社媒账号 ID | 独立 API 投递与平台选项；细节按文档 | 外部 Agent 调用 MCP | 托管 OAuth、统一 API、SDK、Webhook、按量收费 |
| Postiz | 按渠道 | 按渠道版本（素材细节验源码） | 内置Copilot+外部Agent | 开源、API、Temporal流程 |
| OpenPost | 按账号/工作区 | 官方明确账号级素材与文本 | 内置写作+MCP | 本地文件选择、读写scope、结果 |
| Post Bridge | 支持；网页单帖每平台1个 | 独立帖子/批量视频 | 外部Agent | 简洁排程、批量、每平台文案 |
| Followr | Company分组；同类账号受组规则 | 分组与编辑 | 生成、日历、对话 | 品牌/白标 |
| Blotato | 按连接 | 独立发布目标 | Agent+内容生成 | 视频生成、Webhook/自动化与DM |
| Buffer | 按账号 | 按渠道调整 | AI写作+外部Agent | 队列/审批/移动 |
| [Repurpose.io](http://Repurpose.io) | 每平台独立账号 | 按来源→目标工作流 | 非核心 | 自动搬运、备份 |
| Metricool | 每品牌每平台1 | 独立品牌或独立任务 | AI写作+MCP | 分析、广告报表 |
| Publer | 按账号/群组 | 按网络自定义，账号差异需确认 | AI写作+MCP | 批量导入、回收 |
| Hootsuite | 按账号/席位 | 按网络定制 | Wisdom+MCP | 企业审核、监听 |
| SocialBee | 按账号/工作区 | 每profile改文案与素材 | Copilot/生成 | 内容分类/循环 |
| Later | 每组每平台1 | Customize Posts 或独立复制 | 文案/内容建议 | 视觉日历、Link in Bio |
| Vista Social | 按profile/分组 | 网络级自定义 | Ask Vista+MCP | 审批、评论私信自动化 |

# 对本项目的意义（建议，不是新增需求）

- 客户后台功能/UI 参考 Zernio，官网首页 UI 参考 Postiz，Postiz 与 OpenPost 是源码候选；Post for Me（[官网](https://www.postforme.dev/)｜[价格](https://www.postforme.dev/pricing)｜[开发者接口](https://www.postforme.dev/developers)）为 API/MCP 能力对标。保留全部独立档案；不照搬剪辑、生视频等非核心功能。
- 外部 MCP 参考 OpenPost 的文件上传与权限分离、各平台参数及必要用户确认；不开发 AI 对话、AI 写作或内置 Agent。MCP 服务端不等于主动调用第三方 MCP。
- PostMovo 采用账号订阅，付费普通渠道不设固定月发帖上限；X 包含在付费订阅中但有独立月度成本额度。Docker 后做；自带应用由用户承担平台费，PostMovo API Key 走同一托管规则。首发试跑参数见 05，不把竞品价当作我们的承诺。
- 目标为同平台多个账号发送不同视频，独立任务状态、目标ID、素材、标题/描述、时区、取消、幂等与远端链接；其他竞品在这些方面未证实的点不能当作已支持。
- 官方应用自主申请；Composio与Zernio仅用于测试；不把竞品功能自动提升为产品需求。未进行真实付费、登录、授权或实发验证；所有调查是公开资料，价格结账可能变化。

## X 的计费对标（公开资料，2026-12-16）

- [Postiz](https://postiz.com/pricing)：X 占普通渠道名额；公开付费方案未列 X 按次加购或专属月限。[自部署](https://github.com/gitroomhq/postiz-docs/blob/main/self-host/providers/x-twitter.mdx)使用自有 X 应用。
- [OpenPost](https://openpo.st/docs/self-hosting/settings-reference#social-networks)：公开配置含 Hosted X 月成本预算，普通与带链接请求费用分别估算；配置默认值不是我们定价。
- [Zernio](https://docs.zernio.com/pricing)：X 实际调用原价转收；普通账号前 2 个免费，3–10 每个 6 美元，11–100 增量每个 3 美元。其免费额度不等同于我们的限时试用。
- [Post Bridge](https://support.post-bridge.com/account-and-billing/post-bridge-pricing-and-plans)：普通发帖含在套餐；X 含链接帖加购为每 30 天 40 条、10 美元。
- [Metricool](https://help.metricool.com/x-twitter-access-in-metricool-2bt66) 和 [Vista Social](https://support.vistasocial.com/hc/en-us/articles/46160002160923-X-Twitter-Integration-Changes-March-1-2026)：X 按连接账号另收费。PostMovo 不采用加购或按次转收。

# 独立竞品档案

下方子页面按产品划分。

[01｜Postiz：开源排程与 Agent 发布](competitors/01-postiz.md)

[02｜OpenPost：独立账号版本与本地媒体 MCP](competitors/02-openpost.md)

[03｜Post Bridge：批量视频、多账号、轻量排程](competitors/03-post-bridge.md)

[04｜Followr：AI 内容、品牌分组与白标](competitors/04-followr.md)

[05｜Blotato：Agent 优先、内容生成与发布 API](competitors/05-blotato.md)

[06｜Buffer：按频道算费、队列与成熟移动端](competitors/06-buffer.md)

[07｜[Repurpose.io](http://Repurpose.io)：来源到目标的自动视频分发](competitors/07-repurpose-io.md)

[08｜Metricool：品牌空间、计划日历及分析](competitors/08-metricool.md)

[09｜Publer：灵活计费、批量导入和内容复用](competitors/09-publer.md)

[10｜Hootsuite：企业级运营、审批及社交监听](competitors/10-hootsuite.md)

[11｜SocialBee：分类队列与长效内容循环](competitors/11-socialbee.md)

[12｜Later：视觉排程、Social Sets 与链接页](competitors/12-later.md)

[13｜Vista Social：AI 工作台、MCP 与团队管理](competitors/13-vista-social.md)
