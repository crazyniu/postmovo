# 08｜Metricool：品牌空间、计划日历及分析

# 1. 定位

以社媒数据分析、可视化排程和运营报告为核心，面向多品牌营销人员、代理商和创作者。[官网](https://metricool.com/)。

# 2. 收费与品牌配额

| 套餐 | 价格（区域与结账周期相关） | 品牌 | 主要差异 |
| --- | --- | --- | --- |
| Free | 0 | 1 | 20帖/月；30天分析；5竞品；不含LinkedIn/X |
| Starter | 官网欧洲年付展示€16/月起；美国官网示例5品牌$18年付折/月或$22月付，10品牌$31或$38 | 5/10 | 不限排程（公平使用）；LinkedIn；PDF/PPT报告、历史、Canva/Drive、额外X |
| Advanced | 美国官网另一公开页$53/月起（周期/地区结账确认） | 15/25/50 | 管理团队/角色、审批、报表模板、API、Data Studio |
| Custom | 报价 | 50+ | 企业需求 |
| 不同官方页面有$20/$36与$18/$31等显示差异，须按地区、周期结账核实，不能直接合并；X每账号另购买add-on，Flows、Advanced Analytics等可另外收费。[定价](https://metricool.com/pricing/)、[美国报价示例](https://metricool.com/social-media-tech/)、[官方档位说明](https://help.metricool.com/plans-add-ons-and-api-access-explained-xux1u)、[高级计划](https://metricool.com/metricool-premium/)。 |  |  |  |

# 3. 功能细节

- Brand 是一个业务/客户容器，每个Brand同一平台只可绑定一个profile，如A/B两个Instagram需建两个Brand。并不等同于每个账号一份订阅。
- Planner：在日历上传图片/视频、写作，选择网络、时间、添加标签，查看最佳时间热图，跨平台版本预览，草稿/审批/已排程状态。网页同帖多个网络共用同一发布时间；不同时间需各自建任务。
- AI Text Generator按主题和要求生成文字，可手动调整；付费AI credits、Canva和Google Drive集成、批量及循环排程（Advanced/Custom）。SmartLinks链接页、评论/私信、分析历史、竞品表现、广告数据及PDF/PPT报表。
- 覆盖Instagram、Facebook、TikTok、YouTube、Pinterest、Threads、Bluesky、LinkedIn、X、Google Business等；四个视频核心平台发布能力与Analytics/广告统计需分开，平台算法推荐音乐及账户授权限制按实际方案。

# 4. AI/MCP与API

所有计划含MCP [https://ai.metricool.com/mcp，仍受计划限额。get_brands选品牌，create_scheduled_post创建，update_scheduled_post改期、文案、附件等；输出可点开的具体日历帖子链接（原生ChatGPT集成版本可能滞后）。可以要求不同平台各自文案/时间，AI建立独立排程，每个独立修改。媒体需要文件直链，不能用YouTube视频页面链接，不必将原始NAS公开；选择受控出站存储。MCP可读取品牌、分析和Planner，目前不能操作Inbox、Autolists、广告活动、SmartLinks；REST](https://ai.metricool.com/mcp%EF%BC%8C%E4%BB%8D%E5%8F%97%E8%AE%A1%E5%88%92%E9%99%90%E9%A2%9D%E3%80%82get_brands%E9%80%89%E5%93%81%E7%89%8C%EF%BC%8Ccreate_scheduled_post%E5%88%9B%E5%BB%BA%EF%BC%8Cupdate_scheduled_post%E6%94%B9%E6%9C%9F%E3%80%81%E6%96%87%E6%A1%88%E3%80%81%E9%99%84%E4%BB%B6%E7%AD%89%EF%BC%9B%E8%BE%93%E5%87%BA%E5%8F%AF%E7%82%B9%E5%BC%80%E7%9A%84%E5%85%B7%E4%BD%93%E6%97%A5%E5%8E%86%E5%B8%96%E5%AD%90%E9%93%BE%E6%8E%A5%EF%BC%88%E5%8E%9F%E7%94%9FChatGPT%E9%9B%86%E6%88%90%E7%89%88%E6%9C%AC%E5%8F%AF%E8%83%BD%E6%BB%9E%E5%90%8E%EF%BC%89%E3%80%82%E5%8F%AF%E4%BB%A5%E8%A6%81%E6%B1%82%E4%B8%8D%E5%90%8C%E5%B9%B3%E5%8F%B0%E5%90%84%E8%87%AA%E6%96%87%E6%A1%88/%E6%97%B6%E9%97%B4%EF%BC%8CAI%E5%BB%BA%E7%AB%8B%E7%8B%AC%E7%AB%8B%E6%8E%92%E7%A8%8B%EF%BC%8C%E6%AF%8F%E4%B8%AA%E7%8B%AC%E7%AB%8B%E4%BF%AE%E6%94%B9%E3%80%82%E5%AA%92%E4%BD%93%E9%9C%80%E8%A6%81%E6%96%87%E4%BB%B6%E7%9B%B4%E9%93%BE%EF%BC%8C%E4%B8%8D%E8%83%BD%E7%94%A8YouTube%E8%A7%86%E9%A2%91%E9%A1%B5%E9%9D%A2%E9%93%BE%E6%8E%A5%EF%BC%8C%E4%B8%8D%E5%BF%85%E5%B0%86%E5%8E%9F%E5%A7%8BNAS%E5%85%AC%E5%BC%80%EF%BC%9B%E9%80%89%E6%8B%A9%E5%8F%97%E6%8E%A7%E5%87%BA%E7%AB%99%E5%AD%98%E5%82%A8%E3%80%82MCP%E5%8F%AF%E8%AF%BB%E5%8F%96%E5%93%81%E7%89%8C%E3%80%81%E5%88%86%E6%9E%90%E5%92%8CPlanner%EF%BC%8C%E7%9B%AE%E5%89%8D%E4%B8%8D%E8%83%BD%E6%93%8D%E4%BD%9CInbox%E3%80%81Autolists%E3%80%81%E5%B9%BF%E5%91%8A%E6%B4%BB%E5%8A%A8%E3%80%81SmartLinks%EF%BC%9BREST) API只Advanced/Custom。 [MCP排程](https://help.metricool.com/schedule-and-edit-posts-through-an-llm-with-metricools-mcp-p8y4b)、[分平台时间](https://help.metricool.com/how-to-schedule-a-post-at-different-times-on-each-network-using-metricools-mcp-8tmhd)、[MCP FAQ](https://help.metricool.com/faqs-about-the-metricool-mcp-1i3w0)。

# 5. App和参考

移动端可排程与AI文本，某些功能仅Web；[iOS](https://apps.apple.com/us/app/metricool/id1072510529)、[Android](https://play.google.com/store/apps/details?id=com.ionicframework.metricool185346)。[移动功能说明](https://help.metricool.com/features-available-in-the-mobile-app-213ni)。值得借鉴返回排程直链、可复核的品牌选择、按网络独立时间。
