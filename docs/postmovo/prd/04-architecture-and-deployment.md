# 04｜开源二次开发、系统架构与安全部署

所属项目：[PostMovo｜多平台社媒发布 SaaS · 开源自部署、API/MCP 与完整 PRD](README.md)

# 8. 开源二次开发与系统架构

## 8.1 源码选型（待确认）

- 不指定源码底座。OpenPost 和 Postiz 只是候选，也可评估其他许可兼容的方案。P0 以实际代码对照与隔离测试比较功能覆盖、Cloudflare/Supabase 兼容、纯 Docker 可部署性、多目标排程、失败恢复、许可义务和运维成本；验证后再定实现。
- 候选参考仓库：[gitroomhq/postiz-app](https://github.com/gitroomhq/postiz-app)、[getopenpost/openpost](https://github.com/getopenpost/openpost)。Postiz [compose](https://github.com/gitroomhq/postiz-app/blob/main/docker-compose.yaml) 和 [package](https://github.com/gitroomhq/postiz-app/blob/main/package.json)；高层结构 apps/frontend、apps/backend、apps/orchestrator，实际适配路径以固定 commit 的代码检查为准。OpenPost 使用不同实现栈，禁止直接拼合两套后端/任务引擎。
- 每个候选先固定上游完整提交或发行版本，再核对项目规范、许可、授权、租户隔离、幂等及构建。渠道适配、任务组件和 MCP 是否沿用，按候选源码与已确认需求判断；不预设语言或框架，不直接拼合两套生产任务引擎。
- 两者为 AGPL-3.0：[Postiz LICENSE](https://github.com/gitroomhq/postiz-app/blob/main/LICENSE)、[OpenPost 仓库与许可](https://github.com/getopenpost/openpost)。商业收费可行，但修改版通过网络提供服务涉及向交互用户提供对应源码的义务，保留许可证与版权；第三方依赖和企业模块另查。不默认可以闭源销售；若商业目标要求私有源码，应先获替代商业授权或采用许可兼容的不同开源底座。品牌、商标和宣传素材独立设计；在上线前确认许可合规（必要时法律专业审查）。

### 上游基线与开发分支（选型后登记）

- 底座确认后，在新开发仓库登记上游地址、完整提交或发行版本、许可和可复用模块。候选评估记录不当作已选开发基线。
- 开发仓库与分支待确认。正式开始后在隔离开发分支提交；不改现有 NAS 服务，未经确认不合并主分支、不部署生产。
- 若选用上游源码，后续评估其新增功能时先记录上次吸收的完整 SHA、候选 SHA、来源和许可证，按功能挑选或移植；在开发分支整合和跑回归后记录结果。不自动全量同步上游，不覆盖 PostMovo 差异。

## 8.2 可复用模块及改造

| 模块 | 沿用/增强目标 |
| --- | --- |
| 线上与开源管理 Web | 复用账号、分组、媒体库、草稿、文案编辑预览、批量发布、日历/队列、任务记录、API Key、用量、确认页面；禁止无关重写和视频剪辑 |
| ChannelProvider | 沿用原生渠道，统一适配接口，测试实现与生产实现隔离 |
| 排程/任务 | 沿用或实现经验证的持久化队列与后台执行器，按目标隔离投递、幂等、重启恢复、有限退避重试；不引入第二套调度 |
| 数据层 | 沿用关系库/迁移机制；增加账号 ID、绑定提供方、租户、审批、额度/投递日志约束 |
| API/MCP（P0） | 复用底座公共 API/MCP、鉴权、队列及渠道；统一 v1 接口、API Key 权限、幂等、回调、文档。不部署内置 AI 或模型服务 |
| 媒体 | Docker 版默认使用本地持久卷；线上测试及生产使用 Cloudflare R2 私有对象存储与最小访问凭证；复用上传、校验，不转码、不剪辑、不合成、不改变原始文件 |
| 商业化 | 延续已有账单框架，接入 Paddle 并在后端重新校验权益 |

系统逻辑：线上 Web/外部 REST/MCP → 云端业务鉴权、目标校验、确认、用量账本 → 云端持久队列 → 我方获批官方适配器 → 状态和签名回调。自部署最后开发：自带应用走本地执行；PostMovo API Key 走云端托管；可选的 Composio 由本地队列调用用户自己的 Composio 项目，不走托管线路。前期只定义通道与凭据引用、执行归属、配额和幂等边界，不提前做 Docker 产品页面、发行包或第二套执行链路。测试仅更换隔离适配器，Paddle 由云端处理。

## 8.3 数据与状态要求

建议实体：User、Workspace、Membership、ConnectedAccount、Credential（加密单独存储）、Asset、Draft/ApprovedVersion、ScheduledTask、Delivery（一个任务+目标+版本唯一）、DeliveryAttempt、QuotaLedger、Subscription、AuditLog。实际表名适配原项目。保留远端 target ID 和 post/video/container ID，即使用户断开账号也不覆盖历史。

投递状态：draft → awaiting_approval → scheduled → uploading → remote_processing → publishing → published；分支 cancelled、auth_required、failed、quota_blocked、needs_reconciliation。任务状态从子投递聚合，不以 HTTP 200 作为已发布。同平台暂时失败可在明确远端未完成时按退避重试；不可逆请求超时/结果不明，必须先按远端 ID/已记录任务查询，不能确认则标待人工核对，不自动重复发。用数据库 CAS/租约和幂等键防并行 worker/重启重复执行；上传会话/容器 ID 及时持久化。

## 8.4 测试供应商

- Composio：已有托管连接优先；开发前查询最新工具参数、文件预上传支持、连接实际 scope/目标 ID；显式 connected_account_id，不能只传统一 user ID 后依默认连接。如果工具只支持默认目标或权限不足，该组合不启用。[官方直接执行](https://docs.composio.dev/docs/tools-direct/executing-tools)。本地路径不能交给远程 MCP；采用官方支持的预上传后传文件引用，Instagram 等需要远端可取 URL 时仅用短时受控访问；不假设 Composio 当前各视频能力、TikTok 覆盖。
- Zernio：适合测试 TikTok 等与交叉对照。读取 profile/account ID、目标及实际能力，必要时建立独立工作区映射；到点媒体预上传，指定账户及媒体；仅发送即时投递请求，禁用其独立未来排程。匹配与状态规则和 Composio 一样。
- 开发/测试/生产环境和凭据独立；生产配置只允许自有 official provider，不将测试账号、第三方 API key 或测试任务迁入生产。
- 输入、输出、媒体约束、权限失败与远端结果均需真实记录；测试不使用正式公开账号，实发前人工确认。没有测试账号就模拟并明确标记。TikTok 如不具可控测试隐私/账号则不实际发。
- 当前 PRD 未执行真实发布，也未验证私有 Composio/Zernio key、工具 schema 或实际账号权限；这些是开发首阶段的验收条件。

## 8.5 PostMovo 整体技术架构

目标：完整社媒发布 SaaS、可自部署开源版以及开放 REST API/MCP，共享一套发布业务与任务生命周期。品牌 PostMovo、主域名 [postmovo.com](http://postmovo.com) 已确定。云端统一采用 Cloudflare + Supabase；源码底座待选；源码披露合规与运行兼容性是上线门槛。

### 技术栈及部署位置

| 模块 | 推荐技术/服务 | 负责的功能 |
| --- | --- | --- |
| 官网 | Cloudflare Workers Static Assets（静态站） | 英文产品介绍、渠道能力、价格、文档与注册入口；页面风格参考 Postiz，采用独立品牌设计 |
| 线上客户发布后台 | 采用通过验证的 Web 实现 | 多账号、账号组、素材库、草稿、文案/发布配置、日历、批量任务、投递历史、Key、用量和账单（播放/互动分析后置）；功能及 UI 布局参考 Zernio，设计独立 |
| 业务 API | 以候选兼容性验收为准，部署到 Cloudflare | 用户、工作区、权限、社媒授权、媒体元数据、发布计划、额度、状态、账单和 Webhook；运行时适配以最小改造为原则 |
| 开放接口 | REST /v1、OpenAPI、标准 MCP | 用户自部署客户端、外部 AI、n8n 等调用；与 Web 共用业务服务，不重复构造后端；SDK 从接口规范生成 |
| 用户认证 | Supabase Auth（优先） | Google 一键登录、邮箱注册/验证、登录、注销、会话及密码重置；业务 API 验证 JWT，并独立检查工作区角色与权限。保留底座认证接口，避免大范围重构；适配不通过须先解决或提交选型复核 |
| 邮件 | 可替换的事务邮件服务 | 发送验证邮件、密码重置及必要通知；不自建邮件服务器，供应商和成本待确定 |
| 社媒授权 | 官方 OAuth 或平台正式授权模式 | 云端应用凭据、授权流程、token 加密/刷新/撤销，用户选择明确目标账号；与 PostMovo 本身登录分离 |
| 主数据 | Supabase 托管 PostgreSQL（版本与扩展须匹配底座） | 用户、工作区、账号、授权密文、媒体元数据、草稿、投递、任务/幂等、用量、订阅、审计；不存储视频或图片二进制 |
| 排程与投递 | 持久化任务 + Cloudflare 云端运行 | 统一任务锁、状态、失败重试、重启恢复、远端核对与幂等；数据库保存业务事实，只保留一个实际调度来源。Cloudflare Cron/Queues/Workflows 按兼容性验证结果使用，避免重复实现任务引擎 |
| 素材对象存储 | Cloudflare R2（S3 兼容） | 图片、视频原始文件及必要备份对象；浏览器通过短时签名 URL 直接上传，不让 API 服务全量转发上传 |
| 发布适配 | 官方渠道适配器（按选型复用或实现） | 每个平台的鉴权、能力、格式要求、上传会话、发布接口、远端状态查询及错误解析；正式生产使用我方获批应用 |
| 付费 | Paddle + 服务端签名 Webhook | 订阅、账单状态、退款、权益、用量；回调幂等，不信任客户端付款状态 |
| 边缘安全 | Cloudflare DNS、HTTPS、CDN、WAF、限流（按套餐能力） | 官网访问、API 和 App 入口、合法 OAuth/Webhook 回调、DDoS 防护；不缓存含身份的响应 |
| 生产后端 | Cloudflare 托管运行（Workers / Containers） | Workers 承载适合边缘运行的 API/MCP 与入口逻辑；需运行原生 Docker 后端时使用 Containers。优先复用底座，具体运行时与任务机制经固定源码和负载测试确定 |
| 开发测试 | Cloudflare Free + Supabase Free；可在本地/NAS 运行原生容器 | 隔离 staging、数据库、R2 桶、OAuth 凭据；优先免费测试，验证 Composio/Zernio、发布及公开 HTTPS 回调；如采用 Cloudflare Containers，验收时核对套餐与费用 |
| 开源版（最后开发，非首发） | GitHub 开源仓库 + OCI/Docker 镜像 + Compose | 本地 Web、管理员登录、PostgreSQL、素材持久卷、草稿/日历及底座必要任务组件随 Compose 启动；直连用自带应用、本地执行；托管用 PostMovo Base URL/Key、云端执行 |
| CI/CD | GitHub Actions + 镜像仓库 | 固定版本、测试、容器构建、镜像标记、回滚；具体沿用仓库已有 CI，非必要不改造 |

本产品不部署视频处理、Cloudflare Stream、内置 AI/LLM 等非核心服务，不调用视频编码、剪辑、合成、压缩、封面生成流程；任务和数据库组件按主底座实际依赖保留，不引入重复中间件。

### 域名及入口规划（名称已定，子域名待正式配置）

| 地址 | 用途 |
| --- | --- |
| [https://postmovo.com](https://postmovo.com) | 官网；可统一 www 重定向到主域 |
| [https://app.postmovo.com](https://app.postmovo.com) | 用户管理后台和登录；同源业务接口可经 /api 转发到部署的业务服务 |
| [https://api.postmovo.com/v1](https://api.postmovo.com/v1) | 对外 REST API，API Key 鉴权、官方社媒 OAuth 回调路径、Paddle/社媒 Webhook 按清晰路由隔离 |
| [https://mcp.postmovo.com](https://mcp.postmovo.com) | 对外 MCP 入口；实际协议路径随最终实现冻结 |
| [https://docs.postmovo.com](https://docs.postmovo.com) | 英文开发者文档、OpenAPI、SDK、MCP 配置、平台能力表 |
| [staging.postmovo.com](http://staging.postmovo.com) | 非生产测试入口，与正式数据库、凭据、对象桶和 OAuth 应用分离；受限访问 |

上述地址为规划，不代表已配置 DNS、证书或各平台应用回调。只允许官方登记的 HTTPS redirect URI，禁止开放重定向。管理数据库及内部 Worker 不建立公开子域名。DNS/HTTPS 统一 Cloudflare；公网只开放必要的应用入口、授权回调和 Webhook，按入口配置认证、限流和应用级权限。OAuth、Paddle 回调及对外 API 需可按平台/客户端访问，不能被强制互动验证码挡住。

### 核心业务数据流

1. 用户打开 app 或本地自部署 UI，完成登录、工作区授权；创建受限 API Key 或外部 MCP 授权。凭证不明文保存，Key 只显示一次，支持轮换、撤销、权限和审计。
2. 用户选择社媒平台和账号，云端创建短时授权会话，官方浏览器授权后通过 HTTPS 回调绑定实际账号 ID。Token 仅云端加密保存，严禁在 API、Webhook、日志及客户端返回。
3. 用户上传原始视频/图片：业务 API 校验身份与配额，签发限时、限定对象键的 R2 上传 URL；客户端直接上传，完成后校验实际对象、归属、大小、类型、必要时长等元数据。R2 默认私有；对支持 URL 拉取的社媒，执行时提供短期受控可访问源（需满足各平台域名验证/有效期要求）；TikTok 的服务器端素材使用经平台验证的取件域名或 URL 前缀，不把 R2 的普通签名 URL 直接当作已验证地址；不支持 URL 拉取时由发布执行器流式读取 R2 并通过官方上传会话发送，避免整文件进内存。若平台不接受素材格式/尺寸/时长则拒绝并返回具体原因，交由用户提供符合要求的原文件，不自动转码。
4. 用户在 Web、自部署客户端、REST 或 MCP 提交素材 ID、平台目标、文案、时间与适用确认；后端审查租户、权限、平台能力及额度并事务化记录发布任务及每目标投递。所有入口使用同一 idempotency key 机制。
5. 后台 Worker 到点锁定投递，读取媒体和授权，调用对应平台官方 API；保存远端上传/发布 ID。网络超时优先核对远端状态，明确未发才重试，未知结果待核对，不重复发布；成功子任务不因其他平台失败而重投。
6. 投递状态回写 PostgreSQL、签名 Webhook，客户端读取最新记录；Paddle 签名回调更新套餐及额度，Web、API、MCP、自部署共享用量账本。

### 云端与开源自部署边界

- 线上版固定使用 Cloudflare + Supabase，不另购服务器。Docker 开源版有独立的本地安装、管理员初始化、登录、数据库及素材卷，配置模板不包含云端密钥；没有 Cloudflare、Supabase、Paddle 或 PostMovo Key 也能管理本地素材、草稿和日历。不要求把所有进程放在同一个容器。
- 托管发布由用户主动开启；云端保存平台凭据，NAS 只做出站授权和状态查询，不需要公开 NAS 或能接公网 Webhook。没开托管且没有其他已配置渠道时，界面明确显示不可发布，不把纯 Docker 启动等同于离线发布。
- 云端只保留一个实际投递调度来源。开源版本地保存 UI 工作区、草稿、本地媒体和远端任务映射；用户提交到云端之后，由我们托管发布 Worker 按时执行，本地关机也不影响已接受任务。修改/取消通过云端 API 生效，使用远端版本和冲突提醒；同步失败时展示未同步/待确认，不重复排程。
- 云端持有社媒正式应用凭据、Token、套餐权益及实际发布记录；用户本地只持有受限 PostMovo API Key，不暴露平台 secret。
- 自带应用直连是后续 Docker 版确认功能：用户自填官方应用凭据，平台费用与授权责任由用户承担，本地服务须在线。每个发布目标固定通道、凭据和执行方；不因失败或重试自动切换。直连用量不进入云账本；PostMovo Key 托管的额度不因客户端不同而变化。
- 后续 Docker 版的 Composio 适配器默认关闭；用户可按工作区配置自己的项目 Key，读取并选择已授权的具体账号，同时核验目标 ID 和工具能力。Key 仅服务端加密保存，不进前端、日志或 Git。仅开放已实测有权限的媒体和平台；不把本地文件路径直接传给远程服务。任务固定通道，用量由用户自己的 Composio 项目承担；成功、取消和结果不明统一记录，失败不自动切到直连、托管或其他账号。
- 线上和开源可复用页面及 API 客户端，环境配置统一抽象，避免维护两套完全独立前端。

### 安全、扩容与运行费用

- 云端运行容器时，用 Cloudflare Cron 或等价机制唤醒原有调度，唤醒器只触发检查，不独立创建或发送投递。保留单一持久任务来源和幂等记录；验收空闲后准时处理、重启恢复和不会重复发布。[Cloudflare 定时容器示例](https://developers.cloudflare.com/containers/examples/cron/)
- 生产邮箱注册、验证、重置密码要配自有 SMTP 或受控发信服务，验证真实收件及失败处理；不能用 Supabase 的默认测试发信替代。[Supabase 发信文档](https://supabase.com/docs/guides/auth/auth-smtp)
- 记录大文件上传、容器出站、存储、数据库连接和发信的真实用量。R2 免费出站不等于容器上传社媒免费。[容器计费](https://developers.cloudflare.com/containers/platform/pricing/) · [R2 签名 URL](https://developers.cloudflare.com/r2/api/s3/presigned-urls/)
- Cloudflare 到 Supabase 跨云连接使用 TLS 并最小化数据库角色权限，按部署方式核实网络限制与连接池；Workers 可使用 Hyperdrive（不是数据库），Go 使用 PostgreSQL 驱动/兼容连接池。禁用不必要 Data API 或限制暴露表，敏感密钥/Token 仅服务端访问；启用适用 RLS，后端仍独立检查租户与权限。OAuth state/PKCE（适用时）、短时会话及防跨租户、SSRF、恶意上传和重放；限制媒体大小、速率、并发与月额度。
- 开发、staging、生产分环境，各自密钥、数据库与 R2 桶；按周期加密备份数据库和恢复所需配置、测试恢复，素材按套餐和留存策略管理。日志隐藏 Token，监控计划延迟、积压、错误、重试、未知结果、OAuth 刷新、账单和资源成本。
- 云端不采购独立服务器；依据实际负载验证 Cloudflare 运行时、任务生命周期、素材流式上传、数据库连接与成本，验收通过后再正式上线。
- 优先免费开发/测试；生产优先 Workers Paid（$5/月起）+ Supabase Pro（$25/月起），基础 $30/月起，R2、容器运行、超额调用、邮件、Paddle 及付费社媒 API 另计；不包含视频转码或模型费用。实际费用取决于运行方式与用量；详见 8.6。
- 品牌、官网和管理 UI 参考竞品功能与结构而非复制专有视觉界面；基于两个开源仓库遵循实际许可证及各依赖条款。

核实依据：[OpenPost 架构](https://github.com/getopenpost/openpost/blob/main/docs/development/architecture.md)、[OpenPost 部署](https://openpo.st/docs/self-hosting)、[Postiz Docker Compose](https://github.com/gitroomhq/postiz-app/blob/main/docker-compose.yaml)、[R2 签名链接](https://developers.cloudflare.com/r2/api/s3/presigned-urls/)、[R2 定价](https://developers.cloudflare.com/r2/pricing/)、[Workers 限制](https://developers.cloudflare.com/workers/platform/limits/)；各可用性以实际技术验证为准。

## 8.6 云服务分工、免费测试与生产升级

### 架构决策与边界

- Cloudflare：统一负责 DNS/CDN/WAF、前端、后端托管、R2 私有素材存储及任务运行；按源码兼容性使用 Workers、Containers 和所需的 Cron/Queues/Workflows，不重复部署任务引擎。
- Supabase 仅用于线上版：托管 PostgreSQL 主数据和 Supabase Auth。线上首发支持 Google OAuth 登录和邮箱注册、验证与重置；Docker 版用底座的本地账号体系，不依赖 Supabase Auth。Google 登录 PostMovo 仅请求身份所需 scope，与 YouTube 上传授权独立；分别配置 OAuth 客户端、回调白名单、授权与撤销。后端验证会话/JWT 签名、issuer/audience/有效期并查工作区成员关系；开源客户端可配置 PostMovo 托管 API，而非共享云数据库管理凭据。认证实现适配底座接口，避免维护两套身份体系。
- Supabase PostgreSQL 是唯一云端业务数据库；Cloudflare Workers 在需要数据库连接池时使用 Hyperdrive。内部 staging/管理入口实施独立访问控制。
- 源码复用与上线验证：本地容器配合云端免费服务完成开发测试，云端后端验证休眠/重启后调度唤醒、任务租约恢复、大文件上传、出站成本、数据库驱动与运行时限制。保留底座已有成熟任务机制，只实现缺失能力；不得同时运行两套实际投递调度。
- R2 只存原始视频/图片；客户端签名直传，发布端按平台要求提供短时可取 URL 或用流式/分段上传会话。不得以 Workers 免费请求体限制为理由将整段视频加载到内存，不做剪辑、转码、压缩、合成，不引入内置 AI/模型服务。

### 免费额度（2026-12-16 查询，按官方最新价格为准）

| 服务 | 免费额度/限制 |
| --- | --- |
| Cloudflare Workers | 100,000 请求/天；每次调用 CPU 10ms；静态资源按其适用规则 |
| Cloudflare R2 Standard | 10 GB-month 存储；Class A 100 万次/月、Class B 1,000 万次/月；公网出站免费；需开通 R2，超额计费 |
| Cloudflare Queues | 10,000 操作/天；免费队列留存 24 小时；消息仅传任务 ID/元数据，不传视频 |
| Cloudflare Workflows | 3,000 步骤/天；请求额度与 Workers 共享，CPU 10ms/调用 |
| Cloudflare Hyperdrive | 100,000 数据库查询/天（仅 Workers 适配路线） |
| Cloudflare Containers | 免费套餐不可用；Workers Paid $5/月起，按 CPU、内存、磁盘实际运行另计 |
| Supabase Free | 2 个活跃免费项目；每项目数据库 500MB、共享 CPU、500MB RAM |
| Supabase Auth | 50,000 MAU/月；支持 Google 登录及邮箱认证 |
| Supabase Edge Functions | 500,000 调用/月；免费最长 150 秒、付费 400 秒、CPU 2 秒、内存 256MB；不承担长时间完整媒体发布 |
| Supabase 出站 | 5GB/月，另有缓存出站 5GB；文件存储 1GB（本项目素材用 R2） |

### 分阶段预算（不含已注册域名、外部供应商、邮件及支付等费用）

| 阶段 | Cloudflare | Supabase | 基础预算/月 |
| --- | --- | --- | --- |
| 本地开发与集成测试 | Free（本地运行 Go/Docker） | Free | $0（在免费额度内） |
| 云端内部测试 | Free Workers（仅兼容时）；Go 容器需 Paid | Free | $0 或 $5 起，容器用量另计 |
| 正式线上版 | Workers Paid | Pro（25 美元起） | $30 起，容器、R2、超额资源等另计 |

Supabase Free 低活跃 7 天可能暂停，无自动每日备份；测试使用独立项目和非生产账号，定期导出。正式商用使用 Supabase Pro（8 GB 磁盘、7 日每日备份、100,000 MAU，按使用量计费），制定加密异地备份、恢复演练与恢复目标，必要时评估额外付费 PITR。开发阶段不预购独立服务器；监控额度及实际开销，上传和任务设置租户配额及告警。正式预算需经过压测和计量，不把基础月费当成总成本上限。

官方依据：[Workers 定价](https://developers.cloudflare.com/workers/platform/pricing/)、[R2 定价](https://developers.cloudflare.com/r2/pricing/)、[Containers 定价](https://developers.cloudflare.com/containers/platform/pricing/)、[Queues 定价](https://developers.cloudflare.com/queues/platform/pricing/)、[Workflows 定价](https://developers.cloudflare.com/workflows/reference/pricing/)、[Supabase 定价](https://supabase.com/pricing)、[Google 登录](https://supabase.com/docs/guides/auth/social-sign-in/auth-google)、[Supabase 备份](https://supabase.com/docs/guides/platform/backups)、[D1 与数据库连接](https://developers.cloudflare.com/workers/databases/connecting-to-databases/)。

# 11. 安全、可靠性和部署

- Secrets 服务端环境/密钥管理加密，严禁进 git、日志、前端；OAuth state/PKCE（适用时）、回调 HTTPS/防 CSRF、最小 scope、token 刷新并发锁、撤销/删除、定期审计。
- 媒体私有存储；签名 URL 短期有效，只供合法目标/指定资源，避免泄漏；验证 MIME/魔数、容量、可支持 codec；防 SSRF、恶意文件、限速；素材不擅自删除或公开。
- UTC 储存，按 IANA 时区显示与输入；北京时间 Asia/Shanghai UTC+8；欧美用户采用实际当地时区，明确 DST 跳过/重复时刻；重复任务每轮产生独立幂等记录。
- 可观测性：任务关联 ID、租户与平台脱敏日志、远端错误分类、延迟/失败/待核对监控、不在日志中输出 token。Worker 重启/容器异常时恢复；生产队列与数据库备份、回滚策略及独立 staging。
- 开发使用隔离的本地 Compose 环境与 Cloudflare/Supabase 测试资源，按所选底座隔离端口、数据库、任务队列、卷和网络；不覆盖现有账号或排程。公网 HTTPS 回调仅开放隔离 staging 必需的路径，NAS 不作为生产服务器。生产采用 Cloudflare + Supabase。
- 交付 Docker 部署说明、密钥配置模板（无真实 key）、升级/迁移与回滚步骤、版本/commit、功能矩阵和测试证据。未经要求不直接推主分支、合并或部署现有 NAS。
