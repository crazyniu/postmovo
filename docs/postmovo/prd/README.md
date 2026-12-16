# PostMovo｜多平台社媒发布 SaaS · 开源自部署、API/MCP 与完整 PRD

> 2026-12-16 从 Notion 导出整理进仓库（V1.9）：子页面改为本目录下的文件，页面间链接改为相对路径，正文未改。

版本：V1.9｜2026-12-16｜线上 Cloudflare + Supabase、开源纯 Docker、统一发布 API/MCP；源码底座待选

**产品名称：PostMovo**

**品牌主域名：[postmovo.com](http://postmovo.com)**（用户已确认注册完成；DNS、HTTPS 和正式部署未验证）

<aside>
🎯

PostMovo 是面向欧美市场的多平台社媒发布与排程 SaaS，不是只卖 API。线上客户后台的功能和 UI 参考 Zernio，官网首页 UI 参考 Postiz；源码底座尚未选定，OpenPost 和 Postiz 仅供选型对照；不要求采用任一项目。产品支持同平台多账号、素材库、文案与预览、草稿、日历、批量发布和投递结果；外部 AI 通过我方 MCP 调用。先交付线上版，纯 Docker 自部署版放到最后开发，支持自带平台应用直连或使用 PostMovo API Key 走托管发布。不做剪辑、转码、生视频或内置 AI 对话。

</aside>

## 产品与开发

[01｜产品定位、核心功能与多账号](01-product-positioning.md)

[02｜统一 REST API、MCP 与本地部署接入](02-rest-api-mcp.md)

[03｜支持平台与官方应用申请](03-platforms-and-app-reviews.md)

[04｜开源二次开发、系统架构与安全部署](04-architecture-and-deployment.md)

[05｜商业模式、Paddle 与费用控制](05-business-model-paddle.md)

[06｜测试验收、发布阶段与待确认决策](06-acceptance-and-release.md)

## 市场与竞品

[07｜竞品研究：收入对照与核心竞品](07-competitors-revenue.md)

[08｜竞品研究：其他平台与测试供应商](08-competitors-other.md)

## Postiz 专项研究与推广

[09｜Postiz 专项：逐月收入与发展历程](09-postiz-history.md)

[10｜Postiz 推广复盘与我们的获客方案](10-postiz-growth-and-acquisition.md)

## 已确定的核心方向

- 线上部署固定为 Cloudflare + Supabase，不另购独立服务器：Cloudflare 承载入口、后端运行、调度入口和 R2 素材；Supabase 承载托管 PostgreSQL 与 Google/邮箱登录。容器兼容性及成本以上线验收为准。
- 开源版最后开发，不是线上首发条件。纯 Docker Compose 自带本地应用、数据库、素材卷和必要任务组件。发布可选自带应用凭据由本地执行，或用 PostMovo API Key 由云端执行；后续 Docker 版另可选接入用户自己的 Composio；线上先预留通道和任务边界。
- 渠道规划：P0 YouTube、Instagram、Facebook、TikTok；P1 Threads、LinkedIn、Pinterest、Bluesky、X（成本与审核达标）；P2 Snapchat、Reddit、Google Business Profile、Telegram、Discord、Mastodon、可选 Slack。具体竞品覆盖与逐渠道约束见 03；未审核通过不开放。
- 同平台可绑定多个账号，每个账号可发布不同素材；用户或外部客户端提供文案与目标，按平台要求确认，由后台即时或定时执行。
- 网站订阅采用 Paddle：普通渠道按账号收费，试用最多 2 个账号，付费试跑价每账号每月 5 美元；付费普通渠道不设固定月发帖数。X 只给付费用户，含在订阅里、不另收费，设单独月度额度。暂不考虑国内渠道。
- 首发响应式 Web；对外 REST API、MCP、托管 OAuth、API Key、Webhook、投递状态和用量纳入首发。播放/互动分析后置。正式渠道使用我方获批的官方应用；线上环境的 Composio/Zernio 仅用于隔离测试，Post for Me 仅作 API/MCP 参考。上线许可合规和对外价格参数见 06；完整内部运营界面后置，首发保留可审计的最小运营能力。

开发仓库和 Issue 追踪入口待确认，已删除的旧仓库不作为现行进度来源。第一项为候选源码和运行兼容性验证；详细需求及验收见各子文档。

[11｜竞品功能与收费深度对比（13 款独立档案）](11-competitor-comparison.md)

[12｜各平台开发者应用与审核台账](12-platform-app-ledger.md)

## 官方平台应用进度（2026-12-16）

- YouTube：已创建 Google Cloud 项目 **PostMovo**（项目 ID `postmovo`，编号 `309516610472`）；YouTube Data API v3 已启用，测试网页客户端 PostMovo Web 已创建，完整 Client ID 与密钥保管位置见下方台账。生产回调待定，未提审或发布。
- Meta 已创建 PostMovo 应用（App ID 1664206961218451），已加入 Facebook Pages、Instagram、Threads 三个用例，未提审；X 开发应用 PostMovo 已创建（App ID 33747715），未开通付费调用，OAuth 待真实回调和网站。TikTok 暂缓；LinkedIn、Pinterest、Snapchat 仍待账号步骤；各平台创建项、权限与状态见 [12｜各平台开发者应用与审核台账](12-platform-app-ledger.md)。
