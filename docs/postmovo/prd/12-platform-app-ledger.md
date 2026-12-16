# 12｜各平台开发者应用与审核台账

**应用图标**：使用负责人确认的橙底纸飞机 `postmovo-icon-1024.png`（1024 × 1024）。Meta 与 Google OAuth 已保存；TikTok 表单已选入，整份草稿尚未保存。

本表记录 PostMovo 自有官方平台接入，不包含 Claude／ChatGPT 插件提审。创建开发者项目、创建 OAuth 客户端、审核通过、真实发布验收是四个不同状态。252 当前承载正式 HTTPS 域名：[官网](https://postmovo.com/) 与 [应用](https://app.postmovo.com/)。平台只填外部 HTTPS 地址，不填 NAS 内网地址。下列平台范围延续主 PRD；P1/P2 不代表已申请或承诺上线。

| 优先级 | 平台 | 需要创建／申请 | 当前状态／已核实信息 | 上线前验收 |
| --- | --- | --- | --- | --- |
| P0 | YouTube | Google Cloud 项目、YouTube Data API v3、OAuth 网页客户端与授权屏幕 | PostMovo 项目已创建，ID `postmovo`，项目编号 `309516610472`；[控制台](https://console.cloud.google.com/welcome?project=postmovo)。YouTube Data API v3 已启用；已创建测试网页客户端 PostMovo Web。Client ID：[309516610472-r3sqr1p5d0m95s5pomvla82s7ljbcn7t.apps.googleusercontent.com](http://309516610472-r3sqr1p5d0m95s5pomvla82s7ljbcn7t.apps.googleusercontent.com)。Secret 已移至所有者 Mac 外接 Lexar：/Volumes/Lexar/密钥/PostMovo/YouTube/google-youtube-web.json；Notion 不保存密钥明文。已保存官网 `https://postmovo.com/`、授权域名 `postmovo.com` 和正式 [YouTube 回调](https://app.postmovo.com/api/v1/accounts/youtube/callback)。Google OAuth 仍为测试状态，未生产发布或送审。已在 252 接入 OAuth 客户端，重启后服务正常，点连接已打开 Google 选账号页；尚未完成频道授权或上传验收。旧 `littlejoy-postiz` 保持独立 | 启用 API、按发布端源码确认精确 HTTPS 回调；测试者、频道识别、上传与可见性；按 Google 要求完成验证 |
| P0 | Facebook | Meta 开发者 App，Page 发布用例及对应权限 | 已创建 PostMovo，App ID 1664206961218451；[Meta 控制台](https://developers.facebook.com/apps/1664206961218451/dashboard)。已添加 Pages API 用例，已保存应用域名 `postmovo.com` 及 [Facebook 回调](https://app.postmovo.com/api/v1/accounts/facebook/callback)。已绑定独立 PostMovo 业务资产组合，公司验证已通过；应用已发布，高级权限仍为未提交草稿。App Secret 显示需账户持有人重输密码，尚未导出 | 验证 Page 角色及授权频道；按实际能力申请 Page 发布权限、提交审核 |
| P0 | Instagram | 确认是否复用 Meta 应用，添加适用的 Instagram 登录／发布用例 | 已复用 Meta 应用 PostMovo（App ID 1664206961218451），已添加 Instagram API 用例。已绑定并通过公司验证；[Instagram 回调](https://app.postmovo.com/api/v1/accounts/instagram/callback) 已保存。高级发帖权限仍为未提交草稿；实际授权及发布未验收。 | 专业账号、Reels 发布权限和媒体可访问性；与 Facebook 权限分别验收 |
| P0 | TikTok | TikTok for Developers 应用、Content Posting API | 已在 TikTok for Developers 创建公司组织 `Zhengzhou Caiwei Trading Co., Ltd`（组织 ID `7719882600277509128`，所有者账号已确认）及 [PostMovo Production 应用](https://developers.tiktok.com/app/7719884424083523592/pending)（应用 ID `7719884424083523592`）。状态 Draft，非 Sandbox，未送审。准备的 Web URL 为 `https://app.postmovo.com/`；表单已选择 Login Kit、Content Posting API 及新图标，并填入正式隐私 URL，整份草稿尚未保存。已通过 DNS 验证 [postmovo.com](http://postmovo.com)（覆盖子域名），正式回调、Direct Post 和权限用途说明已填入表单。TikTok 仍拦截保存，缺正式服务条款链接和首次审核演示视频；252 尚未接入。按负责人决定，录屏相关工作暂缓，未创建 Sandbox 或送审。 | Direct Post 审核、创作者授权、可见性选择、媒体域名 |
| P1 | Threads | Meta Threads 用例与发布权限 | 已加入 Meta 应用 PostMovo（App ID 1664206961218451）的 Threads API 用例，与 Facebook、Instagram 共用应用；[Threads 回调](https://app.postmovo.com/api/v1/accounts/threads/callback) 已保存并重新打开核对。未提交发布权限、未提审 | Threads 独立授权、回调、发布权限和发布验收 |
| P1 | LinkedIn | Developer App、成员／组织发布产品权限 | 已登录并打开应用创建表单；未创建。必须上传经确认的 Logo，并绑定有管理权限的 LinkedIn 公司主页；App 表单搜索 PostMovo 未找到可选主页 | 个人和组织分开验；组织发布走 Community Management，由关联公司主页超级管理员验证应用后提审；[官方审核要求](https://learn.microsoft.com/en-us/linkedin/marketing/community-management-app-review) |
| P1 | Pinterest | Developer App、OAuth、适用访问级别 | 已创建 [PostMovo](https://developers.pinterest.com/apps/1656223/)，App ID 1656223。已上传图标（用户确认）；已在控制台确认 Trial access denied，App Secret 不可获取；审核邮件要求补全应用说明。原 App 的 Details 表单和 Save 均禁用，保留原应用。已在 Connect App 新表单填好新版说明和最小申请范围，尚未提交；官网或产品链接及公开隐私政策为必填，正式域名已上线；当前公开隐私页仍把上游写为数据控制方，不能作为 PostMovo 资料。复查旧 App 仍为 Trial access denied；未重提。用户同意清理旧 App；Pinterest 不提供自助删除，需通过 [API 技术支持](https://developers.pinterest.com/docs/faqs/faqs/) 申请删除。先保留旧 App，等新版提交后再清理，未发删除工单。已生成 Sandbox 测试令牌，不等于生产 OAuth 或发布权限；未实际发布 | 补齐应用说明后重新申请 Trial；测试可先用 Sandbox。正式站点和回调就绪后再配 OAuth，对外上线另申请 Standard；[官方访问级别](https://developers.pinterest.com/docs/key-concepts/access-tiers/) |
| P1 | Bluesky | 账号 Handle 和 App Password | 当前运行的 OpenPost 原生接入无需中央开发者 App、无需回调；连接时由目标账号创建专用 App Password。自研 AT Protocol OAuth 是另一条路线，不是当前接入前置 | 用户授权、视频上传与限流 |
| P1（条件） | X | 开发者 Project/App、OAuth、写入权限与足够额度 | 已创建 PostMovo 开发应用，App ID 33747715；[X 控制台](https://console.x.com/accounts/2133148651933540582/apps/33747715)。已保存 `https://postmovo.com/`、[X 回调](https://app.postmovo.com/api/v1/accounts/x/callback) 和 Web OAuth。新 PostMovo 图标已保存。未充值、未调用付费 API；新凭据需安全保管，未接入 252 | 只对付费用户开放；独立月上限和成本保护 |
| P2（可先申请） | Snapchat | 本版 OpenPost 仅支持已存在的 Zernio 连接；不接原生 Public Profile API | 已进入 postmovo 商务组织并完成开发者协议；已从 Ads Manager → Business Details 打开正确的 OAuth 表单（Developer Portal 的 Client ID 不适用于 Public Profile API），未创建。当前 OpenPost 没有原生 Snapchat 接入；[Zernio](https://docs.zernio.com/platforms/snapchat) 当前也未开放新连接。不创建不能供本版使用的 OAuth 应用 | 用户公开资料、Spotlight／Stories 实际能力 |
| P2 | Reddit | 开发者注册和商业 API 使用许可 | 当前 OpenPost 不内置 Reddit，不属于这轮申请。另做原生集成时才评估商业许可；未提交。[官方政策](https://support.reddithelp.com/hc/en-us/articles/42728983564564-Responsible-Builder-Policy) | 版规、flair、媒体能力及真实批准 |
| P2 | Google Business Profile | Google Cloud API 访问申请、OAuth | 需要管理已验证且活跃至少 60 天、列有真实官网的合格商家资料；本次商家资料管理员未看到符合条件的 PostMovo 资料，未提交。[官方前置条件](https://developers.google.com/my-business/content/prereqs) | 目标商家验证及可发布权限 |
| P2 | Telegram | BotFather 创建 Bot | 用户明确要求不申请，跳过 | Bot 获目标频道授权，确认视频发帖 |
| P2 | Discord | Developer Portal 应用/Bot 或受控 Webhook | 已创建 [PostMovo](https://discord.com/developers/applications/1582715724575801366/information)，App ID 1582715724575801366。已保存 [Discord 回调](https://app.postmovo.com/api/v1/accounts/discord/callback)。新 PostMovo 图标及正式隐私政策链接已保存；尚未安装到目标服务器、未配置 Bot Token 或进行发布测试。只发到固定频道时，可改用无须开发者 App 的 Webhook | 目标服务器授权、频道最小权限 |
| P2 | Mastodon | 逐实例注册 OAuth 应用 | 无统一平台申请；先确定目标实例，正式网页授权再填回调。[官方文档](https://docs.joinmastodon.org/methods/apps/) | 按实例能力、授权及媒体限制验收 |
| P2（可选） | Slack | Slack App 和 Bot OAuth | 内部应用可先建，无需公开域名；当前未登录可用工作区，未创建。[官方创建指南](https://docs.slack.dev/app-management/quickstart-app-settings/) | 工作区安装与明确的目标频道权限 |

**记录规则**：补充应用名、项目／应用 ID、授权受众、已验证的回调 URL、权限、审核状态、验收结果和密钥保管位置；不记录 API Key、Client Secret、访问令牌、密码或恢复码。Logo 若用于平台提交，须先由用户确认。未获准的平台／权限不上线。正式资料完整且符合实际时才提审；提审、审核通过、正式授权和真实发布分开记录，本轮不发测试帖。

## Meta：公司验证通过，发帖权限待送审

- 应用显示名称已填写为 **PostMovo**，App ID 为 1664206961218451；已选 Facebook Pages 和 Instagram 用例。
- 已保存正式域名、Facebook／Instagram／Threads HTTPS 回调及 [数据删除说明](https://postmovo.com/privacy#data-deletion)。Meta 应用已发布，发帖权限未送审。
- [PostMovo 隐私政策](https://postmovo.com/privacy)已公开，数据控制方为 Zhengzhou Caiwei Trading Co., Ltd。正式用户协议仍需核对原运营主体及法律条款。
- Meta 已保存橙底纸飞机图标，类别为「实用与生产力」。
- 公司验证已通过；正式送审仍缺实际授权和发布录屏、必要 API 测试、数据处理问卷及审核员操作说明。按负责人决定，需要录屏的审核暂缓。

[Meta 应用基本设置](https://developers.facebook.com/apps/1664206961218451/settings/basic/) · [Meta 审核材料说明](https://developers.facebook.com/docs/fundraiser-api/create-an-app/#app-review)

## Pinterest：Trial 重提用应用描述（草稿，未提交）

PostMovo is a web-based social publishing tool in development for creators and small businesses. For the Pinterest integration, a user will connect a Pinterest business account they manage through OAuth. PostMovo will read the boards available to that account so the user can choose a destination. The user will provide their own image or video, enter a title and description, preview the Pin, and explicitly confirm whether to publish it now or schedule it. PostMovo will create the Pin only on the selected board and show whether publishing succeeded or failed. Trial access is requested to build and test that flow with our own test account. This request does not cover ads, bulk engagement, or collecting data from accounts that have not authorized the app.

## OpenPost 实际覆盖补充｜December 16, 2026

已按 [部署版源码能力表](https://github.com/getopenpost/openpost/blob/cb537bd5/apps/server/internal/capabilities/capabilities.go#L26-L48) 和 [官方自部署集成清单](https://openpo.st/docs/self-hosting/integrations) 核对：20 个真实渠道、1 个测试通道。下列之前未列入台账的 5 个渠道都不需要再单独申请全平台开发者应用。

| 渠道 | 实际能力和接入方式 | 是否申请开发者应用 |
| --- | --- | --- |
| Pixelfed | 选定实例后 OAuth 授权；原生发布以图片为主 | 不用中央申请；由实例注册，必要时用该实例的 App |
| PeerTube | 选定实例，登录后选频道发布视频 | 不用；需要已有实例账号和目标频道 |
| Lemmy | 选定实例，登录后选社区 | 不用；按实例和社区规则 |
| PieFed | 选定实例，登录后选社区 | 不用；按实例和社区规则 |
| WhatsApp Business | 当前经 Zernio 回复已有会话，不是通用视频群发 | 不用另建 Meta App 接这个通道 |
| dev/null | 内部测试，不对外发布 | 不计为真实渠道 |
- 本次重新打开了开发者页面：LinkedIn 未找到可绑定的 PostMovo 公司主页；Slack 尚未登录到已确认的工作区；TikTok 公司组织与 Production 草稿后来已创建，详见上表；Google Business 尚未确认为符合条件的已验证资料；Pinterest 的 Trial 仍被拒绝。没有新建重复应用、没有送审，也没有把资料填到无关公司的账户。
- [公开用户协议](https://postmovo.com/terms) 联系邮箱按产品方指示改为 `contact@postmovo.com`；已发布到 252 的官网，未更换后台容器。仅改该邮箱不改变运营主体，也不改变隐私页列出的数据控制方。
- 提审前仍须核对 [隐私页](https://postmovo.com/privacy) 的数据控制方和删除渠道，使用真实 PostMovo 资料。填好正式官网与回调不等于开始审核。

### 提交口径：仅正式上线审核

- 只提交生产发布／正式访问级别的审核；不新增测试、Trial 或沙盒申请，不把开发模式、已配置回调或已生成凭据记成正式送审。
- Pinterest 当前停在 Trial 拒绝，尚不具备申请 Standard 的前置条件；按产品方决定，不提交 Trial。[Pinterest 官方访问级别](https://developers.pinterest.com/docs/key-concepts/access-tiers/)
- X 和 Discord 已有应用及回调；公开分发、权限开通、计费及实测按各平台路径处理。未发起付费，也不把 OAuth 配置称作平台审核。
- Google／YouTube、Meta 等有正式审核的渠道：本次无可安全提交的材料。正式域名已保存；公开隐私页仍写上游为运营／数据控制方，且 PostMovo 的用户数据删除方式尚未核实。Google 仍保留当前状态，不申请测试版；Meta 不切到 Live。

### 正式发布进度｜December 16, 2026

- **网站**：252 官网导航已显示 PostMovo。[PostMovo 隐私政策](https://postmovo.com/privacy)已公开，明确由 Zhengzhou Caiwei Trading Co., Ltd 运营，联系邮箱 `contact@postmovo.com`（负责人确认可收信）；[同页数据删除说明](https://postmovo.com/privacy#data-deletion)已验证。上游政策全文保留并标注不适用于 PostMovo。后台容器、账号和数据未切换。用户协议正文当前仍保留原上游运营主体及原法律条款。
- **Meta**：[PostMovo 开发者应用](https://developers.facebook.com/apps/1664206961218451/go_live/?business_id=2983189552061304)（App ID `1664206961218451`）已绑定独立 PostMovo 业务资产组合（ID `2983189552061304`）。已保存正式隐私地址、用户数据删除说明地址及 Instagram HTTPS 回调，Facebook 和 Threads 回调也已保存。Meta 控制台明确显示 **已发布**；这只是应用发布状态，不等于高级权限已提交或通过审核。未迁移 Littlejoy Games 的 Facebook 主页、Instagram 账号或人员。
- **Google／YouTube**：[Google OAuth 品牌页](https://console.cloud.google.com/auth/branding?project=postmovo)已保存正式首页、隐私政策及回调，新图标已保存。252 已配置 OAuth 且重启健康，浏览器已到 Google 选账号页，尚未完成频道授权、发布验收或录屏，未正式送审。现用代码删除本地保存的授权，不调用 Google 令牌撤销；还需实际实现撤权和关联数据清理。252 的授权配置核对显示 `legal_acceptance_required=false`，正式发起审核前需接入实际政策版本的同意流程并验证。[YouTube 官方开发者政策](https://developers.google.com/youtube/terms/developer-policies/)
- **TikTok**：已有 Production 草稿，252 尚未接入，未保存本轮表单改动或正式送审；首次 Production 要求 Sandbox 演示，按负责人决定暂缓。**LinkedIn**：仍须先完成工作单位验证。**Slack / Google Business / Pinterest**：前置条件未就绪，无正式提交。

### 22:29 最新状态（北京时间）

按负责人指示，暂停三个平台的配置、录屏和送审。不撤销已保存的设置。YouTube 已接入 252、只验证到 Google 选择账号页；Meta 公司验证已通过，但尚未接入 252，高级权限未送审；TikTok 仍是开发者后台 Production 草稿，尚未接入 252。三个平台都没有提交本轮权限审核，也未发测试视频。

### Meta 高级权限准备｜December 16, 2026

- 已在用例启用／核实最小发帖组合，当前均为标准访问、控制台显示“准备测试”，**未进入正式审核**：Facebook Pages — `pages_show_list`、`pages_read_engagement`、`pages_manage_posts`；Instagram 专业账号直登 — `instagram_business_basic`、`instagram_business_content_publish`；Threads — `threads_basic`、`threads_content_publish`。未额外添加消息、广告、地点或评论管理权限。
- 负责人授权继续验证流程。Meta 审核页显示绑定的独立 PostMovo 业务资产组合「已验证」。高级权限申请仍显示「未提交」；应用 Live 不代表高级权限通过。
- 代码检查发现上游 OAuth 请求默认还包含评论、私信或成效分析等未列入本期的范围。正式审核前，应让实际 OAuth 请求和演示范围匹配这次申请，再以有权限的账号录制真实流程。未经批准不实际公开发测试帖。[Meta 审核官方说明](https://developers.facebook.com/docs/resp-plat-initiatives/app-review/introduction/)
