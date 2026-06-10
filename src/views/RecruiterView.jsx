import React, { useMemo, useState } from 'react';
import { BriefcaseBusiness, CalendarClock, Radar, Sparkles, Target } from 'lucide-react';
import {
  Bar,
  BarChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { interns } from '../data/interns';
import { AIBox, EvidenceList, ManualNotice, PanelHeader, RiskBadge, TagList } from '../components/common';
import { AIReasoningPanel } from '../components/AIReasoningPanel';
import { EvaluationSummaryPanel } from '../components/EvaluationSummaryPanel';
import { ScorecardPanel } from '../components/ScorecardPanel';
import { makeRecruiterConclusion } from '../utils/aiCopy';

const talentPoolTags = ['进入人才池', '继续观察', '暂不推荐'];
const poolStatusLabels = {
  not_in_pool: '未入池',
  nominated: '已提名',
  in_pool: '已进入人才池',
  key_cultivation: '重点培养',
  conversion_candidate: '转正候选',
  observe: '继续观察',
  rejected: '暂不推荐',
  removed: '已移出',
};

export function RecruiterView({
  internsData = interns,
  selected,
  setSelectedId,
  fitAnalysis,
  talentPoolDetail,
  talentPoolItems = [],
  evaluationSummary,
  enterpriseStatus,
  isEnterpriseSaving,
  onTalentPoolDecision,
}) {
  const [statusFilter, setStatusFilter] = useState('all');
  const [decisionForm, setDecisionForm] = useState({
    action: 'observe',
    toStatus: 'observe',
    reason: '结合导师评价、HR 观察、交付物和 AI Scorecard，建议继续观察一轮。',
    evidence: '过程证据来自周报、导师反馈、HR 观察和综合评价。',
    nextReviewAt: '',
  });
  const sortedInterns = useMemo(() => [...internsData].sort((a, b) => b.fit - a.fit), [internsData]);
  const visibleInterns = useMemo(() => {
    if (statusFilter === 'all') return sortedInterns;
    const ids = new Set(talentPoolItems.filter((item) => item.record?.status === statusFilter).map((item) => item.record?.internId));
    return sortedInterns.filter((item) => ids.has(item.id));
  }, [sortedInterns, statusFilter, talentPoolItems]);
  const analysis = fitAnalysis?.internId === selected.id ? fitAnalysis : null;
  const poolRecord = talentPoolDetail?.record;
  const decisions = talentPoolDetail?.decisions || [];
  const score = analysis?.fit ?? selected.fit;
  const dimensions = analysis?.dimensions || selected.skills || {};
  const dimensionRows = Object.entries(dimensions).map(([name, value]) => ({ name, value }));
  const processEvidence = analysis?.processEvidence || selected.fitEvidence;
  const fitEvidence = analysis?.fitEvidence || selected.fitEvidence;
  const advantageTags = analysis?.advantageTags || selected.advantageTags;
  const riskTags = analysis?.riskTags || selected.riskTags;
  const conversionAdvice = analysis?.conversionAdvice || selected.conversionAdvice;
  const talentPoolTag = analysis?.talentPoolTag || selected.talentPoolTag;
  const interviewQuestions = analysis?.interviewQuestions || selected.interviewQuestions;
  const conclusionText = analysis?.llmConclusion || (analysis ? makeDynamicRecruiterConclusion(analysis) : makeRecruiterConclusion(selected));

  function submitDecision(toStatus, action = '') {
    const actionMap = {
      nominated: 'nominate',
      in_pool: 'approve',
      key_cultivation: 'key_cultivation',
      conversion_candidate: 'set_conversion_candidate',
      observe: 'observe',
      rejected: 'reject',
      removed: 'remove',
    };
    onTalentPoolDecision?.({
      ...decisionForm,
      action: action || actionMap[toStatus] || 'observe',
      toStatus,
    });
    setDecisionForm((current) => ({ ...current, toStatus }));
  }

  return (
    <div className="content-grid recruiter-layout">
      <section className="panel wide">
        <PanelHeader icon={BriefcaseBusiness} title="人才池工作台" desc="基于导师评分、HR 观察、交付物和 AI Scorecard 做转化决策" />
        <div className="pool-filter">
          {['all', 'nominated', 'in_pool', 'key_cultivation', 'conversion_candidate', 'observe', 'rejected'].map((status) => (
            <button key={status} className={statusFilter === status ? 'active' : ''} onClick={() => setStatusFilter(status)}>
              {status === 'all' ? '全部' : poolStatusLabels[status]}
            </button>
          ))}
        </div>
        <div className="talent-grid">
          {visibleInterns.slice(0, 12).map((item) => (
            <button
              className={`talent-card ${selected.id === item.id ? 'selected' : ''}`}
              key={item.id}
              onClick={() => setSelectedId(item.id)}
            >
              <span className="fit">{item.fit}</span>
              <strong>{item.name}</strong>
              <small>{item.position} · {item.conversionAdvice}</small>
              <div className="bar"><i style={{ width: `${item.fit}%` }} /></div>
            </button>
          ))}
        </div>
      </section>

      <section className="panel wide">
        <EvaluationSummaryPanel summary={talentPoolDetail?.evaluation || evaluationSummary} />
        {enterpriseStatus && <p className="action-note standalone">{enterpriseStatus}</p>}
      </section>

      <section className="panel candidate-detail">
        <PanelHeader icon={Target} title="候选人详情卡" desc={`${selected.name} · ${selected.position} · ${selected.stage}`} />
        <div className="fit-score">
          <span>{score}</span>
          <div>
            <strong>适岗度评分</strong>
            <p>过程数据辅助，不是最终录用结论。</p>
          </div>
        </div>
        <div className="tag-selector">
          {talentPoolTags.map((tag) => (
            <span className={talentPoolTag === tag ? 'active' : ''} key={tag}>{tag}</span>
          ))}
        </div>
        <div className="detail-block">
          <b>优势标签</b>
          <TagList items={advantageTags} tone="success" />
        </div>
        <div className="detail-block">
          <b>风险标签</b>
          <TagList items={riskTags} tone="warning" />
        </div>
        <div className="detail-block">
          <b>评分拆解</b>
          <div className="dimension-list">
            {dimensionRows.map((item) => (
              <div className="dimension-row" key={item.name}>
                <span>{item.name}</span>
                <div className="bar"><i style={{ width: `${item.value}%` }} /></div>
                <b>{item.value}</b>
              </div>
            ))}
          </div>
          {analysis?.riskPenalty > 0 && <small className="risk-penalty">风险惩罚 -{analysis.riskPenalty}，由当前风险等级触发。</small>}
        </div>
        <div className="detail-block">
          <b>过程证据</b>
          <EvidenceList items={processEvidence} />
        </div>
        <div className="detail-block">
          <b>适岗证据链</b>
          <EvidenceList items={fitEvidence} />
        </div>
        <div className="detail-block">
          <b>转正观察建议</b>
          <p>{conversionAdvice}</p>
        </div>
        <div className="detail-block">
          <b>推荐面谈问题</b>
          <EvidenceList items={interviewQuestions} />
        </div>
        <div className="detail-block">
          <b>人才池状态</b>
          <div className="pool-record-card">
            <span>{poolStatusLabels[poolRecord?.status] || poolRecord?.status || '未入池'}</span>
            <p>{poolRecord?.reason || '尚未形成正式人才池决策。'}</p>
            {poolRecord?.nextReviewAt && <small><CalendarClock size={14} /> 下次复评：{String(poolRecord.nextReviewAt).slice(0, 10)}</small>}
          </div>
        </div>
        {analysis?.developmentSuggestions?.length > 0 && (
          <div className="detail-block">
            <b>培养建议</b>
            <EvidenceList items={analysis.developmentSuggestions} />
          </div>
        )}
        <ScorecardPanel scorecard={analysis?.scorecard} mode="fit" />
      </section>

      <section className="panel wide">
        <PanelHeader icon={Radar} title="样本能力对比" desc="评分不是结论，需结合过程证据人工确认" />
        <ResponsiveContainer width="100%" height={300}>
          <BarChart data={internsData.slice(0, 10)}>
            <CartesianGrid strokeDasharray="3 3" vertical={false} />
            <XAxis dataKey="name" />
            <YAxis />
            <Tooltip />
            <Bar dataKey="fit" fill="#4b6bfb" radius={[6, 6, 0, 0]} name="适岗度" isAnimationActive={false} />
            <Bar dataKey="progress" fill="#1f9d8a" radius={[6, 6, 0, 0]} name="完成率" isAnimationActive={false} />
          </BarChart>
        </ResponsiveContainer>
      </section>

      <section className="panel">
        <PanelHeader icon={BriefcaseBusiness} title="人才池操作" desc="每次操作都会写入决策记录，便于复盘" />
        <div className="form-grid compact-form">
          <label className="wide-field">
            决策原因
            <textarea value={decisionForm.reason} onChange={(event) => setDecisionForm({ ...decisionForm, reason: event.target.value })} />
          </label>
          <label className="wide-field">
            依据
            <textarea value={decisionForm.evidence} onChange={(event) => setDecisionForm({ ...decisionForm, evidence: event.target.value })} />
          </label>
          <label>
            复评时间
            <input type="date" value={decisionForm.nextReviewAt} onChange={(event) => setDecisionForm({ ...decisionForm, nextReviewAt: event.target.value })} />
          </label>
        </div>
        <div className="decision-actions">
          <button disabled={isEnterpriseSaving} onClick={() => submitDecision('in_pool')}>加入人才池</button>
          <button disabled={isEnterpriseSaving} onClick={() => submitDecision('key_cultivation')}>重点培养</button>
          <button disabled={isEnterpriseSaving} onClick={() => submitDecision('conversion_candidate')}>转正候选</button>
          <button disabled={isEnterpriseSaving} onClick={() => submitDecision('observe')}>继续观察</button>
          <button disabled={isEnterpriseSaving} onClick={() => submitDecision('rejected')}>暂不推荐</button>
          <button disabled={isEnterpriseSaving} onClick={() => submitDecision('removed')}>移出人才池</button>
        </div>
        <div className="decision-log">
          <b>决策记录</b>
          {decisions.length === 0 && <p className="empty-note">暂无人才池操作记录。</p>}
          {decisions.slice(0, 5).map((decision) => (
            <article key={decision.id}>
              <span>{decision.action} · {decision.fromStatus} → {decision.toStatus}</span>
              <p>{decision.reason || decision.evidence}</p>
            </article>
          ))}
        </div>
      </section>

      <section className="panel">
        <PanelHeader icon={Sparkles} title="AI 转正观察摘要" desc="为招聘复盘提供证据链" />
        <AIBox title="转正建议" text={conclusionText} />
        {analysis && (
          <AIReasoningPanel
            inputTypes={['任务完成率', '周报信号', '导师反馈', 'HR 跟进状态', '过程证据']}
            signals={{
              优势标签: advantageTags,
              风险标签: riskTags,
              风险解释: analysis.riskExplanation,
            }}
            ruleResults={{
              适岗度: `${score} 分`,
              风险惩罚: `-${analysis.riskPenalty || 0}`,
              人才池标签: talentPoolTag,
            }}
            evidence={processEvidence}
            trace={analysis.aiTrace}
          />
        )}
        <ScorecardPanel scorecard={analysis?.scorecard} mode="risk" />
        <div className="selected-risk">
          <span>当前风险</span>
          <RiskBadge risk={selected.risk} />
        </div>
        <ManualNotice text="招聘面谈和录用结论必须结合业务面试、导师评价和 HR 复核，适岗度只提供过程线索。" />
      </section>
    </div>
  );
}

function makeDynamicRecruiterConclusion(analysis) {
  const advantages = analysis.advantageTags?.length ? analysis.advantageTags.join('、') : '暂无突出优势标签';
  const risks = analysis.riskTags?.length ? analysis.riskTags.join('、') : '暂无明显风险标签';
  const questions = analysis.interviewQuestions?.length ? analysis.interviewQuestions.join('；') : '围绕最近交付、反馈吸收和岗位理解继续追问。';
  const penalty = analysis.riskPenalty > 0 ? `当前触发风险惩罚 -${analysis.riskPenalty} 分。` : '当前未触发风险惩罚。';

  return `${analysis.name} 当前适岗度 ${analysis.fit} 分，人才池标签为「${analysis.talentPoolTag}」。主要优势：${advantages}。主要风险：${risks}。${penalty}建议面谈重点关注：${questions}。适岗度只作过程数据辅助，不代表最终录用结论。`;
}
