package service

import (
	"strings"
	"testing"
	"time"

	"intern-energy-station/server/internal/model"
)

func TestScorecardV4RiskCalibration(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name          string
		intern        model.Intern
		reports       []model.WeeklyReport
		feedbacks     []model.MentorFeedback
		intervention  model.Intervention
		minRiskScore  int
		wantRiskLevel []string
		wantRiskType  string
		wantGuardrail string
	}{
		{
			name:   "迷茫低自评至少黄色",
			intern: testIntern(86, 82, 2, 4),
			reports: []model.WeeklyReport{testReport(
				"我不清楚方向，不知道任务优先级，有点焦虑，希望导师支持。",
				4,
				true,
				now,
			)},
			intervention:  testIntervention("已缓解", now.Add(-time.Hour)),
			minRiskScore:  30,
			wantRiskLevel: []string{"黄色", "橙色", "红色"},
			wantGuardrail: "强风险信号保护线",
		},
		{
			name:   "任务严重滞后触发红色保护线",
			intern: testIntern(55, 58, 8, 4),
			reports: []model.WeeklyReport{testReport(
				"任务推进不顺，我不清楚方向，希望导师支持。",
				4,
				true,
				now,
			)},
			minRiskScore:  70,
			wantRiskLevel: []string{"红色"},
			wantGuardrail: "红色保护线",
		},
		{
			name:   "高潜力主动复盘保持绿色",
			intern: testIntern(92, 88, 1, 8),
			reports: []model.WeeklyReport{testReport(
				"本周主动复盘并提前完成任务，补充资料后优化了需求拆解。",
				8,
				false,
				now,
			)},
			minRiskScore:  0,
			wantRiskLevel: []string{"绿色"},
		},
		{
			name:          "导师长期无反馈至少黄色且类型为反馈缺失",
			intern:        testIntern(88, 82, 10, 8),
			reports:       []model.WeeklyReport{testReport("本周按计划完成任务，等待导师反馈。", 8, false, now)},
			intervention:  testIntervention("待跟进", now.Add(-24*time.Hour)),
			minRiskScore:  30,
			wantRiskLevel: []string{"黄色", "橙色", "红色"},
			wantRiskType:  "反馈缺失",
		},
		{
			name:          "信息不足不能直接绿色无风险",
			intern:        testIntern(93, 86, 1, 8),
			reports:       nil,
			feedbacks:     nil,
			intervention:  model.Intervention{},
			minRiskScore:  30,
			wantRiskLevel: []string{"黄色", "橙色", "红色"},
			wantRiskType:  "信息不足",
			wantGuardrail: "过程证据不足",
		},
	}

	service := NewAssessmentService(nil)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scorecard := service.BuildScorecardAssessment(tt.intern, tt.reports, tt.feedbacks, tt.intervention)
			if scorecard.RiskScore < tt.minRiskScore {
				t.Fatalf("riskScore=%d, want >=%d", scorecard.RiskScore, tt.minRiskScore)
			}
			if !containsString(tt.wantRiskLevel, scorecard.RiskLevel) {
				t.Fatalf("riskLevel=%s, want one of %v", scorecard.RiskLevel, tt.wantRiskLevel)
			}
			if tt.wantRiskType != "" && scorecard.RiskType != tt.wantRiskType {
				t.Fatalf("riskType=%s, want %s", scorecard.RiskType, tt.wantRiskType)
			}
			if tt.wantGuardrail != "" && !containsJoined(scorecard.Guardrails, tt.wantGuardrail) && !containsJoined(scorecard.EvidenceSummary, tt.wantGuardrail) {
				t.Fatalf("guardrails=%v evidence=%v, want contains %q", scorecard.Guardrails, scorecard.EvidenceSummary, tt.wantGuardrail)
			}
		})
	}
}

func TestScorecardV4FollowUpAndFit(t *testing.T) {
	now := time.Now()
	service := NewAssessmentService(nil)

	t.Run("已缓解后出现新风险重新待跟进", func(t *testing.T) {
		intern := testIntern(86, 82, 2, 4)
		report := testReport("我还是不清楚方向，有点焦虑，希望导师继续支持。", 4, true, now)
		intervention := testIntervention("已缓解", now.Add(-2*time.Hour))
		scorecard := service.BuildScorecardAssessment(intern, []model.WeeklyReport{report}, nil, intervention)
		status := resolveFollowUpStatus(scorecard.RiskLevel, latestReportSeverity([]model.WeeklyReport{report}, intern), []model.WeeklyReport{report}, intervention)
		if status != "待跟进" {
			t.Fatalf("followUpStatus=%s, want 待跟进", status)
		}
		if !containsJoined(scorecard.Guardrails, "重新打开观察") {
			t.Fatalf("guardrails=%v, want reopen observation guardrail", scorecard.Guardrails)
		}
	})

	t.Run("适岗度展示风险新鲜度惩罚", func(t *testing.T) {
		intern := testIntern(86, 82, 2, 4)
		report := testReport("我不清楚方向，不知道任务优先级，有点焦虑，希望导师支持。", 4, true, now)
		scorecard := service.BuildScorecardAssessment(intern, []model.WeeklyReport{report}, nil, model.Intervention{})
		if scorecard.RiskPenalty < 3 {
			t.Fatalf("riskPenalty=%d, want >=3", scorecard.RiskPenalty)
		}
		if scorecard.FitScore >= weightedCheckScore(scorecard.FitChecks) {
			t.Fatalf("fitScore=%d should include penalty below base score", scorecard.FitScore)
		}
	})

	t.Run("自评分与过程矛盾拉高一致性风险", func(t *testing.T) {
		intern := testIntern(62, 70, 2, 9)
		report := testReport("本周自我感觉很好。", 9, false, now)
		scorecard := service.BuildScorecardAssessment(intern, []model.WeeklyReport{report}, nil, model.Intervention{})
		check := findCheck(scorecard.RiskChecks, "self_consistency_risk")
		if check.RawScore < 7 {
			t.Fatalf("self consistency rawScore=%d, want >=7", check.RawScore)
		}
		if !containsJoined(check.Evidence, "不一致") {
			t.Fatalf("evidence=%v, want inconsistency evidence", check.Evidence)
		}
	})
}

func testIntern(progress, aiUsage, feedbackDays, selfScore int) model.Intern {
	return model.Intern{
		ID:            1,
		Name:          "测试实习生",
		Position:      "产品",
		Stage:         "第 3 周",
		Progress:      progress,
		ProgressBase:  progress,
		Fit:           progress,
		RiskLevel:     riskLevelFromScore(maxIntValue(0, 100-progress)),
		SelfScore:     selfScore,
		FeedbackDays:  feedbackDays,
		AIUsage:       aiUsage,
		WeeklyLog:     "本周完成基础任务。",
		PhasePlanJSON: toJSON([]PhasePlan{{Phase: "30 天", StageGoal: "熟悉业务", WeeklyTasks: []string{"完成基础任务"}, Deliverable: "任务复盘", EvaluationStandard: "导师确认"}}),
		SkillsJSON:    toJSON(map[string]int{"学习敏捷": progress, "沟通协作": progress, "业务理解": progress, "AI 协作": aiUsage}),
	}
}

func testReport(content string, selfScore int, needSupport bool, createdAt time.Time) model.WeeklyReport {
	return model.WeeklyReport{
		InternID:          1,
		Content:           content,
		SelfScore:         selfScore,
		NeedMentorSupport: needSupport,
		AISummaryJSON:     toJSON(WeeklySummary{NeedSupport: needSupport}),
		CreatedAt:         createdAt,
	}
}

func testIntervention(status string, updatedAt time.Time) model.Intervention {
	return model.Intervention{
		ID:        1,
		InternID:  1,
		Status:    status,
		UpdatedAt: updatedAt,
	}
}

func findCheck(checks []ScorecardCheck, key string) ScorecardCheck {
	for _, check := range checks {
		if check.Key == key {
			return check
		}
	}
	return ScorecardCheck{}
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func containsJoined(items []string, needle string) bool {
	return strings.Contains(strings.Join(items, "；"), needle)
}
