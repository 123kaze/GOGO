package service

import (
	"strings"

	"intern-energy-station/server/internal/model"
)

type AIService struct{}

func NewAIService() *AIService {
	return &AIService{}
}

func (s *AIService) WeeklySummary(intern InternDTO, content string) WeeklySummary {
	needHelp := containsAny(content, []string{"希望", "不清楚", "不熟", "迷茫", "支持", "样例", "不知道"})
	brightSpot := "能按节奏记录任务过程，已经形成基础复盘习惯。"
	if intern.Progress >= 86 {
		brightSpot = "能在既定任务外主动补充资料和复盘，成长主动性较强。"
	}
	blocker := "当前主要卡点是提升复盘深度，而不是任务完成本身。"
	if needHelp {
		blocker = "周报中出现求助信号，需要导师帮助澄清交付标准和业务优先级。"
	} else if intern.Risk != "绿色" {
		blocker = "当前任务完成和业务理解仍有波动，需要把问题拆得更小。"
	}
	needSupport := needHelp || intern.Risk == "红色" || intern.Risk == "橙色"
	supportText := "暂不需要额外升级支持，保持每周一次导师反馈即可。"
	if needSupport {
		supportText = "需要导师支持：建议安排 30 分钟一对一，给出优秀样例并确认检查点。"
	}

	return WeeklySummary{
		BrightSpot:        brightSpot,
		Blocker:           blocker,
		NextStep:          "下周建议围绕“问题、尝试、结果、下一步”提交一份 " + intern.Position + " 岗结构化复盘。",
		NeedMentorSupport: supportText,
		Highlights:        []string{brightSpot},
		Blockers:          []string{blocker},
		NextSuggestions:   []string{"提交结构化复盘", "和导师确认一个可验证交付物"},
		NeedSupport:       needSupport,
	}
}

func (s *AIService) MentorFeedback(intern InternDTO, observation string) (string, []ThreePartFeedback) {
	draft := "本周反馈：" + intern.Name + "在" + intern.Position + "岗当前完成率为 " + itoa(intern.Progress) + "%，观察记录显示“" + observation + "”。建议导师先肯定已完成交付，再明确一个可练习动作，并在下周用可验证交付物检查。风险等级：" + intern.Risk + "，AI 判断依据来自任务进度、周报语义、反馈间隔和 AI 协作数据；" + Disclaimer
	template := []ThreePartFeedback{
		{
			Title: "肯定已完成交付",
			Text:  intern.Name + "本周已经完成 " + intern.Position + " 岗核心学习任务的一部分，能把观察记录沉淀下来，这是后续迭代的基础。",
		},
		{
			Title: "指出一个具体可改进点",
			Text:  mentorImprovement(intern, observation),
		},
		{
			Title: "给出下周可验证动作",
			Text:  "下周提交一份 " + firstDeliverable(intern) + " 的简版复盘，导师按完成标准确认是否达标。",
		},
	}
	return draft, template
}

func (s *AIService) InterventionInsight(intern InternDTO) InterventionInsight {
	checkpoint := "确认 " + intern.Position + " 岗本周唯一优先交付物。"
	if len(intern.PhasePlan) > 0 {
		checkpoint = "下周复盘时检查：" + intern.PhasePlan[0].EvaluationStandard
	}
	return InterventionInsight{
		Summary:    intern.Name + "当前为" + intern.Risk + "风险，主要触发信号是：" + strings.Join(intern.RiskEvidence, "；"),
		TalkScript: "建议 HR / 导师开场：“我们看到你在" + intern.Position + "岗的任务节奏有一些信号，不是为了贴标签，而是想帮你把下周最关键的一件事拆清楚。你觉得目前最不确定的是目标、方法还是反馈？”",
		Checkpoints: []string{
			"确认 " + intern.Position + " 岗本周唯一优先交付物。",
			"导师在 3 个工作日内给一次结构化反馈。",
			checkpoint,
		},
		Disclaimer: Disclaimer,
	}
}

func InsightFromSummary(internID uint, summary WeeklySummary) model.AIInsight {
	return model.AIInsight{
		InternID:         internID,
		InsightType:      "weekly_summary",
		ResultJSON:       toJSON(summary),
		ConfirmedByHuman: false,
	}
}

func containsAny(text string, words []string) bool {
	for _, word := range words {
		if strings.Contains(text, word) {
			return true
		}
	}
	return false
}

func mentorImprovement(intern InternDTO, observation string) string {
	if strings.Contains(observation, "表达") || intern.Skills["沟通协作"] < 72 {
		return "下次同步时先讲结论、再讲依据和风险，减少只描述过程的情况。"
	}
	return "复盘里需要补充“为什么这样做”的判断依据，让任务结果能连接到业务指标。"
}

func firstDeliverable(intern InternDTO) string {
	if len(intern.PhasePlan) == 0 {
		return intern.Position + "岗标准化任务复盘"
	}
	return intern.PhasePlan[0].Deliverable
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
