# 实习能量站

「实习能量站」是面向业务部校招实习生培养的 AI-HR Demo。当前版本定位为 **AI 驱动的实习生过程评价、带教协同与人才池转化平台**，服务实习生、导师、HR、招聘四类角色，把任务交付、导师阶段评分、HR 观察、AI 证据抽取、风险干预、校准会和人才池决策串成一个可演示、可落地的协同工具。

当前版本在稳定前端 Demo 基础上新增了轻量 Go 后端：Go + Gin + GORM + SQLite，支持密码登录、GitHub OAuth、JWT HttpOnly Cookie、RBAC 角色鉴权、审计日志、提交周报、提交交付物、导师阶段评价、HR 观察评价、校准会、人才池操作、角色动作中心和招聘查看过程证据链。后端内置确定性评估规则，用户动作会触发风险、适岗度、综合评价、证据链和 HR 看板重算；AI API 只负责理解文本、生成建议、追问和评价草稿，不直接决定风险、评分或录用结论。前端会优先请求后端 API，后端不可用时自动 fallback 到现有静态数据。

## 项目定位

- 实习生：查看岗位 30/60/90 天成长路径，提交周报、自评分和真实工作交付物，可请求导师支持、记录学习目标或申请复评。
- 导师：评价交付物，提交 1-5 分阶段评分，确认反馈，并可安排 1v1、要求返工、请求 HR 协同。
- HR：看整体风险、评价完成率、HR 观察评分、校准会、跟进状态和 AI 干预建议，可要求导师补评、安排融入访谈、标记校准待办。
- 招聘：查看综合评价、适岗证据、人才池状态、决策记录、面谈问题和复评时间，可安排面谈、请求业务复评、设置复评提醒。

核心闭环：实习生提交任务和交付物 → 导师评价工作表现 → HR 观察融入和成长风险 → AI 汇总过程证据并提示矛盾 → 招聘 / HR 决定是否进入人才池 → 所有决策留痕，可复盘。

所有 AI 输出均在界面和 API 中明确标注“辅助参考、人工确认”。当前 Prompt Version 为 `ai-hr-v2`：LLM 只做非结构化文本理解、信号抽取、追问和建议生成；规则引擎负责风险等级、适岗分、风险惩罚和人才池标签；AITrace 记录 provider、model、promptVersion、耗时与 fallback 状态。

评分机制已升级为 **Scorecard v4：证据化 Rubric 评分**。系统参考开源评分系统的多 checks 思想，把风险、适岗、置信度拆成独立检查项，每项展示权重、0-10 分、证据、数据来源和置信度；风险保护线避免历史高分或已缓解状态覆盖新出现的迷茫、低自评和求助信号；confidence 低时不会给“强推荐”或“绿色无风险”的过度确定结论。

新增综合评价机制把最终过程建议拆成四类来源：导师工作评价 40%、工作交付物质量 25%、HR 观察评价 20%、AI 过程信号 15%。系统输出 `Performance Score`、`Potential Score`、`Fit Score`、`Talent Pool Suggestion`、证据摘要、评分矛盾提醒、缺失证据和 confidence score。信息不足时不能强推荐进入人才池。

## 适岗度算法说明

系统中的适岗度不是由大模型直接打分，而是由 Go 后端的 Scorecard 规则引擎计算。DeepSeek / LLM 只负责读取周报、导师观察和过程证据，抽取迷茫、主动性、沟通、业务理解等信号，并生成摘要、追问和面谈问题；最终分数、风险等级、人才池建议都由确定性规则和人工确认流程决定。

招聘端的 `FitAnalysis.fit` 采用 6 个 Fit Rubric 维度加权：

| 维度 | 权重 | 主要依据 |
| --- | ---: | --- |
| 任务完成度 | 22% | 任务完成率、当前阶段、30/60/90 天成长路径 |
| 学习敏捷度 | 18% | 主动复盘、补充资料、优化信号、导师确认反馈 |
| 沟通协作 | 16% | 是否主动澄清问题、会议表达、协作反馈、是否只表达迷茫但缺少具体卡点 |
| 业务理解 | 16% | 是否能把岗位任务连接到业务目标；产品看用户/指标/需求，研发看模块/代码/稳定性，销售看客户/线索/转化 |
| AI 协作能力 | 12% | AI 使用率、周报中是否体现 AI 辅助检索、复盘、需求拆解、代码辅助或客户分析 |
| 反馈吸收情况 | 16% | 导师确认反馈、HR 跟进状态、后续行动证据 |

每个维度先得到 `0-10` 的 Rubric 原始分，再换算为百分制加权分：

```text
fitBaseScore = Σ(rawScore / 10 * weight)
```

之后根据风险状态扣分：

```text
fitScore = fitBaseScore - riskPenalty
```

风险惩罚规则：

| 风险状态 | 扣分 |
| --- | ---: |
| 绿色 | 0 |
| 黄色 | -3 |
| 橙色 | -8 |
| 红色 | -15 |

如果最新周报出现新的强风险信号，还会加入风险新鲜度惩罚：

| 最新风险强度 | 额外扣分 |
| --- | ---: |
| medium | -3 |
| high | -6 |
| critical | -10 |

总风险惩罚最多扣 20 分。若后续出现积极证据，例如最新周报主动复盘、导师已确认反馈、HR 在最新风险之后完成沟通或缓解，系统会适度降低风险惩罚，但红色风险不会被一次沟通直接清零。

HR / 招聘端的综合评价 `EvaluationSummary.fitScore` 更偏人才池转化视角，综合考虑：

```text
综合 Fit =
岗位能力匹配 35%
+ 任务交付稳定性 25%
+ 沟通协作 15%
+ 业务理解 15%
+ 风险扣分项 10%
```

其中岗位能力匹配当前主要由业务理解和岗位关键词命中度承载。这个设计用于 Demo 中解释“适岗不是一次文本判断”，而是由任务、周报、导师反馈、HR 观察、交付物和风险状态共同决定。所有适岗结论均为过程数据辅助，不代表最终录用结论。

## 当前版本亮点

- **HeroUI 前端体验**：核心按钮、卡片、标签、进度条和动作入口已接入 HeroUI + Tailwind CSS v4，保留绿色、米色、深色侧边栏的业务工具风格。
- **交付物内置文档**：实习生提交交付物后，即使没有外部链接，也可点击“查看交付物文档”，打开内置表格文档，展示交付信息、正文、自我复盘和导师评价检查表。
- **角色动作中心**：四类角色不只“看数据”，还能写入动作。实习生可请求导师支持，导师可安排 1v1，HR 可要求补评，招聘可安排面谈；动作会写入 `EvidenceEvent` 并刷新综合评价。
- **HR 待确认队列**：HR 工作台不是只处理单个高风险人员，而是按风险、待跟进状态和反馈缺口形成待确认队列，可逐个切换观察评价与校准。
- **Scorecard + 人评综合评价**：系统同时展示风险 Rubric、适岗 Rubric、置信度、证据缺口、评分矛盾提醒和人工确认口径。

## 本地运行

只看稳定前端：

```bash
npm install
npm run dev
```

启用 Go 后端增强闭环：

```bash
npm install
npm run server:dev
```

另开一个终端启动前端：

```bash
npm run dev
```

默认打开后先进入登录页。可使用密码登录或评委快捷登录；管理员演示账号可切换四角色并使用「3 分钟评委演示路线」。若后端连接成功，页面顶部显示「后端 API 已连接」；否则显示「静态数据 fallback」并保留静态演示能力。

Demo 账号：

- 实习生：`intern@example.com` / `demo123`（陈知予，绑定首位实习生）
- 导师：`mentor@example.com` / `demo123`
- HR：`hr@example.com` / `demo123`
- 招聘：`recruiter@example.com` / `demo123`
- 管理员：`admin@example.com` / `demo123`

录制视频或现场演示前，建议先点击顶部「重置演示数据」。它会调用 `POST /api/demo/reset`，清空演示过程写入的周报、反馈、AI 洞察、过程证据和干预状态，并重新生成 20 名模拟实习生。后端不可用时，前端仍可用静态数据完整演示。

## 录屏稳定模式

如果要录 3 分钟演示视频，建议不要用 `npm run dev` 录制。开发模式有 HMR，修改文件或后端运行时文件变化时可能触发页面刷新。当前 `vite.config.js` 已忽略 `server/**`、`dist/**`、`docs/**`、`.waylog/**`，但最稳方式仍是使用生产预览：

```bash
npm run build
npm run preview -- --host 0.0.0.0 --port 5173
```

另开终端启动后端：

```bash
npm run server:dev
```

录屏前检查：

- 用 `admin@example.com / demo123` 登录。
- 点击「重置演示数据」。
- 确认顶部显示「后端 API 已连接」或「真实 AI 已启用」。
- 若要展示真实模型调用，确保 `.env` 中 `AI_ENABLED=true` 且已配置后端 `AI_API_KEY`。

如果页面录制时仍然偶发刷新，按下面顺序排查：

1. 确认录屏使用的是 `npm run preview`，不是 `npm run dev`。
2. 录屏期间不要保存源码、README 或 docs 文件。
3. 不要让后端把 SQLite、日志或临时文件写进 `src/` 目录。
4. 后端单独运行在 `8080`，前端预览单独运行在 `5173`。
5. 浏览器只打开一个演示页签，避免多个页签同时请求重置数据。

## 构建

```bash
npm run build
npm run server:test
npm run server:build
```

前端构建产物生成在 `dist/` 目录。后端构建会在 `server/` 下生成本地二进制，可按部署平台需要处理。

## 真实 AI 配置

真实 AI 只在 Go 后端调用，前端不会读取或暴露模型密钥。请在本地 `.env` 中配置，不要写入源码或 README：

```env
AI_ENABLED=true
AI_PROVIDER=deepseek
AI_BASE_URL=https://api.deepseek.com/v1
AI_API_KEY=你的后端模型密钥
AI_MODEL=deepseek-chat
AI_FALLBACK_ENABLED=true
```

启动后端：

```bash
npm run server:dev
```

判断是否走到真实 AI：

- 周报提交后的「AI 推理过程」底部应显示 `deepseek / deepseek-chat · 真实 AI 已启用 · xxxms`。
- 导师反馈草稿顶部应显示 provider、model 和耗时。
- 如果显示「本地规则 fallback」，通常是 `.env` 未加载、`AI_ENABLED` 不是 `true`、密钥缺失、网络超时或模型返回非 JSON。此时 Demo 仍可运行，但录屏里不要强调真实 AI 调用。
- 即使启用真实 AI，风险等级、适岗分、人才池结论仍由规则引擎和人工确认流程决定，模型只负责信号抽取、追问、建议和草稿生成。

## 后端 API

后端统一前缀为 `/api`，关键接口包括：

- `GET /api/health`
- `POST /api/auth/login`
- `POST /api/auth/logout`
- `GET /api/auth/me`
- `POST /api/auth/demo-login`
- `GET /api/auth/github/start`
- `GET /api/auth/github/callback`
- `POST /api/demo/reset`
- `GET /api/interns`
- `GET /api/dashboard/hr`
- `POST /api/weekly-reports`
- `POST /api/mentor-feedbacks/draft`
- `PATCH /api/mentor-feedbacks/:id/confirm`
- `PATCH /api/interventions/:id/status`
- `GET /api/interns/:id/fit-analysis`
- `POST /api/interns/:id/actions`
- `GET /api/interns/:id/evaluation-summary`
- `GET /api/interns/:id/artifacts`
- `POST /api/interns/:id/artifacts`
- `PATCH /api/artifacts/:id/review`
- `GET /api/interns/:id/mentor-reviews`
- `POST /api/interns/:id/mentor-reviews`
- `POST /api/interns/:id/mentor-reviews/draft`
- `GET /api/interns/:id/hr-reviews`
- `POST /api/interns/:id/hr-reviews`
- `GET /api/talent-pool`
- `GET /api/interns/:id/talent-pool`
- `POST /api/interns/:id/talent-pool/decision`
- `POST /api/interns/:id/calibrations`
- `GET /api/interns/:id/calibrations`
- `POST /api/calibrations/:id/comments`
- `PATCH /api/calibrations/:id/complete`

闭环行为：

- 提交周报会识别迷茫/求助/主动复盘信号，写入过程证据，并返回 `updatedIntern` 和实时 `fitAnalysis`。
- 周报提交会返回 `aiSignals`、`aiTrace`、证据引用、置信度、不确定性说明和追问问题，前端展示“AI 推理过程”和“AI 能力证明”。
- 周报提交、HR 干预建议和招聘适岗分析会返回 `scorecard`，包含 `riskChecks`、`fitChecks`、`confidenceChecks`、`guardrails` 和 `calibrationNotes`。
- 导师确认反馈会把 `followUpStatus` 更新为“已沟通”，重置反馈间隔，并沉淀“导师已确认反馈”证据。
- HR 标记“已沟通 / 已缓解 / 待跟进”会同步实习生状态、刷新 HR dashboard，并按规则适度影响风险分。
- 招聘适岗度实时聚合任务、周报、导师反馈、干预状态和过程证据，返回维度拆解、风险惩罚、风险新鲜度惩罚和 confidence score。
- 角色动作中心会把实习生请求支持、导师安排 1v1、HR 要求补评、招聘安排面谈等动作写入 `EvidenceEvent`，并刷新综合评价。
- 提交工作交付物会写入 `WorkArtifact` 和过程证据，导师可评价交付质量、完整性、业务理解和可复用价值。
- 导师阶段评分会写入 `MentorReview` 与 `ReviewDimensionScore`，成为综合评价中权重最高的人评证据。
- HR 观察评价会写入 `HRReview`，补充组织融入、稳定性、成长趋势、风险可干预性和转化价值。
- 招聘 / HR 的人才池动作会写入 `TalentPoolRecord` 和 `TalentPoolDecision`，记录操作人、原因、证据和复评时间。
- HR 可发起 `CalibrationSession`，导师 / HR / 招聘写入校准意见，完成后形成最终人才池状态。

前端环境变量示例见 `.env.example`：

```env
VITE_API_BASE_URL=http://localhost:8080/api
APP_ENV=development
FRONTEND_BASE_URL=http://localhost:5173
ALLOW_ORIGIN=http://localhost:5173
JWT_SECRET=
JWT_EXPIRES_HOURS=24
COOKIE_SECURE=false
DEMO_AUTH_ENABLED=true
GITHUB_CLIENT_ID=
GITHUB_CLIENT_SECRET=
GITHUB_REDIRECT_URL=http://localhost:8080/api/auth/github/callback
AI_ENABLED=false
AI_PROVIDER=deepseek
AI_BASE_URL=https://api.deepseek.com/v1
AI_API_KEY=
AI_MODEL=deepseek-chat
AI_TIMEOUT_SECONDS=20
AI_FALLBACK_ENABLED=true
```

AI 调用只发生在 Go 后端，前端不会暴露 API Key。`AI_ENABLED=false` 或调用失败时，系统自动使用本地规则模板，Demo 仍可完整运行。即使真实 AI 可用，系统也不让模型直接决定录用、风险等级或适岗分，最终处理动作由 HR / 导师 / 招聘人工确认。

GitHub OAuth 配置：在 GitHub OAuth App 中设置 callback 为 `http://localhost:8080/api/auth/github/callback`，把 Client ID / Client Secret 分别写入 `GITHUB_CLIENT_ID`、`GITHUB_CLIENT_SECRET`。Client Secret 只在 Go 后端使用，不会返回前端。

角色权限：实习生只能看自己，导师只能看带教对象，HR 可看全局风险和干预状态，招聘可看适岗分析，管理员可切换角色、重置演示数据和查看审计日志。

## 部署建议

推荐部署到 Vercel、Netlify、Cloudflare Pages 或任意静态站点服务。部署命令使用 `npm run build`，发布目录选择 `dist`。Go 后端可部署到 Render / Railway / Fly.io / 自有云服务器，SQLite 文件随服务挂载。正式提交时建议提供稳定前端链接；后端增强可作为加分说明或第二链接。

## 3 分钟演示路径

0. 演示前用 `admin@example.com / demo123` 登录，点击「重置演示数据」，确认顶部显示「后端 API 已连接」。
1. 实习生提交交付物和周报：说明系统不只看文本，还沉淀真实工作证据。
2. 导师评价交付物和阶段表现：提交 1-5 分维度评分，AI 只给草稿和证据建议。
3. HR 查看风险、HR 观察评价和校准会：展示综合评价、评分矛盾提醒和人工确认机制。
4. 招聘执行人才池决策：展示适岗度、Performance/Potential/Fit、过程证据、决策记录和复评时间。

建议讲解口径：

> 这个作品不是单纯的 AI 看板，而是把实习生过程评价拆成“交付物、人评、AI 信号、规则评分、校准和人才池决策”六个环节。AI 负责理解非结构化文本、生成草稿和发现矛盾；导师、HR、招聘保留最终确认权；所有评分都有证据、权重、置信度和操作留痕。

## 提交前验收清单

提交或录屏前建议按顺序检查：

1. `npm run build` 通过。
2. `npm run server:test` 通过。
3. `npm run server:build` 通过。
4. 后端运行在 `http://localhost:8080`。
5. 前端生产预览运行在 `http://localhost:5173`。
6. 管理员账号能登录并切换四个角色。
7. 点击「重置演示数据」后仍有 20 名实习生。
8. 实习生能提交周报和交付物。
9. 导师能生成反馈草稿、查看交付物文档并提交阶段评价。
10. HR 能查看待确认队列、填写 HR 观察评价、发起校准或更新跟进状态。
11. 招聘能查看人才池、综合评价、过程证据并写入人才池决策。
12. 页面顶部显示「后端 API 已连接」；若展示真实模型调用，AI Trace 显示 `deepseek / deepseek-chat · 真实 AI 已启用`。

最终提交材料建议：

- 公网前端链接：必须稳定可访问。
- 后端链接或说明：说明 Go 后端提供登录鉴权、过程证据、AITrace、评分重算和人才池决策能力。
- 方案说明：控制在 1000 字以内，强调问题诊断、四角色协同、AI 工具选型、规则引擎、人评确认和落地可行性。
- 可选 3 分钟视频：按上方演示路径录制，优先展示“用户动作真的改变数据”和“AI 不黑箱裁决”。
