package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"intern-energy-station/server/internal/model"
	"intern-energy-station/server/internal/repository"
)

const promptVersion = "ai-hr-v2"

type AITraceDTO struct {
	ID            uint   `json:"id"`
	Provider      string `json:"provider"`
	Model         string `json:"model"`
	PromptVersion string `json:"promptVersion"`
	UsedFallback  bool   `json:"usedFallback"`
	LatencyMs     int    `json:"latencyMs"`
	ErrorMessage  string `json:"errorMessage,omitempty"`
	Disclaimer    string `json:"disclaimer"`
}

type WeeklyAISignals struct {
	Summary                string   `json:"summary"`
	Highlights             []string `json:"highlights"`
	Blockers               []string `json:"blockers"`
	ConfusionSignals       []string `json:"confusionSignals"`
	EmotionSignals         []string `json:"emotionSignals"`
	InitiativeSignals      []string `json:"initiativeSignals"`
	NeedsMentorSupport     bool     `json:"needsMentorSupport"`
	RoleUnderstandingScore int      `json:"roleUnderstandingScore"`
	CommunicationRiskScore int      `json:"communicationRiskScore"`
	LearningAgilityScore   int      `json:"learningAgilityScore"`
	EvidenceQuotes         []string `json:"evidenceQuotes"`
	SuggestedMentorAction  string   `json:"suggestedMentorAction"`
	FollowUpQuestions      []string `json:"followUpQuestions"`
	Uncertainty            string   `json:"uncertainty"`
	Confidence             float64  `json:"confidence"`
}

type MentorAIFeedback struct {
	PositiveFeedback string     `json:"positiveFeedback"`
	ImprovementPoint string     `json:"improvementPoint"`
	NextWeekAction   string     `json:"nextWeekAction"`
	MentorTalkScript string     `json:"mentorTalkScript"`
	RiskReminder     string     `json:"riskReminder"`
	EvidenceUsed     []string   `json:"evidenceUsed"`
	Confidence       float64    `json:"confidence"`
	AITrace          AITraceDTO `json:"aiTrace"`
}

type FitAIResult struct {
	LLMConclusion          string     `json:"llmConclusion"`
	InterviewQuestions     []string   `json:"interviewQuestions"`
	DevelopmentSuggestions []string   `json:"developmentSuggestions"`
	RiskExplanation        string     `json:"riskExplanation"`
	Confidence             float64    `json:"confidence"`
	AITrace                AITraceDTO `json:"aiTrace"`
}

type HRInterventionAdvice struct {
	InternID            uint            `json:"internId"`
	RiskSummary         string          `json:"riskSummary"`
	TalkScript          string          `json:"talkScript"`
	NextWeekCheckpoints []string        `json:"nextWeekCheckpoints"`
	OwnerSuggestion     string          `json:"ownerSuggestion"`
	UrgencyReason       string          `json:"urgencyReason"`
	AITrace             AITraceDTO      `json:"aiTrace"`
	Scorecard           ScorecardResult `json:"scorecard"`
	Disclaimer          string          `json:"disclaimer"`
}

type LLMService struct {
	repo            *repository.Repository
	enabled         bool
	provider        string
	baseURL         string
	apiKey          string
	model           string
	timeout         time.Duration
	fallbackEnabled bool
	client          *http.Client
}

func NewLLMService(repo *repository.Repository) *LLMService {
	timeoutSeconds := getEnvInt("AI_TIMEOUT_SECONDS", 20)
	return &LLMService{
		repo:            repo,
		enabled:         getEnvBool("AI_ENABLED", false),
		provider:        getEnv("AI_PROVIDER", "local"),
		baseURL:         getEnv("AI_BASE_URL", "https://api.hunyuan.cloud.tencent.com/v1"),
		apiKey:          os.Getenv("AI_API_KEY"),
		model:           getEnv("AI_MODEL", "hunyuan-turbos-latest"),
		timeout:         time.Duration(timeoutSeconds) * time.Second,
		fallbackEnabled: getEnvBool("AI_FALLBACK_ENABLED", true),
		client:          &http.Client{Timeout: time.Duration(timeoutSeconds) * time.Second},
	}
}

func (s *LLMService) GenerateWeeklySignals(intern InternDTO, content string, summary WeeklySummary) (WeeklyAISignals, AITraceDTO) {
	fallback := localWeeklySignals(intern, content, summary)
	prompt := buildWeeklyReportPrompt(intern, content, summary)
	var result WeeklyAISignals
	trace := s.callJSON(intern.ID, "weekly_report", prompt, fallback, &result)
	normalizeWeeklySignals(&result, fallback)
	return result, trace
}

func (s *LLMService) GenerateMentorFeedback(intern InternDTO, observation string, recentReports []WeeklyReportDTO) (MentorAIFeedback, AITraceDTO) {
	fallback := localMentorFeedback(intern, observation)
	prompt := buildMentorFeedbackPrompt(intern, observation, recentReports)
	var result MentorAIFeedback
	trace := s.callJSON(intern.ID, "mentor_feedback", prompt, fallback, &result)
	normalizeMentorFeedback(&result, fallback)
	result.AITrace = trace
	return result, trace
}

func (s *LLMService) GenerateFitConclusion(intern InternDTO, analysis FitAnalysis) (FitAIResult, AITraceDTO) {
	fallback := localFitAIResult(intern, analysis)
	prompt := buildFitAnalysisPrompt(intern, analysis)
	var result FitAIResult
	trace := s.callJSON(intern.ID, "fit_analysis", prompt, fallback, &result)
	normalizeFitAIResult(&result, fallback)
	result.AITrace = trace
	return result, trace
}

func (s *LLMService) GenerateHRInterventionAdvice(intern InternDTO) (HRInterventionAdvice, AITraceDTO) {
	fallback := localHRAdvice(intern)
	prompt := buildHRInterventionPrompt(intern)
	var result HRInterventionAdvice
	trace := s.callJSON(intern.ID, "hr_intervention", prompt, fallback, &result)
	normalizeHRAdvice(&result, fallback)
	result.InternID = intern.ID
	result.AITrace = trace
	result.Disclaimer = Disclaimer
	return result, trace
}

func buildWeeklyReportPrompt(intern InternDTO, content string, summary WeeklySummary) string {
	return strings.TrimSpace(`
Prompt Version: ai-hr-v2

任务目标：
你是 AI-HR 信号抽取助手。请只从实习生周报中抽取结构化成长信号，辅助后续规则引擎计算风险与适岗度。

输入数据：
实习生画像 JSON：
` + toJSON(intern) + `

本地规则初步周报总结 JSON：
` + toJSON(summary) + `

周报原文：
` + content + `

输出 JSON Schema：
{
  "summary": "",
  "highlights": [],
  "blockers": [],
  "confusionSignals": [],
  "emotionSignals": [],
  "initiativeSignals": [],
  "needsMentorSupport": true,
  "roleUnderstandingScore": 0,
  "communicationRiskScore": 0,
  "learningAgilityScore": 0,
  "evidenceQuotes": [],
  "followUpQuestions": [],
  "suggestedMentorAction": "",
  "uncertainty": "",
  "confidence": 0.0
}

判断边界：
- riskLevel、fitScore、conversionAdvice 由规则引擎计算，你不得直接决定。
- evidenceQuotes 必须逐字来自周报原文，不得编造或改写。
- 如果周报信息不足，followUpQuestions 必须给 2-3 个追问。
- 如果没有明显风险，不要强行输出负面信号。
- confidence 使用 0-1 浮点数；低于 0.6 时，uncertainty 必须说明不确定原因。

禁止事项：
- 不输出 Markdown，不输出解释文字，只输出一个严格 JSON object。
- 不使用“录用 / 不录用 / 淘汰”等最终裁决词。

人工确认说明：
AI 仅作辅助参考，最终结论需由 HR / 导师 / 招聘确认。`)
}

func buildMentorFeedbackPrompt(intern InternDTO, observation string, recentReports []WeeklyReportDTO) string {
	return strings.TrimSpace(`
Prompt Version: ai-hr-v2

任务目标：
你是导师 1v1 反馈助手。请基于实习生画像、风险证据、最近周报和导师观察，生成积极、具体、可执行的三段式反馈。

输入数据：
实习生画像 JSON：
` + toJSON(intern) + `

最近周报 JSON：
` + toJSON(recentReports) + `

导师观察：
` + observation + `

输出 JSON Schema：
{
  "positiveFeedback": "",
  "improvementPoint": "",
  "nextWeekAction": "",
  "mentorTalkScript": "",
  "riskReminder": "",
  "evidenceUsed": [],
  "confidence": 0.0
}

判断边界：
- positiveFeedback 必须先肯定已完成交付或已出现的努力。
- improvementPoint 只能指出一个最关键改进点。
- nextWeekAction 必须可验证，例如“下周三前提交一页需求拆解”。
- mentorTalkScript 要像真实 1v1 沟通话术，不要像公文。
- evidenceUsed 必须来自周报、导师观察或风险证据，不得编造。

禁止事项：
- 不输出 Markdown，不输出解释文字，只输出一个严格 JSON object。
- 不给人格评价，不贴负面标签，不把风险等级当成最终结论。

人工确认说明：
AI 仅作辅助参考，反馈内容需由导师确认后同步为过程证据。`)
}

func buildFitAnalysisPrompt(intern InternDTO, analysis FitAnalysis) string {
	return strings.TrimSpace(`
Prompt Version: ai-hr-v2

任务目标：
你是招聘适岗观察助手。请基于规则引擎已经计算好的适岗分析，生成转正观察摘要、面谈问题、培养建议和风险解释。

输入数据：
实习生画像 JSON：
` + toJSON(intern) + `

规则引擎适岗分析 JSON：
` + toJSON(analysis) + `

输出 JSON Schema：
{
  "llmConclusion": "",
  "interviewQuestions": [],
  "developmentSuggestions": [],
  "riskExplanation": "",
  "confidence": 0.0
}

判断边界：
- 不允许修改 fit、dimensions、riskPenalty、talentPoolTag。
- llmConclusion 必须明确“不是最终录用结论”。
- interviewQuestions 至少 3 个，围绕当前风险和岗位能力。
- developmentSuggestions 至少 2 个，必须可落地。
- riskExplanation 必须引用 processEvidence 或 riskTags。
- 可使用“强推荐观察 / 继续观察 / 需重点干预”，不得使用最终裁决词。

禁止事项：
- 不输出 Markdown，不输出解释文字，只输出一个严格 JSON object。
- 不输出“建议录用 / 不录用 / 淘汰”等最终录用裁决。

人工确认说明：
适岗度只作过程数据辅助，招聘、HR 和业务面试保留最终确认权。`)
}

func buildHRInterventionPrompt(intern InternDTO) string {
	return strings.TrimSpace(`
Prompt Version: ai-hr-v2

任务目标：
你是 HRBP 干预建议助手。请基于风险证据链生成 HR / 导师可执行的沟通话术和下周检查点。

输入数据：
实习生画像 JSON：
` + toJSON(intern) + `

输出 JSON Schema：
{
  "riskSummary": "",
  "talkScript": "",
  "nextWeekCheckpoints": [],
  "ownerSuggestion": "",
  "urgencyReason": "",
  "confidence": 0.0
}

判断边界：
- riskSummary 要说明风险来自哪些证据。
- talkScript 分为“HR 话术”和“导师话术”两段。
- nextWeekCheckpoints 必须是可检查事项。
- ownerSuggestion 必须明确建议由 HR、导师还是招聘跟进。
- urgencyReason 要解释为什么现在需要处理。
- 不得直接修改风险等级或跟进状态。

禁止事项：
- 不输出 Markdown，不输出解释文字，只输出一个严格 JSON object。
- 不使用惩罚式、威胁式或最终裁决式表达。

人工确认说明：
AI 仅作辅助参考，最终干预动作需由 HR / 导师确认。`)
}

func (s *LLMService) callJSON(internID uint, scenario, input string, fallback any, target any) AITraceDTO {
	start := time.Now()
	output := ""
	errorMessage := ""
	usedFallback := true

	if s.enabled && s.apiKey != "" {
		content, err := s.requestJSON(input)
		if err == nil {
			cleaned := extractJSON(content)
			if err := json.Unmarshal([]byte(cleaned), target); err == nil {
				output = cleaned
				usedFallback = false
			} else {
				errorMessage = "AI 返回 JSON 无法解析：" + err.Error()
			}
		} else {
			errorMessage = err.Error()
		}
	} else if s.enabled && s.apiKey == "" {
		errorMessage = "AI_ENABLED=true 但未配置 AI_API_KEY"
	}

	if usedFallback {
		bytes, _ := json.Marshal(fallback)
		output = string(bytes)
		_ = json.Unmarshal(bytes, target)
		if !s.fallbackEnabled && errorMessage == "" {
			errorMessage = "AI fallback disabled, but local fallback kept demo runnable"
		}
	}

	trace := model.AITrace{
		InternID:      internID,
		Scenario:      scenario,
		Provider:      s.provider,
		Model:         s.model,
		PromptVersion: promptVersion,
		InputPreview:  preview(input, 500),
		OutputPreview: preview(output, 500),
		UsedFallback:  usedFallback,
		LatencyMs:     int(time.Since(start).Milliseconds()),
		ErrorMessage:  errorMessage,
	}
	_ = s.repo.CreateAITrace(&trace)
	return toAITraceDTO(trace)
}

func (s *LLMService) requestJSON(input string) (string, error) {
	if s.apiKey == "" {
		return "", errors.New("missing AI_API_KEY")
	}
	endpoint := strings.TrimRight(s.baseURL, "/")
	if !strings.HasSuffix(endpoint, "/chat/completions") {
		endpoint += "/chat/completions"
	}
	payload := map[string]any{
		"model": s.model,
		"messages": []map[string]string{
			{"role": "system", "content": "你是一个 AI-HR 信号抽取与建议生成助手，Prompt Version 为 ai-hr-v2。必须输出严格 JSON object，不得输出 Markdown。你只负责非结构化信号抽取和建议生成，不直接决定风险等级、适岗分或录用结论；最终由 HR / 导师 / 招聘人工确认。"},
			{"role": "user", "content": input},
		},
		"temperature": 0.2,
		"response_format": map[string]string{
			"type": "json_object",
		},
	}
	body, _ := json.Marshal(payload)
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+s.apiKey)

	response, err := s.client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	responseBody, _ := io.ReadAll(io.LimitReader(response.Body, 1_000_000))
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", errors.New("AI API status " + strconv.Itoa(response.StatusCode) + ": " + preview(string(responseBody), 200))
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(responseBody, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 || strings.TrimSpace(parsed.Choices[0].Message.Content) == "" {
		return "", errors.New("AI API returned empty choices")
	}
	return parsed.Choices[0].Message.Content, nil
}

func localWeeklySignals(intern InternDTO, content string, summary WeeklySummary) WeeklyAISignals {
	signals := ExtractReportSignals(content, summary)
	emotions := matchedKeywords(content, []string{"焦虑", "担心", "压力", "跟不上", "沮丧"})
	initiatives := signals.GoodWords
	triggerWords := append([]string{}, signals.HelpWords...)
	triggerWords = append(triggerWords, emotions...)
	triggerWords = append(triggerWords, initiatives...)
	quotes := evidenceQuotesFromContent(content, triggerWords)
	if len(quotes) == 0 {
		quotes = []string{preview(content, 36)}
	}
	confidence := 0.82
	uncertainty := ""
	if len([]rune(strings.TrimSpace(content))) < 20 {
		confidence = 0.55
		uncertainty = "周报文本较短，无法充分判断角色理解、沟通风险和学习敏捷度，需要补充上下文。"
	}
	return WeeklyAISignals{
		Summary:                summary.BrightSpot + " " + summary.Blocker,
		Highlights:             defaultStrings(summary.Highlights, []string{summary.BrightSpot}),
		Blockers:               defaultStrings(summary.Blockers, []string{summary.Blocker}),
		ConfusionSignals:       signals.HelpWords,
		EmotionSignals:         emotions,
		InitiativeSignals:      initiatives,
		NeedsMentorSupport:     signals.NeedSupport,
		RoleUnderstandingScore: clampInt(intern.Progress-8, 0, 100),
		CommunicationRiskScore: boolScore(signals.NeedSupport, 76, 35),
		LearningAgilityScore:   clampInt(intern.Skills["学习敏捷"], 0, 100),
		EvidenceQuotes:         uniqueStrings(quotes),
		SuggestedMentorAction:  "安排一次 30 分钟任务澄清沟通，确认目标、优先级和交付标准。",
		FollowUpQuestions: []string{
			"你不清楚的是任务目标、优先级，还是交付标准？",
			"目前最卡的是业务理解、工具使用，还是沟通协作？",
			"你希望导师下周给你哪种支持？",
		},
		Uncertainty: uncertainty,
		Confidence:  confidence,
	}
}

func evidenceQuotesFromContent(content string, keywords []string) []string {
	content = strings.TrimSpace(content)
	if content == "" {
		return []string{}
	}
	result := []string{}
	lower := strings.ToLower(content)
	for _, keyword := range keywords {
		if keyword == "" {
			continue
		}
		index := strings.Index(lower, strings.ToLower(keyword))
		if index < 0 {
			continue
		}
		runes := []rune(content)
		keywordRuneStart := len([]rune(content[:index]))
		start := maxIntValue(0, keywordRuneStart-10)
		end := minIntValue(len(runes), keywordRuneStart+len([]rune(keyword))+18)
		result = append(result, strings.TrimSpace(string(runes[start:end])))
	}
	return uniqueStrings(result)
}

func localMentorFeedback(intern InternDTO, observation string) MentorAIFeedback {
	positiveEvidence := bestObservationQuote(observation, []string{"完成", "交付", "主动", "复盘", "优化", "提前", "记录", "推进", "做得很好", "很棒", "完美"})
	improvementEvidence := bestObservationQuote(observation, []string{"会议表达", "表达偏少", "归因", "不清晰", "不够清晰", "不知道", "不清楚", "没方向", "焦虑", "很差", "没有进步", "不行"})
	positive := mentorPositiveFeedback(intern, positiveEvidence, observation)
	improvement := mentorImprovementPoint(intern, improvementEvidence, observation)
	nextAction := mentorNextWeekAction(intern, improvementEvidence, observation)
	talkScript := mentorTalkScript(intern, improvementEvidence, observation)
	return MentorAIFeedback{
		PositiveFeedback: positive,
		ImprovementPoint: improvement,
		NextWeekAction:   nextAction,
		MentorTalkScript: talkScript,
		RiskReminder:     "当前风险依据包括：" + strings.Join(intern.RiskEvidence[:minIntValue(len(intern.RiskEvidence), 2)], "；"),
		EvidenceUsed:     uniqueStrings(append([]string{trimForEvidence(observation)}, intern.RiskEvidence...)),
		Confidence:       0.8,
	}
}

func bestObservationQuote(observation string, keywords []string) string {
	if quote := sentenceQuoteFromContent(observation, keywords); quote != "" {
		return quote
	}
	quotes := evidenceQuotesFromContent(observation, keywords)
	if len(quotes) > 0 {
		return quotes[0]
	}
	return ""
}

func sentenceQuoteFromContent(content string, keywords []string) string {
	parts := strings.FieldsFunc(content, func(r rune) bool {
		return r == '。' || r == '！' || r == '？' || r == '\n' || r == ';' || r == '；'
	})
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		for _, keyword := range keywords {
			if keyword != "" && strings.Contains(strings.ToLower(trimmed), strings.ToLower(keyword)) {
				if len([]rune(trimmed)) <= 90 {
					return trimmed
				}
				return preview(trimmed, 90)
			}
		}
	}
	return ""
}

func mentorPositiveFeedback(intern InternDTO, positiveEvidence, observation string) string {
	if positiveEvidence != "" {
		return intern.Name + "本周有明确可肯定的过程证据：“" + positiveEvidence + "”。这说明 TA 已经在按岗位节奏推进基础交付，反馈时可以先肯定这部分稳定动作。"
	}
	if isJudgmentOnlyObservation(observation) {
		return "这条观察目前更像结论，缺少可验证事实。建议导师先补充一个具体场景，再肯定 " + intern.Name + " 已参与的基础任务或已暴露出的真实卡点，避免只用负面标签开场。"
	}
	return intern.Name + "已参与 " + intern.Position + " 岗基础交付，本次反馈可以先肯定 TA 愿意暴露问题并进入复盘，这是后续改进的起点。"
}

func mentorImprovementPoint(intern InternDTO, improvementEvidence, observation string) string {
	if strings.Contains(observation, "会议表达") || strings.Contains(observation, "表达偏少") {
		return "最关键改进点是会议表达：下次同步时先用 30 秒说明目标、判断依据和需要确认的问题，避免只在会后补充零散信息。"
	}
	if strings.Contains(observation, "归因") || strings.Contains(observation, "指标") {
		return "最关键改进点是业务归因：复盘时不要只描述现象，需要把指标变化拆成假设、证据和下一步验证动作。"
	}
	if isJudgmentOnlyObservation(observation) {
		return "最关键改进点不是继续评价“做得差”，而是把问题落到一个可观察行为：请导师补充具体交付、会议表现或反馈吸收中的一个事实。"
	}
	if improvementEvidence != "" {
		return "最关键改进点来自观察记录：“" + improvementEvidence + "”。建议本周只聚焦这一项，避免一次反馈塞入多个方向。"
	}
	return "最关键改进点是把工作过程结构化：先讲目标，再讲尝试和结果，最后说明下一步需要导师确认的判断。"
}

func mentorNextWeekAction(intern InternDTO, improvementEvidence, observation string) string {
	if strings.Contains(observation, "复盘样例") || strings.Contains(observation, "归因") || strings.Contains(observation, "指标") {
		return "下周三前提交一页业务指标复盘：包含指标变化、可能原因、证据来源、下一步验证动作，由导师按“是否有假设和证据”确认。"
	}
	if strings.Contains(observation, "会议表达") || strings.Contains(observation, "表达偏少") {
		return "下周至少在一次项目同步会上主动发言 1 次，提前写好 3 句话：本周目标、当前判断、需要导师确认的问题，并在会后由导师记录反馈。"
	}
	if isJudgmentOnlyObservation(observation) {
		return "下次 1v1 前，导师先补充一个具体场景；" + intern.Name + "下周提交一份“目标-动作-结果-卡点”的 4 行复盘，作为是否进步的可验证证据。"
	}
	if improvementEvidence != "" {
		return "下周围绕“" + improvementEvidence + "”提交一个可检查交付物，并在 1v1 中说明目标、结果和下一步调整。"
	}
	return "下周提交一份围绕目标、尝试、结果、下一步的结构化复盘，由导师按完成标准确认。"
}

func mentorTalkScript(intern InternDTO, improvementEvidence, observation string) string {
	if strings.Contains(observation, "会议表达") || strings.Contains(observation, "归因") || strings.Contains(observation, "指标") {
		return "建议导师开场：“我看到你本周基础任务完成了，但会议表达和指标归因还可以更清楚。我们不泛泛评价，先拿一个具体需求或指标看：你的判断依据是什么，下一步想验证什么？”"
	}
	if isJudgmentOnlyObservation(observation) {
		return "建议导师开场：“我先不说‘做得差’这种结论。我们一起找一个具体场景：哪次交付没有达到预期？差距是目标理解、方法选择，还是反馈后没有调整？”"
	}
	return "建议导师开场：“我们先把这周最关键的一件事拆清楚：你完成了什么、为什么这么判断、下一步希望我帮你确认什么？”"
}

func isJudgmentOnlyObservation(observation string) bool {
	trimmed := strings.TrimSpace(observation)
	if trimmed == "" {
		return false
	}
	hasHarshJudgment := strings.Contains(trimmed, "很差") || strings.Contains(trimmed, "没有进步") || strings.Contains(trimmed, "不行") || strings.Contains(trimmed, "糟糕")
	hasConcreteSignal := strings.Contains(trimmed, "会议") || strings.Contains(trimmed, "任务") || strings.Contains(trimmed, "交付") || strings.Contains(trimmed, "周报") || strings.Contains(trimmed, "指标") || strings.Contains(trimmed, "复盘")
	return hasHarshJudgment && !hasConcreteSignal
}

func localFitAIResult(intern InternDTO, analysis FitAnalysis) FitAIResult {
	riskReference := "风险解释引用过程证据：" + strings.Join(analysis.ProcessEvidence[:minIntValue(len(analysis.ProcessEvidence), 2)], "；")
	if len(analysis.ProcessEvidence) == 0 {
		riskReference = "风险解释引用风险标签：" + strings.Join(analysis.RiskTags, "；")
	}
	return FitAIResult{
		LLMConclusion:          intern.Name + "当前适岗度 " + itoa(analysis.Fit) + " 分，人才池标签为「" + analysis.TalentPoolTag + "」。该结论来自过程数据，不代表最终录用结论。",
		InterviewQuestions:     analysis.InterviewQuestions,
		DevelopmentSuggestions: []string{"围绕最近一次过程证据追问真实贡献。", "要求候选人复盘一次吸收导师反馈后的变化。"},
		RiskExplanation:        "风险惩罚 -" + itoa(analysis.RiskPenalty) + " 来自当前风险等级和过程证据链。" + riskReference,
		Confidence:             0.79,
	}
}

func localHRAdvice(intern InternDTO) HRInterventionAdvice {
	checkpoints := []string{
		"确认 " + intern.Position + " 岗本周唯一优先交付物。",
		"导师在 3 个工作日内给一次结构化反馈。",
		"下周复盘时检查风险证据是否减少。",
	}
	if len(intern.PhasePlan) > 0 {
		checkpoints[2] = "下周复盘时检查：" + intern.PhasePlan[0].EvaluationStandard
	}
	return HRInterventionAdvice{
		InternID:            intern.ID,
		RiskSummary:         intern.Name + "当前为" + intern.Risk + "风险，主要依据是：" + strings.Join(intern.RiskEvidence, "；"),
		TalkScript:          "建议 HR / 导师开场：“我们看到你最近有一些过程信号，不是为了评价你，而是想帮你把下周最关键的一件事拆清楚。”",
		NextWeekCheckpoints: checkpoints,
		OwnerSuggestion:     "建议负责人：" + intern.Owner,
		UrgencyReason:       "风险已影响任务节奏或目标理解，需要在下一轮周报前完成一次澄清。",
		Disclaimer:          Disclaimer,
	}
}

func toAITraceDTO(trace model.AITrace) AITraceDTO {
	return AITraceDTO{
		ID:            trace.ID,
		Provider:      trace.Provider,
		Model:         trace.Model,
		PromptVersion: trace.PromptVersion,
		UsedFallback:  trace.UsedFallback,
		LatencyMs:     trace.LatencyMs,
		ErrorMessage:  trace.ErrorMessage,
		Disclaimer:    Disclaimer,
	}
}

func extractJSON(text string) string {
	text = strings.TrimSpace(text)
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start >= 0 && end > start {
		return text[start : end+1]
	}
	return text
}

func preview(text string, limit int) string {
	text = strings.TrimSpace(text)
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "..."
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func getEnvBool(key string, fallback bool) bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if value == "" {
		return fallback
	}
	return value == "true" || value == "1" || value == "yes"
}

func getEnvInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func boolScore(condition bool, yes, no int) int {
	if condition {
		return yes
	}
	return no
}

func defaultStrings(items []string, fallback []string) []string {
	if len(items) > 0 {
		return items
	}
	return fallback
}

func normalizeWeeklySignals(result *WeeklyAISignals, fallback WeeklyAISignals) {
	if result.Summary == "" {
		result.Summary = fallback.Summary
	}
	if len(result.Highlights) == 0 {
		result.Highlights = fallback.Highlights
	}
	if len(result.Blockers) == 0 {
		result.Blockers = fallback.Blockers
	}
	if len(result.FollowUpQuestions) == 0 {
		result.FollowUpQuestions = fallback.FollowUpQuestions
	}
	if len(result.EvidenceQuotes) == 0 {
		result.EvidenceQuotes = fallback.EvidenceQuotes
	}
	if result.SuggestedMentorAction == "" {
		result.SuggestedMentorAction = fallback.SuggestedMentorAction
	}
	if result.Confidence == 0 {
		result.Confidence = fallback.Confidence
	}
	if result.Confidence < 0.6 && result.Uncertainty == "" {
		result.Uncertainty = "模型置信度低于 0.6，当前周报证据不足，需要 HR / 导师结合上下文人工确认。"
	}
}

func normalizeMentorFeedback(result *MentorAIFeedback, fallback MentorAIFeedback) {
	if result.PositiveFeedback == "" {
		*result = fallback
	}
}

func normalizeFitAIResult(result *FitAIResult, fallback FitAIResult) {
	if result.LLMConclusion == "" {
		*result = fallback
	}
}

func normalizeHRAdvice(result *HRInterventionAdvice, fallback HRInterventionAdvice) {
	if result.RiskSummary == "" {
		*result = fallback
	}
}
