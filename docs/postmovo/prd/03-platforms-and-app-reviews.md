# 03｜支持平台与官方应用申请

所属项目：[PostMovo｜多平台社媒发布 SaaS · 开源自部署、API/MCP 与完整 PRD](README.md)

# 7. 上线平台功能与官方应用申请

| 平台 | 上线前需具备的能力 | 逐渠道选项/约束 |
| --- | --- | --- |
| YouTube Shorts | OAuth、核验 channel ID、可恢复上传、查询视频/处理/链接 | 标题、说明、tags、类别、公开/不公开/私密、儿童内容及其他必要披露；Shorts 由平台根据当前规则分类，不伪造专门 Shorts 接口 |
| Instagram Reels | Meta 审核/高级访问（依实际权限要求）、专业账号，媒体容器创建→处理完成→发布→结果查询 | caption、hashtags、封面（若支持）、分享至 feed 等能力动态显示；不支持个人账号自动发布时明确告知 |
| Facebook 专页 | Meta 应用、授权用户实际管理专页、专页 token/ID、视频或 Reels 上传及状态查询 | 标题/说明/隐私与适用选项；仅对明确 Page 发布，不宣称能发个人 Timeline |
| TikTok | 自建应用 + Content Posting API、video.publish、Direct Post 审核、creator info 查询、状态回写 | 用户手选可用可见性、评论/Duet/Stitch、商业披露、视频时长限制、明确同意；平台允许范围内定时，不通过草稿上传假装自动发 |
| Threads（P1） | 专属应用与内容发布权限 | 文本/视频/图片能力按实际上线权限，独立账号 |
| LinkedIn（P1） | OAuth、个人及企业主页发布权限、视频/图片上传 | 个人与企业分别选目标，企业需有效 Page 角色；[Posts API](https://learn.microsoft.com/en-us/linkedin/marketing/community-management/shares/posts-api) |
| Pinterest（P1） | approved app、OAuth、目标板块 ID、媒体上传 | 图片 Pin/视频 Pin、标题、描述、链接、封面；[Pins](https://developers.pinterest.com/docs/work-with-organic-content-and-users/create-boards-and-pins/) |
| Bluesky（P1） | AT Protocol 授权机制及视频上传验证 | 文本、图片、视频按当前能力；不得收集用户主密码，[官方开发文档](https://docs.bsky.app/) |
| X（P1 条件开放） | 自有付费 API 应用、发布权限、用量硬上限 | 文本、图片、视频、链接；只限付费用户，计入普通账号名额，不开加购、不单独收费；按订阅共享月度 X 成本额度，耗尽只暂停 X |
| Snapchat（P2，提前申请） | Public Profile API 合作伙伴/权限批准、用户 OAuth | Spotlight、Stories；限定公开资料账号，实际批准前禁用；[官方 API](https://developers.snap.com/api/marketing-api/Public-Profile-API/Introduction) |
| Reddit（P2，批准后开放） | 官方商业 API 授权、适用社区规则、flair/目标校验 | 文本、链接、图片；原生视频能力以自身批准和实测为准，禁止批量社区刷屏；[官方条款](https://redditinc.com/policies/data-api-terms) |
| Google Business Profile（P2） | Google OAuth、API 访问审批、已验证商家地点及角色 | 更新、活动、优惠、照片；视频能力不承诺，按 [Local Posts](https://developers.google.com/my-business/content/posts-data) 实测 |
| Telegram（P2） | 自有 Bot、用户授权安装到目标频道/群、可发布权限 | 文本、图片、视频、相册；只发明确授权频道，不做私信群发；[Bot API](https://core.telegram.org/bots/api) |
| Discord（P2） | Bot OAuth/明确安装或用户授权 Webhook、目标频道权限 | 频道公告、文字、链接、附件；非私信或社群自动运营；[开发文档](https://discord.com/developers/docs/intro) |
| Mastodon（P2） | 逐实例 OAuth、实例 URL 安全校验、媒体上传 | 文字、图片、视频、可见性依实例规则；[Statuses API](https://docs.joinmastodon.org/methods/statuses/) |
| Slack（P2 可选） | 自有 Bot、工作区授权与目标频道权限 | 频道内容通知或附件；不是传统社媒，不纳入公开短视频分发承诺；[chat.postMessage](https://docs.slack.dev/reference/methods/chat.postMessage/) |

应用由我们运营主体统一申请；每个真实用户通过 OAuth 或平台正式支持的 Bot 安装、应用密码等授权方式将自己的社媒目标授权给我方应用，而非每个消费者自己申请开发者账号。对外 API/MCP 与本地部署客户端属于同一托管发布服务，平台审核须按实际多租户、第三方调用及使用场景如实说明；持有我方 API Key 不等于拥有平台授权或获准转售能力。逐平台确认开发者条款与审批是否覆盖该服务模式，未获明确允许的功能不开放。多租户隔离、隐私政策、服务条款、数据删除入口/撤销、官方 HTTPS 域名和回调、审核视频与可登录测试环境必须提前准备。不能借第三方资质替代自身审核。中国大陆企业主体能否进入各开发者体系，以官方实际资质核验结果为准，本次未提交真实申请，也不保证通过。

- YouTube：[videos.insert](https://developers.google.com/youtube/data/reference/rest/v3/videos/insert)、[配额审核](https://developers.google.com/youtube/data/guides/quota_and_compliance_audits)。默认项目级 100 次上传/日、100 次搜索/日，其余 10,000 单位/日，太平洋时间零点刷新；所有用户共享。默认额度扩容须合规审核，2026-11-23 文档称无需审计即可在默认额度内公开/不公开上传（仍需满足 OAuth 和适用要求）。另有频道自身限制。开发需做项目/租户额度，提前申请扩容。
- Instagram：[Meta 官方变更](https://developers.facebook.com/docs/instagram/platform/instagram-api/changelog/)；Instagram Login 对应 instagram_business_basic / instagram_business_content_publishing；旧 Facebook Login 采用该路线适用的权限，不能混用。应用审核需核对实时文档、授权 token 和专业账号类型。
- Facebook：[Page Videos](https://developers.facebook.com/docs/graph-api/reference/page/videos)、[Page Reels](https://developers.facebook.com/docs/graph-api/reference/page/video_reels)；专页发视频需 pages_manage_posts、pages_read_engagement、pages_show_list 与能创建内容的 Page 角色，Reels 独立核实当前接口。
- TikTok：[Direct Post 指南](https://developers.tiktok.com/docs/en/content-posting-api-get-started)、[接口](https://developers.tiktok.com/docs/en/content-posting-api-reference-direct-post)；未过 Content Posting 审计的 Direct Post 仅私密。官方要求每次核验 creator info 并取得明确同意；调度场景需按最新审核规范展示确认。媒体已在云端时按官方要求使用经验证域名或 URL 前缀的 PULL_FROM_URL；FILE_UPLOAD 只用于适用的上传场景，不是绕过域名验证的回退。定时和 MCP 仅在自身应用批准范围内开启。审核未过不正式放开自动公开发布。

每个渠道正式开放的上线门槛：官方 App 与权限获批（适用时）、两个真实测试账号授权隔离、完整端到端测试、异常与配额校验、隐私/政策合规、成本可控。未通过渠道可显示“暂不可用”但不允许倒回第三方生产发布。

## 7.1 竞品渠道覆盖与接入路线（2026-12-16）

客户发布后台功能/UI 参考 Zernio，官网首页 UI 参考 Postiz；竞品托管 API 能力参考 Post for Me、Ayrshare 与 Zernio。按产品公开文档统计，平台存在不代表支持任意媒体、个人账号、全量 API、生产资质或无需审核。以下不是我方已完成的集成清单。

| 竞品 | 公开支持范围 | 对我方价值 |
| --- | --- | --- |
| [Post for Me](https://www.postforme.dev/integrations) | 9 个：YouTube、TikTok、Instagram、Facebook、Threads、X、LinkedIn、Pinterest、Bluesky；TikTok Business 另有连接方式 | API 版最小完整渠道覆盖 |
| [Post Bridge](https://support.post-bridge.com/getting-started) | 上述 9 个 + Google Business Profile（共 10 个） | 轻量跨平台运营对标 |
| [Ayrshare](https://www.ayrshare.com/supported-networks/) | 上述 9 个 + Reddit、Snapchat、Telegram、Google Business Profile（13 个发布渠道）；另有 WhatsApp 消息 beta，不计公开发布 | 多租户 API 及其他主流渠道 |
| [Zernio](https://docs.zernio.com/platforms) | 上述 Ayrshare 的 13 个 + Discord、Slack、WhatsApp（频道/消息；官方宣传 16 个投递目标）；Snapchat closed beta；另外还有广告、电话、CRM、博客等非社媒发布集成 | 扩展 API 覆盖参考；开发测试供应商 |
| [Postiz](https://postiz.com/) | 官网宣传 30+，明确包括九大核心渠道、Reddit、Google Business、Mastodon、Lemmy、Farcaster/Warpcast、Nostr、Telegram、Discord、Slack、VK；另有 Dribbble、Kick、Twitch、Whop、Skool、Medium、[Dev.to](http://Dev.to)、Hashnode、WordPress、ListMonk 等类型不同的集成 | 线上版、开源实现及长尾渠道参考；不把直播、邮件、博客都当短视频平台 |
| [OpenPost](https://openpo.st/docs/self-hosting/integrations) | 核心九大渠道、Google Business、Telegram、Discord、Slack、Mastodon、Lemmy、PeerTube、PieFed、Pixelfed；Snapchat 仅已有 Zernio 连接；WhatsApp Business 仅既有对话回复；dev/null 为测试 | 原生直连与托管服务兼容、长尾开源协议参考 |

### 我方规划：16 个目标（16 中 Slack 为可选，按进度和审批开放，不代表承诺全量上线）

| 优先级 | 渠道 | 原因及条件 |
| --- | --- | --- |
| P0 首批 | YouTube、TikTok、Instagram、Facebook（4） | 当前短视频核心分发；并行申请官方应用，审核通过逐个启用。YouTube 不只 Shorts，普通视频同样纳入；其他平台按官方允许扩展文字/图文等 |
| P1 补齐核心竞品 | Threads、LinkedIn、Pinterest、Bluesky、X（5） | 补齐 Post for Me 的 9 个平台；适合图文、视频、品牌与开发者受众，先做前四；X 需独立成本与批准门槛 |
| P2 扩大分发 | Snapchat、Reddit、Google Business Profile、Telegram、Discord、Mastodon、Slack（7） | Snapchat 短视频价值高、提前申请；其余覆盖商家、社区和去中心化社媒场景，Slack 可选；根据客户使用数据、审核和维护成本分批交付 |

观察池：PeerTube、Pixelfed、Lemmy、PieFed、Farcaster、Nostr、VK、Dribbble（有社媒/社区价值但当前优先级低，暂不作为承诺交付）；博客 WordPress/Medium/[Dev.to/Hashnode、邮件](http://Dev.to/Hashnode%E3%80%81%E9%82%AE%E4%BB%B6) ListMonk、直播 Twitch/Kick、广告、电话、CRM、私信和 WhatsApp Business 消息不在本期产品范围。中国大陆平台仍暂不做。只有经产品确认且官方授权支持才进入开发范围。

### 统一平台能力规则

- 每个平台按已验证媒体能力公开 capabilities：video、image、text、carousel、shorts/reels/stories/spotlight、目标账号类型、必要字段、媒体限制、权限、定时及实际可用状态。不要用通用“支持视频”掩盖差异。
- 线上 SaaS、开源版托管 API 模式、外部 REST/MCP 使用同一份平台能力与授权状态；未审批时不能从任一入口绕过。自部署走托管时使用我方获批应用，无需自建；走自带应用直连时，用户自行申请、配置和承担平台费用。
- 逐渠道验收账号授权、目标 ID、发布格式、权限限制、撤销、远端失败/重试、成本与平台内容规则。新增平台只扩展适配器及选项，不复制整个发布系统。
