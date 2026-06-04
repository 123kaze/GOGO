# 实习能量站 Go API

轻量后端用于把前端静态 Demo 升级为可提交、可确认、可持久化的业务闭环。技术栈为 Go + Gin + GORM + SQLite，不接真实大模型 API，AI 输出由规则引擎模拟。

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

- `GET /api/interns`：返回 20 名实习生及风险/适岗/成长路径字段。
- `GET /api/dashboard/hr`：返回 HR KPI、趋势、风险队列和 AI 干预建议。
- `POST /api/weekly-reports`：提交周报并生成 AI 周报总结。
- `POST /api/mentor-feedbacks/draft`：生成导师反馈草稿和三段式模板。
- `PATCH /api/mentor-feedbacks/:id/confirm`：确认反馈，沉淀为过程证据。
- `PATCH /api/interventions/:id/status`：更新 HR 干预状态。
- `GET /api/interns/:id/fit-analysis`：返回适岗度证据链和转正观察建议。

## 数据

首次启动会自动建表，并从 `data/seed_interns.json` seed 20 名实习生。SQLite 默认文件为 `intern_energy_station.db`，可用 `DATABASE_URL` 环境变量覆盖。

所有 AI 生成类接口都会返回：

```text
AI 仅作辅助参考，最终结论需由 HR / 导师 / 招聘确认
```
