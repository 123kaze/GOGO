# 实习能量站

「实习能量站」是面向业务部校招实习生培养的 AI-HR Demo。它服务实习生、导师、HR、招聘四类角色，把 30/60/90 天成长路径、周报总结、导师反馈、风险干预和适岗观察串成一个可演示、可落地的协同工具。

当前版本在稳定前端 Demo 基础上新增了轻量 Go 后端：Go + Gin + GORM + SQLite，支持提交周报、生成 AI 总结、导师确认反馈、HR 更新干预状态、招聘查看过程证据链。前端会优先请求后端 API；后端不可用时自动 fallback 到现有静态数据，不影响评委访问。

## 项目定位

- HR：看整体风险、红橙预警、跟进状态和 AI 干预建议。
- 导师：用观察记录生成结构化反馈，并确认同步为过程证据。
- 实习生：查看岗位 30/60/90 天成长路径，提交周报并获得 AI 总结。
- 招聘：查看适岗度、证据链、人才池标签和转正观察建议。

所有 AI 输出均由规则引擎模拟，并在界面和 API 中明确标注“辅助参考、人工确认”。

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

默认打开后进入 HR 工作台。顶部点击「3 分钟评委演示路线」即可按步骤切换角色视图。若后端连接成功，页面顶部显示「后端 API 已连接」；否则显示「静态数据 fallback」。

## 构建

```bash
npm run build
npm run server:test
npm run server:build
```

前端构建产物生成在 `dist/` 目录。后端构建会在 `server/` 下生成本地二进制，可按部署平台需要处理。

## 后端 API

后端统一前缀为 `/api`，关键接口包括：

- `GET /api/health`
- `GET /api/interns`
- `GET /api/dashboard/hr`
- `POST /api/weekly-reports`
- `POST /api/mentor-feedbacks/draft`
- `PATCH /api/mentor-feedbacks/:id/confirm`
- `PATCH /api/interventions/:id/status`
- `GET /api/interns/:id/fit-analysis`

前端环境变量示例见 `.env.example`：

```env
VITE_API_BASE_URL=http://localhost:8080/api
```

## 部署建议

推荐部署到 Vercel、Netlify、Cloudflare Pages 或任意静态站点服务。部署命令使用 `npm run build`，发布目录选择 `dist`。Go 后端可部署到 Render / Railway / Fly.io / 自有云服务器，SQLite 文件随服务挂载。正式提交时建议提供稳定前端链接；后端增强可作为加分说明或第二链接。

## 3 分钟演示路径

1. HR 查看整体风险：展示 20 名实习生完成率、适岗度、红橙风险人数、群体趋势和 AI 干预建议。
2. 点击红/橙风险实习生：从 HR 风险队列进入导师工作台，说明风险依据不是黑箱评分。
3. 导师查看 AI 结构化反馈：展示反馈草稿、三段式反馈模板、确认反馈和风险证据链。
4. 招聘查看适岗度与转正观察：展示候选人详情卡、证据链、人才池标签、面谈问题和人工确认口径。
