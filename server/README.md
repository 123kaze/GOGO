# 实习能量站 Go API

轻量后端用于把前端静态 Demo 升级为可登录、可鉴权、可提交、可确认、可持久化的业务闭环。技术栈为 Go + Gin + GORM + SQLite，支持密码登录、GitHub OAuth、JWT HttpOnly Cookie、RBAC、审计日志和 OpenAI-compatible 大模型接口。风险和适岗度由确定性评估服务计算，LLM 只负责抽取信号、生成建议和解释证据。

## 启动

```bash
cd server
go mod tidy
go run -buildvcs=false ./cmd/api
```

默认服务地址：

```text
http://localhost:8080/api
```

如需换端口：

```bash
PORT=18080 go run -buildvcs=false ./cmd/api
```

## 验证

```bash
go test ./...
go build -buildvcs=false ./cmd/api
```

健康检查：

```text
GET /api/health
```

## 核心接口

- `POST /api/auth/login`：密码登录，写入 HttpOnly Cookie。
- `POST /api/auth/logout`：退出登录，清除 Cookie。
- `GET /api/auth/me`：获取当前登录用户和数据访问范围。
- `POST /api/auth/demo-login`：评委快捷登录，需 `DEMO_AUTH_ENABLED=true`。
- `GET /api/auth/github/start` / `GET /api/auth/github/callback`：GitHub OAuth 登录。
- `GET /api/interns`：返回 20 名实习生及风险/适岗/成长路径字段。
- `POST /api/demo/reset`：仅 admin 可用，重置演示数据，清空过程写入并重新 seed 20 名实习生。
- `GET /api/dashboard/hr`：返回 HR KPI、趋势、风险队列和 AI 干预建议。
- `POST /api/weekly-reports`：提交周报，返回 AI 总结、结构化信号、追问和 AITrace。
- `POST /api/mentor-feedbacks/draft`：生成导师反馈草稿、三段式模板、沟通话术和使用证据。
- `PATCH /api/mentor-feedbacks/:id/confirm`：确认反馈，沉淀为过程证据。
- `PATCH /api/interventions/:id/status`：更新 HR 干预状态。
- `GET /api/interns/:id/fit-analysis`：实时聚合任务、周报、导师反馈、干预和过程证据，返回适岗度维度拆解、风险惩罚、证据链和转正观察建议。
- `POST /api/interns/:id/hr-intervention-advice`：生成 HR / 导师干预话术、检查点和负责人建议。

## AI 配置

```env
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
AI_PROVIDER=hunyuan
AI_BASE_URL=https://api.hunyuan.cloud.tencent.com/v1
AI_API_KEY=
AI_MODEL=hunyuan-turbos-latest
AI_TIMEOUT_SECONDS=20
AI_FALLBACK_ENABLED=true
```

`AI_ENABLED=false`、未配置 Key、调用超时或返回非法 JSON 时，系统会写入 `AITrace` 并自动回退到本地规则模板，不影响 Demo。

## 认证与权限

默认演示账号：

- `intern@example.com / demo123`：只能查看绑定实习生。
- `mentor@example.com / demo123`：只能查看自己带教对象。
- `hr@example.com / demo123`：可查看 HR 看板和更新干预状态。
- `recruiter@example.com / demo123`：可查看适岗分析，不可修改 HR 干预。
- `admin@example.com / demo123`：可切换角色、重置演示数据、查看用户与审计日志。

GitHub OAuth 需要在 GitHub OAuth App 中配置回调地址 `http://localhost:8080/api/auth/github/callback`。后端用 Client Secret 换取 GitHub access token，再签发本系统 JWT Cookie；GitHub token 不返回前端。

## 业务闭环

- 周报提交：识别“不清楚 / 不知道 / 没方向 / 迷茫 / 希望导师 / 不熟 / 焦虑”等信号，写入 `EvidenceEvent`，重算风险和适岗度。
- 导师确认：`confirmed=true`，实习生跟进状态变为“已沟通”，反馈间隔下降，过程证据写入招聘分析。
- HR 跟进：状态同步到 `Intervention` 和 `Intern`，标记“已缓解”只适度下调风险，不会无依据直接变绿色。
- 招聘分析：返回六项维度、过程证据、风险惩罚、人才池标签和面谈问题。

## 数据

首次启动会自动建表，并从 `data/seed_interns.json` seed 20 名实习生。SQLite 默认文件为 `intern_energy_station.db`，可用 `DATABASE_URL` 环境变量覆盖。

首次启动也会 seed 5 个演示用户，密码使用 bcrypt hash 存储，不写明文。

所有 AI 生成类接口都会返回：

```text
AI 仅作辅助参考，最终结论需由 HR / 导师 / 招聘确认
```
