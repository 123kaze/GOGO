import React from 'react';
import { CheckCircle2, FileText, MessageSquareText, Radar, Target } from 'lucide-react';
import { AIBox, ManualNotice, PanelHeader } from '../components/common';
import { SkillRadar } from '../components/SkillRadar';
import { makeWeeklySummary } from '../utils/aiCopy';

export function InternView({ selected, report, setReport, summaryOverride, onSubmitReport, isSubmitting, reportStatus }) {
  const summary = summaryOverride || makeWeeklySummary(selected, report);
  const currentWeek = Number(selected.stage.match(/\d+/)?.[0] || 1);
  const activePhaseIndex = Math.min(2, Math.floor((currentWeek - 1) / 4));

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
        <PanelHeader icon={FileText} title="提交周报" desc="AI 会提取成长信号和求助点" />
        <textarea value={report} onChange={(event) => setReport(event.target.value)} />
        <div className="workflow-actions">
          <button className="primary-action" onClick={onSubmitReport} disabled={isSubmitting}>
            {isSubmitting ? '生成中...' : '提交周报并生成 AI 总结'}
          </button>
          {reportStatus && <span className="action-note">{reportStatus}</span>}
        </div>
        <AIBox title="AI 周报总结">
          <div className="insight-list">
            <p><b>本周亮点：</b>{summary.brightSpot}</p>
            <p><b>当前卡点：</b>{summary.blocker}</p>
            <p><b>下周建议：</b>{summary.nextStep}</p>
            <p><b>导师支持：</b>{summary.needMentorSupport}</p>
          </div>
        </AIBox>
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
