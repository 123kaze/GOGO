package db

import (
	"encoding/json"
	"os"
	"strings"

	"intern-energy-station/server/internal/model"

	"gorm.io/gorm"
)

type seedIntern struct {
	Name     string `json:"name"`
	Position string `json:"position"`
	Progress int    `json:"progress"`
	Fit      int    `json:"fit"`
	AIUsage  int    `json:"aiUsage"`
}

type phasePlan struct {
	Phase              string   `json:"phase"`
	StageGoal          string   `json:"stageGoal"`
	WeeklyTasks        []string `json:"weeklyTasks"`
	Deliverable        string   `json:"deliverable"`
	EvaluationStandard string   `json:"evaluationStandard"`
}

var mentors = []string{"王导师", "李导师", "张导师", "赵导师", "刘导师"}
var riskTypes = []string{"正常成长", "进度滞后", "角色迷茫", "反馈缺失", "融入风险", "高潜力"}
var feedbackGaps = []int{1, 3, 5, 8, 11}

func Seed(database *gorm.DB, seedPath string) error {
	var count int64
	if err := database.Model(&model.Intern{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	content, err := os.ReadFile(seedPath)
	if err != nil {
		return err
	}

	var seeds []seedIntern
	if err := json.Unmarshal(content, &seeds); err != nil {
		return err
	}

	return database.Transaction(func(tx *gorm.DB) error {
		for index, item := range seeds {
			intern := buildIntern(item, index)
			if err := tx.Create(&intern).Error; err != nil {
				return err
			}

			intervention := model.Intervention{
				InternID:       intern.ID,
				RiskLevel:      intern.RiskLevel,
				Suggestion:     intern.InterventionPlan,
				Owner:          intern.Owner,
				Status:         intern.FollowUpStatus,
				NextCheckPoint: nextCheckPoint(intern.Position, intern.PhasePlanJSON),
			}
			if err := tx.Create(&intervention).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func buildIntern(seed seedIntern, index int) model.Intern {
	feedbackDays := feedbackGaps[index%len(feedbackGaps)]
	riskLevel := riskFromProgress(seed.Progress)
	riskType := riskTypes[(index+(riskWeight(seed.Progress)))%5]
	if seed.Progress > 90 {
		riskType = "高潜力"
	}
	weeklyLog := weeklyLog(seed.Progress)
	skills := map[string]int{
		"任务完成":  seed.Progress,
		"学习敏捷":  minInt(99, seed.Progress+7-(index%4)*3),
		"沟通协作":  maxInt(45, seed.Progress-6+(index%5)*2),
		"业务理解":  minInt(96, seed.Fit-2+(index%3)*4),
		"AI 协作": seed.AIUsage,
		"成长潜力":  seed.Fit,
	}
	riskEvidence := makeRiskEvidence(seed.Progress, riskLevel, weeklyLog, feedbackDays, seed.AIUsage, seed.Position)
	conversionAdvice := conversionAdvice(seed.Fit, seed.Progress, riskLevel)
	mentor := mentors[index%len(mentors)]

	return model.Intern{
		Name:               seed.Name,
		Position:           seed.Position,
		Stage:              "第 " + itoa(1+(index%6)) + " 周",
		MentorName:         mentor,
		Progress:           seed.Progress,
		Fit:                seed.Fit,
		RiskLevel:          riskLevel,
		RiskType:           riskType,
		SelfScore:          (seed.Progress + 8) / 10,
		FeedbackDays:       feedbackDays,
		AIUsage:            seed.AIUsage,
		WeeklyLog:          weeklyLog,
		FollowUpStatus:     followUpStatus(riskLevel, index),
		Owner:              owner(riskLevel, mentor),
		SkillsJSON:         toJSON(skills),
		RiskEvidenceJSON:   toJSON(riskEvidence),
		InterventionPlan:   interventionPlan(riskLevel, seed.Position),
		FitEvidenceJSON:    toJSON(fitEvidence(skills, seed.Progress, seed.Fit, seed.AIUsage)),
		ConversionAdvice:   conversionAdvice,
		PhasePlanJSON:      toJSON(phasePlans(seed.Position)),
		AdvantageTagsJSON:  toJSON(advantageTags(skills, conversionAdvice)),
		RiskTagsJSON:       toJSON(riskTags(riskLevel, riskEvidence)),
		TalentPoolTag:      talentPoolTag(conversionAdvice),
		InterviewQuestions: toJSON(interviewQuestions(seed.Position, riskLevel)),
	}
}

func riskFromProgress(progress int) string {
	if progress < 60 {
		return "红色"
	}
	if progress < 70 {
		return "橙色"
	}
	if progress < 78 {
		return "黄色"
	}
	return "绿色"
}

func riskWeight(progress int) int {
	if progress < 70 {
		return 2
	}
	return 0
}

func weeklyLog(progress int) string {
	if progress < 65 {
		return "本周能完成基础学习，但对业务上下游和任务优先级仍不够清楚，希望导师能给更明确的样例。"
	}
	if progress > 90 {
		return "本周在完成既定任务外主动补充了竞品和技术方案，对下周实践任务有明确计划。"
	}
	return "本周按节奏完成主要任务，遇到问题能主动记录，但在表达结论和复盘方法上还需要训练。"
}

func makeRiskEvidence(progress int, riskLevel, weeklyLog string, feedbackDays, aiUsage int, position string) []string {
	evidence := []string{}
	if progress < 60 {
		evidence = append(evidence, "任务完成率 "+itoa(progress)+"%，低于小组均值，关键交付存在滞后。")
	} else if progress < 70 {
		evidence = append(evidence, "任务完成率 "+itoa(progress)+"%，处于红橙观察线附近，需要重新校准优先级。")
	} else if progress < 78 {
		evidence = append(evidence, "完成率 "+itoa(progress)+"%，交付稳定性尚未完全达标，需关注复盘质量。")
	}
	if containsAny(weeklyLog, []string{"不清楚", "希望", "迷茫", "不熟"}) {
		evidence = append(evidence, "周报出现“不清楚 / 希望导师给样例”等求助表达。")
	}
	if feedbackDays >= 8 {
		evidence = append(evidence, "导师反馈间隔 "+itoa(feedbackDays)+" 天，超过建议的 7 天节奏。")
	}
	if aiUsage < 65 {
		evidence = append(evidence, "AI 协作使用率 "+itoa(aiUsage)+"%，"+position+"岗资料检索和复盘效率偏低。")
	}
	if riskLevel == "绿色" {
		evidence = append(evidence, "暂无红橙触发信号，建议保持每周一次结构化反馈。")
	}
	return evidence
}

func interventionPlan(riskLevel, position string) string {
	focus := map[string]string{
		"研发": "用一个真实模块重排任务边界，提供代码评审样例。",
		"产品": "用一个真实需求拆解目标用户、指标和交付标准。",
		"销售": "用一个真实客户案例演练客户分层和下一步跟进。",
	}[position]
	if riskLevel == "红色" {
		return "HR 24 小时内约 30 分钟澄清会，导师同步降低任务粒度；" + focus
	}
	if riskLevel == "橙色" {
		return "导师本周安排一对一，确认任务优先级和交付样例；" + focus
	}
	if riskLevel == "黄色" {
		return "保持周反馈节奏，要求实习生提交一次结构化复盘；" + focus
	}
	return "保持常规带教节奏，增加可独立承担的小任务，沉淀为过程证据。"
}

func fitEvidence(skills map[string]int, progress, fit, aiUsage int) []string {
	return []string{
		"完成率 " + itoa(progress) + "%：反映当前交付稳定性。",
		"学习敏捷 " + itoa(skills["学习敏捷"]) + "%：观察吸收反馈后的迭代速度。",
		"AI 协作 " + itoa(aiUsage) + "%：衡量资料检索、复盘和方案生成能力。",
		"业务理解 " + itoa(skills["业务理解"]) + "%：用于判断是否能把任务连接到业务目标。",
		"综合适岗度 " + itoa(fit) + "%：只作为过程数据辅助，不代表最终录用结论。",
	}
}

func conversionAdvice(fit, progress int, riskLevel string) string {
	if fit >= 88 && progress >= 86 && riskLevel != "红色" && riskLevel != "橙色" {
		return "强推荐"
	}
	if riskLevel == "红色" || fit < 66 || progress < 62 {
		return "需重点干预"
	}
	return "继续观察"
}

func followUpStatus(riskLevel string, index int) string {
	if riskLevel == "红色" {
		if index%2 == 0 {
			return "待跟进"
		}
		return "已沟通"
	}
	if riskLevel == "橙色" {
		if index%3 == 0 {
			return "待跟进"
		}
		return "已沟通"
	}
	if riskLevel == "黄色" {
		return "已沟通"
	}
	return "已缓解"
}

func owner(riskLevel, mentor string) string {
	if riskLevel == "红色" {
		return "HRBP + " + mentor
	}
	if riskLevel == "橙色" {
		return mentor + "主责 / HR复核"
	}
	return mentor
}

func advantageTags(skills map[string]int, advice string) []string {
	top := []string{"任务完成", "成长潜力"}
	if skills["AI 协作"] >= skills["成长潜力"] {
		top = []string{"AI 协作", "任务完成"}
	}
	if advice == "强推荐" {
		return append(top, "主动复盘", "可进入人才池")
	}
	return append(top, "有成长信号")
}

func riskTags(riskLevel string, evidence []string) []string {
	if riskLevel == "绿色" {
		return []string{"低风险", "节奏稳定"}
	}
	tags := []string{}
	for _, item := range evidence {
		if containsAny(item, []string{"完成率"}) {
			tags = append(tags, "交付节奏")
		} else if containsAny(item, []string{"周报"}) {
			tags = append(tags, "目标迷茫")
		} else if containsAny(item, []string{"反馈间隔"}) {
			tags = append(tags, "反馈缺口")
		} else if containsAny(item, []string{"AI 协作"}) {
			tags = append(tags, "工具使用")
		}
	}
	if len(tags) == 0 {
		return []string{"需观察"}
	}
	return tags
}

func talentPoolTag(advice string) string {
	if advice == "强推荐" {
		return "进入人才池"
	}
	if advice == "需重点干预" {
		return "暂不推荐"
	}
	return "继续观察"
}

func interviewQuestions(position, riskLevel string) []string {
	base := map[string][]string{
		"研发": {"请讲一个你最近处理的服务边界问题。", "如果代码评审意见互相冲突，你会如何推进？"},
		"产品": {"请讲一个你把用户问题转成产品需求的例子。", "如果业务方只给结论不给数据，你会如何追问？"},
		"销售": {"请讲一个你判断客户阶段的例子。", "如果客户反复提出价格异议，你会如何处理？"},
	}[position]
	riskQuestion := "你希望 90 天后独立承担哪类任务？"
	if riskLevel != "绿色" {
		riskQuestion = "你最近最卡的一件事是什么，已经尝试过哪些解决方式？"
	}
	return append(base, riskQuestion)
}

func phasePlans(position string) []phasePlan {
	plans := map[string][]phasePlan{
		"研发": {
			{"30 天", "读懂部门业务链路、研发规范和服务边界。", []string{"完成服务链路梳理", "提交一次代码评审记录"}, "服务链路图 + 一份代码评审记录", "能说明上游输入、核心接口、异常边界，并通过导师复核。"},
			{"60 天", "独立承担一个低风险需求或缺陷修复。", []string{"修复一个 P1/P2 缺陷", "补齐接口文档与自测用例"}, "合并请求 + 自测清单 + 复盘记录", "代码评审一次通过率提升，能清楚解释方案取舍。"},
			{"90 天", "能对一个模块提出优化建议并形成可复用沉淀。", []string{"提出一个性能或稳定性优化点", "沉淀新人可复用文档"}, "模块优化方案 + 新人上手文档", "方案被导师采纳，文档可被下一位新人直接使用。"},
		},
		"产品": {
			{"30 天", "理解业务指标、用户画像和产品协作流程。", []string{"完成竞品拆解", "绘制核心流程图"}, "竞品拆解页 + 当前流程图", "能讲清目标用户、关键指标和当前流程痛点。"},
			{"60 天", "参与一个真实需求，从问题到方案完成闭环。", []string{"输出需求分析文档", "参与一次用户访谈或评审"}, "PRD 初稿 + 访谈纪要 + 指标假设", "需求边界清晰，能用数据或用户证据支持判断。"},
			{"90 天", "独立推动一个小需求上线并复盘效果。", []string{"跟进需求排期", "整理上线后数据和复盘"}, "上线复盘 + 迭代建议清单", "能解释上线结果，对下一轮迭代给出可执行建议。"},
		},
		"销售": {
			{"30 天", "熟悉产品卖点、客户画像和标准跟进流程。", []string{"完成客户画像分析", "模拟产品讲解"}, "客户分层表 + 一段 5 分钟产品讲解", "能准确匹配客户痛点和产品价值，不遗漏关键卖点。"},
			{"60 天", "在导师陪同下完成真实客户跟进和复盘。", []string{"复盘一次跟进记录", "整理高频异议话术"}, "客户跟进纪要 + 异议处理话术库", "能识别客户阶段，下一步动作明确且可追踪。"},
			{"90 天", "能独立维护一组线索并形成销售节奏。", []string{"维护重点线索清单", "输出一份成交流程复盘"}, "线索推进看板 + 成交流程复盘", "客户推进节奏稳定，关键风险能提前暴露给导师。"},
		},
	}
	return plans[position]
}

func nextCheckPoint(position, phaseJSON string) string {
	return "确认 " + position + " 岗本周唯一优先交付物，并在 3 个工作日内完成导师反馈。"
}

func toJSON(value any) string {
	bytes, _ := json.Marshal(value)
	return string(bytes)
}

func containsAny(text string, words []string) bool {
	for _, word := range words {
		if len(word) > 0 && strings.Contains(text, word) {
			return true
		}
	}
	return false
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	digits := []byte{}
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	return string(digits)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
