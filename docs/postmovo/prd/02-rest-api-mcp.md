# 02｜统一 REST API、MCP 与本地部署接入

所属项目：[PostMovo｜多平台社媒发布 SaaS · 开源自部署、API/MCP 与完整 PRD](README.md)

# 6. 对外 REST API、MCP 与本地部署接入（P0）

## 6.1 产品定位与调用模式

本章节定义完整社媒发布 SaaS 的开放能力，不代表产品仅销售 API。线上版提供完整账号、内容、日历和排程管理；开源版以 Docker Compose 独立运行，可按需接入我方托管发布 API。仍不提供内置 AI 对话、LLM、自动文案生成、视频剪辑或视频生成。外部 AI/Agent 决定内容并调用我方 MCP；开发者、自部署客户端、n8n 等直接调用 REST API；两者使用同一业务服务、权限、额度与审计机制。任何客户端都不能读取社媒原始 Token 或应用 Secret。

| 入口 | 调用链 |
| --- | --- |
| 托管 API | 用户或第三方应用 → 我方统一 REST API → 投递队列 → 自有官方社媒应用 |
| 外部 AI | 用户 → Claude/ChatGPT 等兼容 MCP 客户端 → 我方 MCP → 同一 REST 业务服务 |
| 自部署（后续）：托管 | Docker 客户端配置 PostMovo Base URL 和 API Key → 我方云端 OAuth、队列和发布；已受理任务不依赖 NAS 在线 |
| 自部署（后续）：自带应用 | 用户在 Docker 填自己申请的官方应用凭据 → 本地 OAuth、队列与发布；按平台要求配置回调，发帖时 Docker 需在线；不调用 PostMovo 托管 API |
| 自部署（后续）：可选 Composio | 用户配置自己的 Composio 凭据，本地 Docker 到点调用其支持的工具；托管 API Key 与 Composio Key 不通用，不计入 PostMovo 云端额度 |
| 开发测试 | 隔离测试环境 → Composio/Zernio 适配器；不允许生产 fallback |

使用托管通道的本地客户端无需申请平台应用或持有平台密钥；用户在我方托管授权页登录其真实社媒账号。API Key 是我方服务的租户级凭证，不是社媒 API Key 或授权同意的替代品。托管服务须持续在线，离线时不能提交新的托管任务，但本地草稿照常保存；已接受的定时任务由云端执行。本地部署客户端的发放、许可与平台审核合规需正式上线前验证，不承诺可直接替换现有 Postiz API 或无条件转售平台权限。

## 6.2 REST API 功能合同（建议 v1 路径，开发前冻结 OpenAPI）

| 方法与路径 | 输入与输出/验收 |
| --- | --- |
| GET /v1/platforms | 返回平台、已开放能力、媒体限制、必要选项、授权要求及审核状态；未开放平台不得接单 |
| POST /v1/auth-sessions | 平台、允许的 callback、客户端关联 ID；返回短时 connect URL/session ID；用户浏览器完成官方 OAuth |
| GET /v1/auth-sessions/:id | 返回 pending/connected/failed/expired、可选择目标及错误；不返回 Token |
| GET /v1/accounts | 分页查询账号、平台、真实名称/头像、稳定 account ID、权限、连接状态、适用能力 |
| DELETE /v1/accounts/:id | 断开指定账号；暂停或取消未提交投递、保留历史；支持重新授权 |
| POST /v1/media/uploads | 文件类型、大小、校验摘要；返回短时上传会话、asset ID；上传完成再验证 |
| POST /v1/media/import | 用户明确指定 HTTPS 素材 URL；校验下载权限、类型、大小、SSRF 与重定向，异步入库 |
| GET /v1/media/:id | 返回上传/处理中/可用/失败、格式时长尺寸与有效性；禁止跨租户素材引用 |
| POST /v1/posts/validate | 逐目标校验账号、媒体、字段、隐私、披露、发布时间及配额；返回预览、错误与所需确认；无实发副作用 |
| POST /v1/posts | 接收目标列表、每目标 media IDs、标题/正文/标签、平台选项、立即或指定时间、批准凭证（适用）；返回 post ID、每目标 delivery ID 及初始状态，异步发布 |
| GET /v1/posts 与 GET /v1/posts/:id | 分页及按状态/账号/平台/时间筛选；返回各目标进度、官方远端 ID/链接（如有）、失败分类和可重试性 |
| PATCH /v1/posts/:id | 修改未提交任务的素材、选项或时间；版本校验，变更后按平台要求重新确认；已提交目标不可覆盖 |
| POST /v1/posts/:id/cancel | 取消未提交目标，已提交目标明确返回无法保证撤回；记录各目标状态 |
| POST /v1/deliveries/:id/retry | 仅对确认未发布、可安全重试的单个目标操作；不得重试已成功或未知结果 |
| GET /v1/usage | 返回账号权益、媒体/频率限制与独立 X 用量（计费周期、已预留、剩余及重置时间）；普通付费渠道不返回固定月帖数配额 |
| POST/GET/DELETE /v1/webhooks | 创建、查询、删除回调订阅；发送签名事件，支持密钥轮换、重放防护、指数退避；事件按 ID 去重 |

发布请求应允许同一视频发至多平台，以及同平台多个账号分别指定不同素材、标题、可见性与计划时间。使用明确账号 ID，不允许默认猜测；例如 targets=[{account_id:"yt_A",media_ids:["asset_A"],caption:"..."},{account_id:"ig_B",media_ids:["asset_B"],caption:"..."}]。时间使用 ISO 8601（含时区），服务端统一 UTC；立即发布也进入可靠队列。客户端提供所有必要内容，我方不生成或改写文案。

## 6.3 API 安全、错误、幂等和交付规则

- API Base URL 规划为 [https://api.postmovo.com/v1，MCP](https://api.postmovo.com/v1%EF%BC%8CMCP) 入口规划为 [https://mcp.postmovo.com（具体协议路径随实现冻结），另提供独立](https://mcp.postmovo.com%EF%BC%88%E5%85%B7%E4%BD%93%E5%8D%8F%E8%AE%AE%E8%B7%AF%E5%BE%84%E9%9A%8F%E5%AE%9E%E7%8E%B0%E5%86%BB%E7%BB%93%EF%BC%89%EF%BC%8C%E5%8F%A6%E6%8F%90%E4%BE%9B%E7%8B%AC%E7%AB%8B) sandbox/staging；客户端可配置 base URL、API Key，支持轮换。Key 只展示完整一次、持久化存储摘要、支持名称/到期/撤销/按工作区与权限限定、调用日志与最近使用时间；服务器校验每次调用。公开第三方客户端不得把高权限长期 Key 硬编码或发给终端用户；多用户应用须使用自身后端、独立租户授权或受限凭证。
- 权限最小化：accounts:read/connect、media:write/read、posts:read/write、publish、usage:read、webhooks:manage 等；发布权限与 OAuth 同意分别检查。必要确认由调用方展示真实账户、素材、隐私、披露、时间，再提交可验证授权；平台明确要求的交互不得跳过。
- 统一 HTTP/JSON 响应，包含 request_id、错误 code、message、field、retryable、platform_error（脱敏）等。400/422 参数或能力不匹配；401 凭证无效；403 权限或租户不符；409 幂等冲突/版本不一致；429 配额/速率受限并提供合理 Retry-After；5xx 暂时故障。跨租户资源按安全策略返回 404/403，不泄漏存在性。
- 创建与重试支持 Idempotency-Key，同租户同 Key 同请求返回原结果，不同请求返回冲突；网络超时不盲目重新提交。每目标单独持久化投递、平台处理 ID 与最终结果；部分失败不影响成功目标，远端结果不明标 needs_reconciliation。HTTP 接收成功不等于发布成功。
- 回调事件：account.connected/disconnected、media.ready/failed、delivery.published/failed/needs_reconciliation、post.completed；event_id、时间戳、post_id、delivery_id、状态，无 Token；至少一次投递，客户端去重，轮询可补偿。
- 对外提供 OpenAPI 规范、英文快速入门、curl/TypeScript/Python 示例、错误码、限额、平台差异、OAuth 回调说明和版本兼容策略；SDK 优先由规范生成，避免重复造轮子。

## 6.4 MCP Server（首发能力）

MCP 只包装上述确定性 API，不内置模型或 Agent。提供托管 HTTPS MCP，并评估可本地运行的轻量 MCP 客户端/代理；记录支持的传输和认证方式，兼容客户端以实际验证为准。远程 MCP 优先采用用户绑定的受限授权；本地模式从环境变量读取用户 API Key，不在日志或工具结果回显。

| 工具 | 功能 |
| --- | --- |
| list_platforms / list_accounts | 查询能力及已授权账号 ID |
| create_connection / get_connection_status | 获取授权 URL、查询连接结果（用户外部完成 OAuth） |
| create_upload / import_media / get_media | 获取受控上传链接、导入用户提供的 URL、查看素材就绪状态 |
| validate_post / create_post | 校验目标与必要用户同意、提交立即/定时发布；不得猜账号或隐私设置 |
| list_posts / get_post / get_delivery_status | 查询计划及实际投递结果 |
| update_post / cancel_post / retry_delivery | 受限修改、取消、单目标安全重试 |
| get_usage | 查看额度和消费 |

发布工具明确标记有外部写入副作用，需要调用者明确授权；无发布权限/缺平台必要确认时拒绝，不因 AI 调用绕过限制。大文件不直接塞入 MCP 文本：使用上传会话或受控媒体 URL，验证完成后使用 asset ID。所有 MCP 请求沿用 API 鉴权、幂等、审计与计费。

## 6.5 用户授权、目标选择与发布确认

- 托管 OAuth 在我方 HTTPS 页面完成。若一次授权返回 A/B 两个目标，须在页面明确选择 B 后才生成 B 的发布连接；调用方只能查询结果，不能凭账号名猜测或自动绑定 A。
- 对要求明确确认的平台，REST/MCP 先校验并返回预览及我方确认页面；用户核对真实账号、素材、文案、可见性、披露和时间后，由服务端生成并验证与工作区、每个投递目标、内容版本绑定的限时确认凭证。关键参数变化或凭证过期须重新确认；相同请求可幂等重放，不重复发布。
- Docker 版经出站 API 查看授权和任务结果，不要求用户向公网开放 NAS。Webhook 可用于可达接收端，不可达时用轮询或重连补查。

## 6.6 验收

- 外部 MCP 客户端无需我方 AI 对话界面，可独立完成账号发现、素材录入、校验、授权提交、查状态和取消流程；本地开发机器与远程调用使用同一云服务。
- 使用沙箱/mock 验证全部 API 合同、错误、租户隔离、撤销、并发、幂等、回调签名及部分失败；测试不实际发公开视频，真实平台验收需明确授权。
- API 与 MCP 同一发布请求得到一致结果和相同额度消耗；相同幂等键不会重复计费或重复发布。

参考：[Post for Me — 社媒 API](https://www.postforme.dev/social-media)、[MCP 指南](https://www.postforme.dev/resources/let-ai-post-for-you)。其托管发布模式作为本产品 API/MCP 能力对标；客户后台功能/UI 参考 Zernio，官网首页 UI 参考 Postiz；不使用 Post for Me 生产代理服务。
