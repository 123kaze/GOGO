import React, { useState } from 'react';
import { CheckCircle2, FileText, MessageSquareText, PackageCheck, Radar, Target, UploadCloud } from 'lucide-react';
import { AIBox, ManualNotice, PanelHeader, RiskBadge, StatusBadge } from '../components/common';
import { AIReasoningPanel } from '../components/AIReasoningPanel';
import { ArtifactDocumentModal } from '../components/ArtifactDocumentModal';
import { EvaluationSummaryPanel } from '../components/EvaluationSummaryPanel';
import { SkillRadar } from '../components/SkillRadar';
import { makeWeeklySummary } from '../utils/aiCopy';

export function InternView({
  selected,
  report,
  setReport,
  selfScore,
  setSelfScore,
  summaryOverride,
  aiSignals,
  aiTrace,
  onSubmitReport,
  isSubmitting,
  reportStatus,
  artifacts = [],
  mentorReviews = [],
  evaluationSummary,
  enterpriseStatus,
  isEnterpriseSaving,
  onCreateArtifact,
}) {
  const [followUpAnswer, setFollowUpAnswer] = useState('');
  const [openArtifact, setOpenArtifact] = useState(null);
  const [artifactForm, setArtifactForm] = useState({
    title: `${selected.position}岗本周交付复盘`,
    type: selected.position === '研发' ? 'code' : selected.position === '销售' ? 'customer' : 'analysis',
    link: '',
    description: '围绕本周任务沉淀一份可被导师评价的过程交付。',
    selfReflection: '我希望导师重点看目标、过程、结果和下一步是否清晰。',
  });
  const summary = summaryOverride || makeWeeklySummary(selected, report);
  const currentWeek = Number(selected.stage.match(/\d+/)?.[0] || 1);
  const activePhaseIndex = Math.min(2, Math.floor((currentWeek - 1) / 4));

  function submitArtifact() {
    if (!artifactForm.title.trim()) return;
    onCreateArtifact?.(artifactForm);
    setArtifactForm((current) => ({
      ...current,
      title: `${selected.position}岗本周交付复盘`,
      link: '',
    }));
  }

  return (
    <div className="content-grid intern-layout">
      <section className="panel wide">
        <PanelHeader
          icon={Target}
          title={`${selected.name}的 30/60/90 天成长路径`}
          desc={`${selected.position}岗 · ${selected.stage} · 导师 ${selected.mentor}`}
        />
        <div className="phase-grid">
          {selected.phasePlan.map((phase, index) => (
            <article className={`phase-card ${index === activePhaseIndex ? 'active' : ''}`} key={phase.phase}>
              <div className="phase-heading">
                <CheckCircle2 size={18} />
                <span>{phase.phase}</span>
              </div>
              <h3>{phase.stageGoal}</h3>
              <dl>
                <dt>本周任务</dt>
                <dd>{phase.weeklyTasks.join(' / ')}</dd>
                <dt>交付物</dt>
                <dd>{phase.deliverable}</dd>
                <dt>完成标准</dt>
                <dd>{phase.evaluationStandard}</dd>
              </dl>
            </article>
          ))}
        </div>
      </section>

      <section className="panel">
        <PanelHeader icon={Radar} title="能力雷达" desc="来自任务、周报、反馈的综合评分" />
        <SkillRadar data={selected.skills} />
      </section>

      <section className="panel">
        <EvaluationSummaryPanel summary={evaluationSummary} compact />
      </section>

      <section className="panel wide">
        <PanelHeader icon={UploadCloud} title="我的工作交付物" desc="提交真实工作证据，供导师评价质量和改进动作" />
        <div className="form-grid artifact-form">
          <label>
            标题
            <input value={artifactForm.title} onChange={(event) => setArtifactForm({ ...artifactForm, title: event.target.value })} />
          </label>
          <label>
            类型
            <select value={artifactForm.type} onChange={(event) => setArtifactForm({ ...artifactForm, type: event.target.value })}>
              <option value="document">文档</option>
              <option value="code">代码 / PR</option>
              <option value="analysis">分析报告</option>
              <option value="customer">客户纪要</option>
              <option value="review">复盘</option>
              <option value="other">其他</option>
            </select>
          </label>
          <label className="wide-field">
            外部链接（可选）
            <input value={artifactForm.link} onChange={(event) => setArtifactForm({ ...artifactForm, link: event.target.value })} placeholder="不填也会生成内置表格文档" />
          </label>
          <label className="wide-field">
            描述
            <textarea value={artifactForm.description} onChange={(event) => setArtifactForm({ ...artifactForm, description: event.target.value })} />
          </label>
          <label className="wide-field">
            自我复盘
            <textarea value={artifactForm.selfReflection} onChange={(event) => setArtifactForm({ ...artifactForm, selfReflection: event.target.value })} />
          </label>
        </div>
        <div className="workflow-actions">
          <button className="primary-action" onClick={submitArtifact} disabled={isEnterpriseSaving}>
            <PackageCheck size={17} />
            {isEnterpriseSaving ? '提交中...' : '提交交付物'}
          </button>
          {enterpriseStatus && <span className="action-note">{enterpriseStatus}</span>}
        </div>
        <div className="artifact-list">
          {artifacts.length === 0 && <p className="empty-note">暂无交付物，提交后会进入导师评价和综合过程评价。</p>}
          {artifacts.slice(0, 4).map((artifact) => (
            <article className="artifact-card" key={artifact.id}>
              <span>{artifact.type} · {artifact.status}</span>
              <b>{artifact.title}</b>
              <p>{artifact.selfReflection || artifact.description}</p>
              <button className="artifact-link-button" onClick={() => setOpenArtifact(artifact)}>
                查看交付物文档
              </button>
            </article>
          ))}
        </div>
        <ArtifactDocumentModal artifact={openArtifact} intern={selected} onClose={() => setOpenArtifact(null)} />
      </section>

      <section className="panel">
        <PanelHeader icon={FileText} title="提交周报" desc="AI 会提取成长信号和求助点" />
        <textarea value={report} onChange={(event) => setReport(event.target.value)} />
        <label className="self-score-control">
          <span>本周自评分</span>
          <input
            type="range"
            min="1"
            max="10"
            value={selfScore}
            onChange={(event) => setSelfScore(Number(event.target.value))}
          />
          <b>{selfScore}</b>
        </label>
        <div className="workflow-actions">
          <button className="primary-action" onClick={onSubmitReport} disabled={isSubmitting}>
            {isSubmitting ? '生成中...' : '提交周报并生成 AI 总结'}
          </button>
          {reportStatus && <span className="action-note">{reportStatus}</span>}
        </div>
        {reportStatus && (
          <div className="assessment-impact">
            <span>当前风险 <RiskBadge risk={selected.risk} /></span>
            <span>适岗度 <b>{selected.fit}%</b></span>
            <span>跟进 <StatusBadge value={selected.followUpStatus} /></span>
          </div>
        )}
        <AIBox title="AI 周报总结">
          <div className="insight-list">
            <p><b>本周亮点：</b>{summary.brightSpot}</p>
            <p><b>当前卡点：</b>{summary.blocker}</p>
            <p><b>下周建议：</b>{summary.nextStep}</p>
            <p><b>导师支持：</b>{summary.needMentorSupport}</p>
          </div>
        </AIBox>
        {aiSignals && (
          <>
            <div className="follow-up-box">
              <b>AI 想进一步确认：</b>
              {(aiSignals.followUpQuestions || []).map((question) => (
                <button key={question} onClick={() => setFollowUpAnswer(question)}>
                  {question}
                </button>
              ))}
              <textarea
                value={followUpAnswer}
                onChange={(event) => setFollowUpAnswer(event.target.value)}
                placeholder="点击上方追问后，可在这里补充回答。"
              />
            </div>
            <AIReasoningPanel
              inputTypes={['周报文本', '本周自评分', '任务完成率', '岗位成长路径']}
              signals={{
                迷茫信号: aiSignals.confusionSignals,
                情绪信号: aiSignals.emotionSignals,
                主动性信号: aiSignals.initiativeSignals,
                导师支持: aiSignals.needsMentorSupport ? '需要' : '暂不需要',
              }}
              ruleResults={{
                当前风险: selected.risk,
                适岗度: `${selected.fit}%`,
                沟通风险: aiSignals.communicationRiskScore,
              }}
              evidence={aiSignals.evidenceQuotes}
              confidence={aiSignals.confidence}
              uncertainty={aiSignals.uncertainty}
              followUpQuestions={aiSignals.followUpQuestions}
              trace={aiTrace}
            />
          </>
        )}
      </section>

      <section className="panel">
        <PanelHeader icon={MessageSquareText} title="下一步建议" desc="让实习生明确现在该学什么" />
        <div className="recommend-list">
          <p>优先补齐：{getPositionFocus(selected.position)}</p>
          <p>本周交付：一份可被导师点评的标准化任务复盘。</p>
          <p>建议动作：预约 30 分钟一对一，围绕一个真实案例做反馈闭环。</p>
        </div>
        <ManualNotice text="成长建议由 AI 按岗位模板生成，实习生可带着建议找导师确认优先级。" />
      </section>

      <section className="panel">
        <PanelHeader icon={MessageSquareText} title="导师反馈" desc="只展示已提交的带教建议，不展示 HR / 招聘内部决策" />
        <div className="artifact-list">
          {mentorReviews.length === 0 && <p className="empty-note">暂无导师阶段评价，提交交付物和周报后导师会补充。</p>}
          {mentorReviews.slice(0, 3).map((review) => (
            <article className="artifact-card" key={review.id}>
              <span>{review.reviewCycle} · 总评 {review.overallScore}/5</span>
              <b>{review.recommendationLevel}</b>
              <p>{review.comment || review.nextAction}</p>
            </article>
          ))}
        </div>
      </section>
    </div>
  );
}

function getPositionFocus(position) {
  return {
    研发: '代码评审表达、服务边界理解和异常场景自测。',
    产品: '指标拆解、需求边界和用户证据表达。',
    销售: '客户分层、跟进节奏和异议处理话术。',
  }[position];
}
