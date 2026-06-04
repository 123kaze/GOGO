# 「实习能量站」Go 后端开发需求文档（严格版）

版本：v1.0  
适用对象：Codex / 前端开发 / 后端开发 / Demo 评审准备  
项目定位：腾讯 AI-HR 业务作业四「实习能量站」业务部新人成长导航智能看板  

---

## 1. 是否现在该做后端？

结论：**该做，但只做轻量 Go 后端，不做大而全企业系统。**

当前前端 Demo 已经具备四角色工作台、20 名模拟实习生、评委演示路线、风险证据链、导师反馈、周报总结、招聘适岗分析等核心体验。继续只改前端，边际收益会下降；加入一个轻量 Go 后端，可以把作品从“静态演示”升级为“可运行的业务闭环系统”，更有利于功能完整度、落地可行性和思辨深度评分。

但是，本阶段不建议做复杂登录、真实组织权限、复杂 RAG、微服务、消息队列或线上数据库集群。后端目标是服务 Demo，而不是搭建正式企业级平台。

推荐后端范围：

1. 用 Go 提供 RESTful API。
2. 用 SQLite 持久化 20 名实习生、周报、导师反馈、风险干预、适岗观察。
3. 内置规则型 AI Engine，模拟“周报总结、风险判断、导师反馈、适岗建议”。
4. 预留真实大模型 Provider 接口，但默认不依赖外部 API。
5. 前端从静态 `interns.js` 逐步切换为请求后端接口。
6. 提供一键 seed 数据和本地启动脚本，保证评委或开发者可以快速运行。

---

## 2. 后端建设目标

Go 后端不是为了炫技，而是为 Demo 补齐“数据流转”和“人工确认”闭环。

### 2.1 业务目标

- HR 能看到真实由 API 返回的 20 名实习生总览、风险队列和干预状态。
- 导师提交观察记录后，系统生成反馈草稿，并可确认同步为过程证据。
- 实习生提交周报后，系统生成周报总结、成长建议和是否需要导师支持。
- 招聘查看适岗度时，可以看到来自任务、周报、反馈、干预记录的证据链。
- 所有 AI 结论都必须标注“辅助参考，需人工确认”。

### 2.2 评分目标

- **思辨深度**：体现从“结果评价”转向“过程证据”的 HR 管理逻辑。
- **创意巧思**：保留四角色协同、评委演示路线、风险证据链、AI 解释卡。
- **功能完整度**：前端页面不再只是静态数据，支持提交、生成、确认、状态变更。
- **交互体验**：页面仍然保持稳定、流畅，不因后端复杂化影响演示。
- **落地可行性**：Go + SQLite + REST API，容易本地运行和公网部署。

---

## 3. 严格范围约束

### 3.1 必须做

1. Go 后端服务，可本地启动。
2. SQLite 数据库，首次启动可自动建表和 seed 20 名实习生。
3. API 返回 JSON，字段命名统一使用 camelCase。
4. 提供健康检查接口 `/api/health`。
5. 提供 HR、导师、实习生、招聘四类页面需要的数据接口。
6. 支持提交周报、生成周报 AI 总结。
7. 支持提交导师观察、生成导师反馈草稿、确认反馈。
8. 支持更新 HR 干预状态。
9. 支持获取适岗度证据链和转正观察建议。
10. 所有 AI 生成类接口返回 `disclaimer: "AI 仅作辅助参考，最终结论需由 HR / 导师 / 招聘确认"`。
11. README 写明 Go 后端启动、前端环境变量配置和演示路径。

### 3.2 不要做

1. 不要做复杂账号注册、密码登录、短信登录。
2. 不要做 OAuth、企业微信、LDAP 等企业身份集成。
3. 不要做微服务拆分。
4. 不要引入 Kubernetes、消息队列、Redis、ElasticSearch。
5. 不要强依赖真实大模型 API，避免评委打开失败。
6. 不要把核心数据写死在 handler 里，必须通过 seed / repository 管理。
7. 不要破坏现有前端视觉和四角色演示路线。
8. 不要删除原有 20 名模拟实习生，只能迁移或增强。

---

## 4. 推荐技术选型

| 层级 | 选择 | 理由 |
|---|---|---|
| 后端语言 | Go | 启动快、部署简单、单二进制友好，适合展示落地可行性 |
| Web 框架 | Gin | 文档多、上手快、路由清晰，适合 Demo API |
| 数据库 | SQLite | 无需额外数据库服务，便于评委和开发者本地运行 |
| ORM / SQL | sqlc 或 GORM（二选一） | Demo 优先可用性，推荐 GORM；若追求类型安全可用 sqlc |
| 配置 | `.env` + 环境变量 | 区分本地、部署、AI Provider |
| AI 层 | Rule Engine + Provider Interface | 默认规则生成，未来可切换真实大模型 |
| 日志 | Go 标准日志或 zap | Demo 可用标准日志，生产再升级 |
| 跨域 | CORS 中间件 | 前端 Vite 调后端必需 |

推荐：**Go + Gin + GORM + SQLite**。原因是开发速度最快，适合在短时间内把 Demo 跑起来。

---

## 5. 目标架构

```text
Vite React Frontend
├── HR 工作台
├── 导师工作台
├── 实习生工作台
└── 招聘工作台
        │ HTTP JSON
        ▼
Go Backend API
├── Router / Middleware
├── Handlers
│   ├── Intern Handler
│   ├── Weekly Report Handler
│   ├── Mentor Feedback Handler
│   ├── Risk Intervention Handler
│   └── Fit Analysis Handler
├── Services
│   ├── Dashboard Service
│   ├── AI Rule Engine
│   ├── Risk Service
│   └── Fit Service
├── Repository
│   └── SQLite / GORM
└── Seed Data
    └── 20 interns + tasks + reports + feedbacks
```

架构原则：前端负责展示和交互，后端负责数据、规则生成、状态流转和接口稳定性。

---

## 6. 项目目录结构

建议在当前项目根目录下新增 `server/`：

```text
GO-Graduate/
├── src/                         # 现有 React 前端
├── docs/
├── package.json
├── .env.example
└── server/
    ├── go.mod
    ├── go.sum
    ├── cmd/
    │   └── api/
    │       └── main.go
    ├── internal/
    │   ├── config/
    │   │   └── config.go
    │   ├── db/
    │   │   ├── db.go
    │   │   └── seed.go
    │   ├── model/
    │   │   ├── intern.go
    │   │   ├── report.go
    │   │   ├── feedback.go
    │   │   ├── insight.go
    │   │   └── intervention.go
    │   ├── repository/
    │   │   └── repository.go
    │   ├── service/
    │   │   ├── dashboard_service.go
    │   │   ├── ai_service.go
    │   │   ├── risk_service.go
    │   │   └── fit_service.go
    │   ├── handler/
    │   │   ├── health_handler.go
    │   │   ├── intern_handler.go
    │   │   ├── report_handler.go
    │   │   ├── feedback_handler.go
    │   │   ├── dashboard_handler.go
    │   │   └── fit_handler.go
    │   └── middleware/
    │       ├── cors.go
    │       └── role.go
    ├── data/
    │   └── seed_interns.json
    └── README.md
```

---

## 7. 核心数据模型

### 7.1 Intern 实习生

| 字段 | 类型 | 说明 |
|---|---|---|
| id | uint | 主键 |
| name | string | 姓名 |
| position | string | 研发 / 产品 / 销售 |
| stage | string | 第几周 |
| mentorName | string | 导师姓名 |
| progress | int | 任务完成率 |
| fit | int | 适岗度 |
| riskLevel | string | 绿色 / 黄色 / 橙色 / 红色 |
| riskType | string | 进度滞后 / 角色迷茫 / 反馈缺失 / 融入风险 / 高潜力 |
| aiUsage | int | AI 协作能力得分 |
| selfScore | int | 自评分 |
| feedbackDays | int | 距离上次导师反馈天数 |
| followUpStatus | string | 待跟进 / 已沟通 / 已缓解 |
| owner | string | 当前跟进负责人 |

### 7.2 WeeklyReport 周报

| 字段 | 类型 | 说明 |
|---|---|---|
| id | uint | 主键 |
| internId | uint | 实习生 ID |
| week | string | 周次 |
| content | text | 周报内容 |
| selfScore | int | 自评分 |
| aiSummary | text | AI 总结 |
| needMentorSupport | bool | 是否建议导师支持 |
| createdAt | time | 创建时间 |

### 7.3 MentorFeedback 导师反馈

| 字段 | 类型 | 说明 |
|---|---|---|
| id | uint | 主键 |
| internId | uint | 实习生 ID |
| mentorName | string | 导师姓名 |
| observation | text | 导师观察记录 |
| aiDraft | text | AI 反馈草稿 |
| confirmed | bool | 是否已确认 |
| createdAt | time | 创建时间 |

### 7.4 AIInsight AI 分析结果

| 字段 | 类型 | 说明 |
|---|---|---|
| id | uint | 主键 |
| internId | uint | 实习生 ID |
| insightType | string | weekly_summary / risk / mentor_feedback / fit |
| resultJson | text | JSON 字符串 |
| riskLevel | string | 风险等级 |
| confirmedByHuman | bool | 是否人工确认 |
| createdAt | time | 创建时间 |

### 7.5 Intervention 干预记录

| 字段 | 类型 | 说明 |
|---|---|---|
| id | uint | 主键 |
| internId | uint | 实习生 ID |
| riskLevel | string | 风险等级 |
| suggestion | text | 干预建议 |
| owner | string | 负责人 |
| status | string | 待跟进 / 已沟通 / 已缓解 |
| nextCheckPoint | text | 下周检查点 |
| updatedAt | time | 更新时间 |

---

## 8. API 设计

所有接口统一前缀：`/api`。

### 8.1 基础接口

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/health` | 健康检查 |
| GET | `/api/bootstrap` | 获取前端初始化所需的全部基础数据 |

`GET /api/health` 返回示例：

```json
{
  "status": "ok",
  "service": "intern-energy-station-api",
  "version": "1.0.0"
}
```

### 8.2 实习生接口

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/interns` | 获取实习生列表，支持 position、riskLevel 查询 |
| GET | `/api/interns/:id` | 获取单个实习生详情 |
| GET | `/api/interns/:id/growth-path` | 获取 30/60/90 成长路径 |
| GET | `/api/interns/:id/evidence` | 获取风险和适岗证据链 |

### 8.3 HR 看板接口

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/dashboard/hr` | 获取 HR 总览 KPI、趋势、风险队列 |
| PATCH | `/api/interventions/:id/status` | 更新干预状态 |
| POST | `/api/interventions/:internId/generate` | 生成 HR 干预建议 |

### 8.4 周报接口

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/weekly-reports` | 提交周报 |
| POST | `/api/weekly-reports/:id/ai-summary` | 生成周报总结 |
| GET | `/api/interns/:id/weekly-reports` | 获取某实习生周报列表 |

`POST /api/weekly-reports` 请求示例：

```json
{
  "internId": 5,
  "week": "W5",
  "content": "本周完成了竞品分析，但对需求优先级仍不清楚，希望导师给一个样例。",
  "selfScore": 7
}
```

返回示例：

```json
{
  "id": 101,
  "internId": 5,
  "aiSummary": {
    "highlights": ["能主动记录问题", "已完成基础交付"],
    "blockers": ["需求优先级判断不清楚"],
    "nextSuggestions": ["下周和导师对齐一个优秀 PRD 样例"],
    "needMentorSupport": true
  },
  "disclaimer": "AI 仅作辅助参考，最终结论需由 HR / 导师 / 招聘确认"
}
```

### 8.5 导师反馈接口

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/mentor-feedbacks/draft` | 根据导师观察生成反馈草稿 |
| POST | `/api/mentor-feedbacks` | 保存导师反馈 |
| PATCH | `/api/mentor-feedbacks/:id/confirm` | 确认反馈，沉淀为过程证据 |
| GET | `/api/interns/:id/mentor-feedbacks` | 获取某实习生反馈历史 |

### 8.6 招聘适岗接口

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/dashboard/recruiter` | 获取招聘适岗总览和候选人池 |
| GET | `/api/interns/:id/fit-analysis` | 获取单个实习生适岗分析 |
| POST | `/api/interns/:id/fit-analysis/regenerate` | 重新生成适岗观察建议 |

---

## 9. AI Rule Engine 设计

Demo 阶段默认使用规则型 AI，不依赖外部模型。

### 9.1 周报总结规则

输入：周报内容、任务完成率、自评分、岗位、阶段。  
输出：亮点、卡点、下周建议、是否需要导师支持。

触发示例：

- 出现“不清楚 / 没方向 / 不知道 / 希望导师”等表达：标记为需要导师支持。
- 任务完成率低于 60：输出进度滞后卡点。
- 自评分低于 7：输出情绪和融入观察提醒。
- AI 使用率低于 65：建议补充 AI 检索、复盘、文档生成训练。

### 9.2 风险判断规则

| 条件 | 风险等级 |
|---|---|
| progress < 60 | 红色 |
| 60 <= progress < 70 | 橙色 |
| 70 <= progress < 78 | 黄色 |
| progress >= 78 | 绿色 |
| feedbackDays >= 8 | 至少黄色，若 progress < 70 则橙色以上 |
| 周报出现迷茫表达且 progress < 70 | 橙色以上 |

### 9.3 导师反馈生成规则

必须输出三段式反馈：

1. 肯定已完成交付。
2. 指出一个具体可改进点。
3. 给出下周可验证动作。

### 9.4 适岗分析规则

输入：任务完成率、学习敏捷、沟通协作、业务理解、AI 协作、成长潜力、周报、导师反馈。  
输出：适岗度评分、优势标签、风险标签、转正观察建议、推荐面谈问题。

推荐标签规则：

- fit >= 85 且 riskLevel 为绿色：强推荐。
- 70 <= fit < 85 或黄色风险：继续观察。
- fit < 70 或红橙风险：需重点干预 / 暂不推荐。

---

## 10. 前端改造要求

前端不需要推倒重做，只需要把静态数据访问替换为 API Client。

### 10.1 新增文件

```text
src/api/client.js
src/api/interns.js
src/api/dashboard.js
src/api/reports.js
src/api/feedbacks.js
src/api/fit.js
```

### 10.2 环境变量

新增 `.env.example`：

```env
VITE_API_BASE_URL=http://localhost:8080/api
```

### 10.3 迁移策略

第一阶段：保留 `interns.js` 作为 fallback，当 API 请求失败时仍能展示 Demo。  
第二阶段：HR、导师、实习生、招聘页面逐步使用 API。  
第三阶段：提交周报、确认反馈、更新干预状态必须请求后端。

### 10.4 前端验收

1. 后端开启时，页面数据来自 API。
2. 后端关闭时，页面可以 fallback 到静态数据，不影响评委体验。
3. 所有生成类按钮有 loading、成功、失败状态。
4. 所有 AI 输出展示 disclaimer。

---

## 11. Go 后端开发验收标准

### 11.1 启动验收

```bash
cd server
go mod tidy
go run ./cmd/api
```

启动后访问：

```text
http://localhost:8080/api/health
```

必须返回 `status: ok`。

### 11.2 构建验收

```bash
cd server
go test ./...
go build ./cmd/api
```

必须无错误。

### 11.3 数据验收

1. 首次启动自动创建 SQLite 数据库。
2. 自动 seed 20 名实习生。
3. `GET /api/interns` 返回 20 条数据。
4. `GET /api/dashboard/hr` 返回 KPI、趋势和风险队列。

### 11.4 业务流程验收

1. 实习生提交周报后，生成 AI 周报总结。
2. 导师输入观察记录后，生成三段式反馈草稿。
3. 导师确认反馈后，该反馈变为过程证据。
4. HR 修改干预状态后，再次刷新状态不丢失。
5. 招聘端适岗分析能够展示证据链和转正观察建议。

---

## 12. 部署建议

### 12.1 Demo 最稳妥方案

- 前端部署：Vercel / Netlify / Cloudflare Pages。
- 后端部署：Render / Railway / Fly.io / 自有云服务器。
- 数据库：SQLite 文件随服务挂载；如果平台不适合持久化 SQLite，可改为 Postgres。

### 12.2 提交策略

为了避免评委打开失败，建议提交时提供两个链接：

1. 主链接：纯前端稳定版，可独立运行。
2. 增强链接：前端 + Go 后端版，展示提交、确认和持久化能力。

如果只能提交一个链接，优先提交稳定可访问的前端版；在方案说明中写清 Go 后端增强能力。

---

## 13. 给 Codex 的后端开发提示词

```text
你是一名高级 Go 后端工程师和 AI-HR Demo 架构师。请在当前 Vite + React 项目「实习能量站」中新增一个轻量 Go 后端，目标是把纯前端模拟 Demo 升级为可运行的业务闭环系统。请严格遵守以下要求：

项目背景：
这是腾讯 AI-HR 业务作业四「实习能量站」业务部新人成长导航智能看板。场景是某业务部门有 20 名校招实习生，分布在研发、产品、销售岗位。系统服务四类角色：实习生、导师、HR、招聘。核心闭环是：HR 发现风险 → 导师生成并确认反馈 → 实习生提交周报并获得成长建议 → 招聘查看过程证据和适岗观察。

技术要求：
1. 在项目根目录新增 server/ 目录。
2. 使用 Go + Gin + GORM + SQLite。
3. 提供 RESTful JSON API，统一前缀 /api。
4. 首次启动自动建表并 seed 20 名实习生数据。
5. 不要做复杂登录，不要做微服务，不要强依赖真实大模型 API。
6. AI 能力用规则引擎模拟，预留 Provider 接口即可。
7. 所有 AI 生成结果都要返回 disclaimer：AI 仅作辅助参考，最终结论需由 HR / 导师 / 招聘确认。
8. 前端 Vite 通过 VITE_API_BASE_URL 调用后端；API 失败时允许 fallback 到现有静态数据。

必须实现的 API：
- GET /api/health
- GET /api/bootstrap
- GET /api/interns
- GET /api/interns/:id
- GET /api/dashboard/hr
- GET /api/dashboard/recruiter
- GET /api/interns/:id/growth-path
- GET /api/interns/:id/evidence
- POST /api/weekly-reports
- POST /api/weekly-reports/:id/ai-summary
- GET /api/interns/:id/weekly-reports
- POST /api/mentor-feedbacks/draft
- POST /api/mentor-feedbacks
- PATCH /api/mentor-feedbacks/:id/confirm
- GET /api/interns/:id/mentor-feedbacks
- PATCH /api/interventions/:id/status
- POST /api/interventions/:internId/generate
- GET /api/interns/:id/fit-analysis
- POST /api/interns/:id/fit-analysis/regenerate

必须实现的数据模型：
- Intern
- WeeklyReport
- MentorFeedback
- AIInsight
- Intervention

目录结构建议：
server/cmd/api/main.go
server/internal/config
server/internal/db
server/internal/model
server/internal/repository
server/internal/service
server/internal/handler
server/internal/middleware
server/data/seed_interns.json

验收标准：
1. cd server && go mod tidy && go run ./cmd/api 可启动。
2. GET http://localhost:8080/api/health 返回 status ok。
3. GET /api/interns 返回 20 名实习生。
4. GET /api/dashboard/hr 返回 KPI、趋势、风险队列和 AI 干预建议。
5. 提交周报后返回亮点、卡点、下周建议、是否需要导师支持。
6. 导师观察记录能生成三段式反馈草稿。
7. 确认反馈后能沉淀为过程证据。
8. 更新干预状态后刷新不丢失。
9. go test ./... 和 go build ./cmd/api 通过。
10. README 更新本地启动、前端环境变量和演示路线。

请先输出改造计划，再直接修改代码。不要删除现有前端功能，不要破坏四角色工作台和 3 分钟评委演示路线。
```

---

## 14. 最终建议

现在可以做后端，但要把它定义成“加分项”，不是“主战场”。你的主战场仍然是稳定可访问的 Demo、清晰的评委演示路径和 AI-HR 业务闭环。Go 后端只需要证明三件事：

1. 数据不是纯静态页面，可以提交和持久化。
2. AI 判断有证据链、有解释、有人工确认。
3. 这个方案具备真实落地的技术路径。

如果时间有限，优先完成：`GET /api/interns`、`GET /api/dashboard/hr`、`POST /api/weekly-reports`、`POST /api/mentor-feedbacks/draft`、`PATCH /api/mentor-feedbacks/:id/confirm`、`GET /api/interns/:id/fit-analysis`。这 6 个接口足够支撑 3 分钟评委演示。
