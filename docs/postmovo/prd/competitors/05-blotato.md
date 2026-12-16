# 05｜Blotato：Agent 优先、内容生成与发布 API

# 1. 定位

创作者、自动化运营团队、批量短视频制作方。允许用AI生成素材、管理发布与私信，在外部 Agent 内直接操作。[官网](https://www.blotato.com/)。

# 2. 价格

| 套餐 | 月付 | 账号 | 超额账号/月 | AI图视频积分/月 | 队列 |
| --- | --- | --- | --- | --- | --- |
| Solo | $29 | 5 | $5/个 | 1250 | 200 |
| Team | $97 | 50 | $3/个 | 7500 | 1000 |
| Agency | $197 | 100 | $2/个 | 15000 | 更高，准确值待查 |
| Solo另有3000活跃私信/评论联系人/月（超额$0.02/人）、2个DM自动化账号（额外$9/月）；Team 10000联系人（超额$0.01），更快视频处理；Solo TikTok宣传最高900帖/月。7天绑卡试用：300 AI积分、5账号、最多5条发表、5在队、最多提前7天，不含API/MCP；生成API key会结束试用。旧帮助写60积分，采用新定价页。 [定价](https://www.blotato.com/pricing?cta=site_footer)。 |  |  |  |  |  |

# 3. 功能

- 内容来源可存灵感、链接、文章，改写为社媒帖子/长线程；利用热门模板、语言和品牌设置生成不同网络版本。
- 媒体库与Web编辑器：生成图片、短视频，使用素材库、字幕与ElevenLabs旁白；用户也可上传现有视频。AI素材生成消耗积分，文本写作和发布不按每条收费，但队列容量、平台限额仍适用。
- 发布：选已绑定的目标账号，定时/立即发、内容日历，按平台调整内容并跟踪；同平台多账号按账号计数，Team支持客户自助连接邀请链接。不同目标用不同视频需明确传对应媒体与目标，不凭默认账号。
- 覆盖9社交网络（含TikTok、Instagram、YouTube、Facebook、X、LinkedIn、Threads、Pinterest、Bluesky）及Slack、Discord、Telegram、Google Business；具体网络的媒体、Shorts/Reels类型按 API schema。可查询分析、评论和DM，自动回复、获客，按活跃联系人数计。

# 4. AI/MCP/API

[官方 MCP 仓库](https://github.com/blotato/blotato-mcp)、[发布功能](https://www.blotato.com/social-media-scheduler)。[https://mcp.blotato.com/mcp](https://mcp.blotato.com/mcp) 支持Claude、ChatGPT、Codex等，结合tools列出账号、创建/排程、查分析、回复；有REST API及n8n/Make集成；付费档同级MCP/API权限，不用为每次调度另买积分。视频文件须传服务可获取的媒体/URL，真实本地选择器和任务幂等未核实。

# 5. App与借鉴

官网说mobile friendly，未确认原生App商店。最值得参考API与Agent的一致目标模型、按连接数与AI额度独立计费；AI生成不是必须，DM和自动回复暂不做。
