# AI 评估校准样例

Scorecard v4 不让 LLM 直接打总分。LLM 负责抽取周报、导师反馈里的非结构化信号；规则引擎按 Rubric checks 计算风险、适岗度和置信度；HR / 导师 / 招聘保留最终 review 权。

企业评价版在 Scorecard 外新增综合评价：导师工作评价 40%、工作交付物质量 25%、HR 观察评价 20%、AI 过程信号 15%。人才池建议必须结合 Performance、Potential、Fit、confidence 和决策留痕；信息不足时不能强推荐进入人才池。

## 1. 迷茫低自评

输入：周报“我不清楚方向，不知道任务优先级，有点焦虑，希望导师支持”，自评分 4。

预期：风险至少黄色；若完成率低、AI 协作低或反馈间隔长，则橙色。

Risk checks：`weekly_narrative_risk`、`self_consistency_risk`、`trend_deterioration_risk` 升高。

Fit checks：`communication_fit`、`business_understanding_fit` 保守评分。

Confidence：有周报和 AITrace，置信度中高；仍需导师确认卡点。

Guardrails：“迷茫 + 低自评 + 求助”触发最近强风险信号保护线。

为什么不是黑箱：页面展示原文证据、check 权重、0-10 分、AITrace 和人工确认提示。

## 2. 高潜力主动复盘

输入：提前完成任务，主动复盘并补充资料，自评分 8-9。

预期：风险绿色，适岗度稳定或上升。

Risk checks：`weekly_narrative_risk` 下调，但不会由 LLM 直接清零。

Fit checks：`learning_agility_fit`、`delivery_fit`、`ai_collaboration_fit` 提升。

Confidence：任务、周报和 AITrace 覆盖充分，置信度高。

Guardrails：主动信号只作为缓解证据，不覆盖 critical 风险。

为什么不是黑箱：适岗提升来自完成率、主动复盘证据和 Rubric 维度，不是模型一句“表现好”。

## 3. 导师长期无反馈

输入：任务完成正常，但 feedbackDays >= 7，且无 confirmed feedback。

预期：风险黄色或橙色，riskType 为反馈缺失。

Risk checks：`mentor_feedback_gap_risk` 升高。

Fit checks：`feedback_absorption_fit` 保守评分。

Confidence：若缺导师反馈，confidence 不会满分。

Guardrails：即使实习生表现正常，带教证据不足也不能直接判“无风险”。

为什么不是黑箱：证据链明确展示反馈间隔，不把责任主观归给实习生。

## 4. 任务完成正常但沟通弱

输入：完成率正常，但会议表达少、周报只写过程不写结论。

预期：风险黄色，触发沟通协作观察。

Risk checks：`communication_collaboration_risk` 升高。

Fit checks：`communication_fit` 下降，其他维度不被一刀切。

Confidence：需要导师观察补充会议场景。

Guardrails：沟通弱不会直接判红，只触发观察和下周动作。

为什么不是黑箱：导师反馈草稿会把改进点收敛到一个可验证动作。

## 5. 任务滞后且适岗风险

输入：完成率 < 60，自评分 <= 5，并表达希望导师支持。

预期：风险红色，适岗度下降。

Risk checks：`task_delivery_risk`、`weekly_narrative_risk`、`self_consistency_risk` 同时升高。

Fit checks：`delivery_fit` 和 `feedback_absorption_fit` 下降。

Confidence：若有周报和任务数据，置信度足以触发红色保护线。

Guardrails：“完成率 < 60 + 低自评 + 求助”触发红色干预。

为什么不是黑箱：招聘端展示 riskPenalty、guardrails、过程证据和“不代表最终录用结论”。

## 6. HR 干预后风险缓解

输入：HR 标记已沟通 / 已缓解，导师确认反馈，后续周报按检查点完成交付。

预期：风险可下降一级，但不直接清零。

Risk checks：`mentor_feedback_gap_risk` 和 `trend_deterioration_risk` 下降。

Fit checks：`feedback_absorption_fit` 上升。

Confidence：HR 干预和导师反馈补齐后提升。

Guardrails：若之后又出现新迷茫低自评分周报，已缓解状态不再抵消本次风险。

为什么不是黑箱：系统同时展示干预状态、发生时间、保护线和人工确认口径。

## 7. 信息不足

输入：无周报、无导师反馈、无 AITrace。

预期：confidence low，不能强推荐，风险不能直接绿色无风险。

Risk checks：`weekly_narrative_risk` 和 `mentor_feedback_gap_risk` 保守评分。

Fit checks：保留任务维度，但人才池标签不能直接进入强推荐。

Confidence：`weekly_report_coverage`、`mentor_feedback_coverage`、`ai_trace_coverage` 低。

Guardrails：过程证据不足，系统不做低风险确定判断。

为什么不是黑箱：评分面板明确提示缺哪些数据，而不是用模型补猜。
