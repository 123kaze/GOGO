import React, { useEffect, useMemo, useState } from 'react';
import { AlertTriangle, Bot, BriefcaseBusiness, ClipboardList, LineChart, MessageSquareText, UsersRound } from 'lucide-react';
import {
  Area,
  AreaChart,
  Bar,
  BarChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { interns, positions, trend } from '../data/interns';
import { AIBox, EvidenceList, ManualNotice, PanelHeader, RiskBadge, StatusBadge, TagList } from '../components/common';
import { AIReasoningPanel } from '../components/AIReasoningPanel';
import { AICapabilityPanel } from '../components/AICapabilityPanel';
import { EvaluationSummaryPanel } from '../components/EvaluationSummaryPanel';
import { ScorecardPanel } from '../components/ScorecardPanel';
import { makeInterventionInsight } from '../utils/aiCopy';
import { getPositionData, getPrimaryRiskIntern, getWatchList } from '../utils/metrics';

export function HrView({
  internsData = interns,
  dashboard,
  selected,
  setSelectedId,
  setRole,
  onUpdateStatus,
  statusUpdatingId,
  hrAdvice,
  aiCapability,
  evaluationSummary,
  hrReviews = [],
  calibrations = [],
  enterpriseStatus,
  isEnterpriseSaving,
  onCreateHRReview,
  onCreateCalibration,
  onAddCalibrationComment,
  onCompleteCalibration,
}) {
  const [hrForm, setHrForm] = useState({
    reviewCycle: selected.stage?.replace(/\s+/g, '_') || 'week_current',
    integrationScore: 3,
    stabilityScore: 3,
    growthTrendScore: 3,
    riskManageabilityScore: selected.risk === '红色' ? 2 : 3,
    conversionValueScore: selected.fit >= 80 ? 4 : 3,
    comment: 'HR 观察团队融入、沟通成熟度和成长趋势。',
    riskNote: selected.riskEvidence?.[0] || '需结合导师评价和交付物复核。',
    status: 'submitted',
  });
  const [calibrationComment, setCalibrationComment] = useState('');
  const positionData = useMemo(() => dashboard?.positionData || getPositionData(internsData, positions), [dashboard, internsData]);
  const chartTrend = dashboard?.trend || trend;
  const watchList = useMemo(() => dashboard?.watchList || getWatchList(internsData), [dashboard, internsData]);
  const primaryRisk = useMemo(() => getPrimaryRiskIntern(internsData), [internsData]);
  const focus = selected || primaryRisk;
  const hrConfirmQueue = useMemo(() => makeHRConfirmQueue(internsData, watchList, primaryRisk), [internsData, watchList, primaryRisk]);
  const backendIntervention = dashboard?.focus?.id === focus.id ? dashboard.intervention : null;
  const adviceIntervention = hrAdvice?.internId === focus.id ? {
    summary: hrAdvice.riskSummary,
    talkScript: hrAdvice.talkScript,
    checkpoints: hrAdvice.nextWeekCheckpoints,
    aiTrace: hrAdvice.aiTrace,
    ownerSuggestion: hrAdvice.ownerSuggestion,
    urgencyReason: hrAdvice.urgencyReason,
    scorecard: hrAdvice.scorecard,
  } : null;
  const intervention = adviceIntervention || backendIntervention || makeInterventionInsight(focus);
  const openCalibration = calibrations.find((item) => item.status === 'open') || calibrations[0];
  const missingEvidence = evaluationSummary?.missingEvidence || [];
  const conflictWarnings = evaluationSummary?.conflictWarnings || [];

  useEffect(() => {
    setHrForm({
      reviewCycle: focus.stage?.replace(/\s+/g, '_') || 'week_current',
      integrationScore: 3,
      stabilityScore: 3,
      growthTrendScore: 3,
      riskManageabilityScore: focus.risk === '红色' ? 2 : 3,
      conversionValueScore: focus.fit >= 80 ? 4 : 3,
      comment: 'HR 观察团队融入、沟通成熟度和成长趋势。',
      riskNote: focus.riskEvidence?.[0] || '需结合导师评价和交付物复核。',
      status: 'submitted',
    });
  }, [focus.id]);

  function updateHRScore(key, value) {
    setHrForm((current) => ({ ...current, [key]: Number(value) }));
  }

  return (
    <div className="content-grid hr-layout">
      <section className="panel wide">
        <AICapabilityPanel
          status={aiCapability?.status}
          trace={aiCapability?.trace || intervention.aiTrace}
          signals={aiCapability?.signals}
          evidence={aiCapability?.evidence || focus.riskEvidence}
        />
      </section>

      <section className="panel wide">
        <PanelHeader
          icon={ClipboardList}
          title="HR 观察评价与校准"
          desc={`当前选中：${focus.name} · HR 可从待确认队列逐个切换，不是只有一个人需要确认`}
        />
        <div className="hr-confirm-queue">
          <div className="section-title"><UsersRound size={17} /><strong>待 HR 确认队列</strong><span>按风险、跟进状态和反馈缺口排序</span></div>
          <div className="hr-confirm-list">
            {hrConfirmQueue.slice(0, 10).map((item) => (
              <button
                key={item.id}
                className={focus.id === item.id ? 'selected' : ''}
                onClick={() => setSelectedId(item.id)}
              >
                <b>{item.name}</b>
                <small>{item.position} · 反馈 {item.feedbackDays} 天 · {item.followUpStatus}</small>
                <RiskBadge risk={item.risk} />
              </button>
            ))}
          </div>
        </div>
        <div className="hr-evaluation-layout">
          <div>
            <EvaluationSummaryPanel summary={evaluationSummary} />
            {enterpriseStatus && <p className="action-note standalone">{enterpriseStatus}</p>}
          </div>
          <div className="review-form">
            <div className="section-title"><UsersRound size={17} /><strong>HR 观察评分</strong></div>
            <div className="form-grid compact-form">
              {[
                ['integrationScore', '融入状态'],
                ['stabilityScore', '职业稳定性'],
                ['growthTrendScore', '成长趋势'],
                ['riskManageabilityScore', '风险可干预性'],
                ['conversionValueScore', '转化价值'],
              ].map(([key, label]) => (
                <label key={key}>
                  {label}
                  <input type="number" min="1" max="5" value={hrForm[key]} onChange={(event) => updateHRScore(key, event.target.value)} />
                </label>
              ))}
              <label className="wide-field">
                观察记录
                <textarea value={hrForm.comment} onChange={(event) => setHrForm({ ...hrForm, comment: event.target.value })} />
              </label>
              <label className="wide-field">
                风险备注
                <textarea value={hrForm.riskNote} onChange={(event) => setHrForm({ ...hrForm, riskNote: event.target.value })} />
              </label>
            </div>
            <button className="primary-action" disabled={isEnterpriseSaving} onClick={() => onCreateHRReview?.(hrForm)}>
              提交 HR 观察评价
            </button>

            <div className="detail-block">
              <b>评价完成率线索</b>
              <TagList items={[
                `HR 评价 ${hrReviews.length} 条`,
                `证据置信度 ${evaluationSummary?.confidenceScore ?? '-'}%`,
                `待补证 ${missingEvidence.length} 项`,
                `矛盾提醒 ${conflictWarnings.length} 条`,
              ]} />
            </div>

            <div className="detail-block">
              <b>校准会</b>
              <div className="workflow-actions compact-actions">
                <button
                  className="secondary-action"
                  disabled={isEnterpriseSaving}
                  onClick={() => onCreateCalibration?.({
                    topic: `${focus.name} 阶段评价校准`,
                    summary: '校准导师评价、HR 观察、AI Scorecard 与人才池建议是否一致。',
                    status: 'open',
                  })}
                >
                  发起校准
                </button>
                {openCalibration && (
                  <button
                    className="secondary-action"
                    disabled={isEnterpriseSaving}
                    onClick={() => onCompleteCalibration?.(openCalibration.id, {
                      finalTalentPoolStatus: evaluationSummary?.talentPoolSuggestion || 'observe',
                      summary: '已结合导师评价、HR 观察和过程证据完成阶段校准。',
                    })}
                  >
                    完成校准
                  </button>
                )}
              </div>
              {openCalibration && (
                <div className="calibration-comment-box">
                  <span>{openCalibration.topic} · {openCalibration.status}</span>
                  <textarea
                    value={calibrationComment}
                    onChange={(event) => setCalibrationComment(event.target.value)}
                    placeholder="补充 HR 校准意见"
                  />
                  <button
                    className="secondary-action"
                    disabled={isEnterpriseSaving}
                    onClick={() => {
                      onAddCalibrationComment?.(openCalibration.id, calibrationComment);
                      setCalibrationComment('');
                    }}
                  >
                    记录校准意见
                  </button>
                </div>
              )}
            </div>
          </div>
        </div>
      </section>

      <section className="panel wide">
        <PanelHeader icon={LineChart} title="群体成长趋势" desc="把零散私聊变成统一过程数据" />
        <ResponsiveContainer width="100%" height={260}>
          <AreaChart data={chartTrend}>
            <defs>
              <linearGradient id="rate" x1="0" y1="0" x2="0" y2="1">
                <stop offset="5%" stopColor="#1f9d8a" stopOpacity={0.35} />
                <stop offset="95%" stopColor="#1f9d8a" stopOpacity={0} />
              </linearGradient>
            </defs>
            <CartesianGrid strokeDasharray="3 3" vertical={false} />
            <XAxis dataKey="week" />
            <YAxis />
            <Tooltip />
            <Area type="monotone" dataKey="完成率" stroke="#1f9d8a" fill="url(#rate)" strokeWidth={3} isAnimationActive={false} />
            <Area type="monotone" dataKey="反馈率" stroke="#4b6bfb" fill="transparent" strokeWidth={3} isAnimationActive={false} />
          </AreaChart>
        </ResponsiveContainer>
      </section>

      <section className="panel">
        <PanelHeader icon={BriefcaseBusiness} title="岗位分布与完成率" desc="识别岗位培养差异" />
        <ResponsiveContainer width="100%" height={260}>
          <BarChart data={positionData}>
            <CartesianGrid strokeDasharray="3 3" vertical={false} />
            <XAxis dataKey="position" />
            <YAxis />
            <Tooltip />
            <Bar dataKey="平均完成率" fill="#e0a82e" radius={[6, 6, 0, 0]} isAnimationActive={false} />
          </BarChart>
        </ResponsiveContainer>
      </section>

      <section className="panel wide">
        <PanelHeader icon={AlertTriangle} title="风险预警队列" desc="红/橙优先，点击人员进入导师工作台" />
        <div className="table-scroll">
          <table>
            <thead>
              <tr>
                <th>姓名</th>
                <th>岗位</th>
                <th>风险</th>
                <th>判断依据</th>
                <th>干预建议</th>
                <th>跟进状态</th>
                <th>负责人</th>
              </tr>
            </thead>
            <tbody>
              {watchList.slice(0, 8).map((item) => (
                <tr
                  key={item.id}
                  className={focus.id === item.id ? 'selected-row' : ''}
                  onClick={() => {
                    setSelectedId(item.id);
                    setRole('mentor');
                  }}
                >
                  <td>{item.name}</td>
                  <td>{item.position}</td>
                  <td><RiskBadge risk={item.risk} /></td>
                  <td>{item.riskEvidence.slice(0, 2).join('；')}</td>
                  <td>{item.interventionPlan}</td>
                  <td><StatusBadge value={item.followUpStatus} /></td>
                  <td>{item.owner}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <section className="panel">
        <PanelHeader icon={Bot} title="AI 干预建议" desc={`${focus.name} · ${focus.position} · ${focus.mentor}`} />
        <AIBox title="风险摘要" text={intervention.summary} />
        <div className="talk-card">
          <span><MessageSquareText size={16} /> 建议沟通话术</span>
          <p>{intervention.talkScript}</p>
        </div>
        <div className="checkpoints">
          <span>下周检查点</span>
          <EvidenceList items={intervention.checkpoints} />
        </div>
        {intervention.ownerSuggestion && (
          <div className="talk-card">
            <span>负责人和紧急性</span>
            <p>{intervention.ownerSuggestion}。{intervention.urgencyReason}</p>
          </div>
        )}
        <AIReasoningPanel
          inputTypes={['风险证据链', '任务完成率', '导师反馈间隔', 'HR 跟进状态']}
          signals={{
            风险类型: focus.riskType,
            跟进状态: focus.followUpStatus,
          }}
          ruleResults={{
            当前风险: focus.risk,
            完成率: `${focus.progress}%`,
            适岗度: `${focus.fit}%`,
          }}
          evidence={focus.riskEvidence}
          trace={intervention.aiTrace}
        />
        <ScorecardPanel scorecard={intervention.scorecard} mode="risk" />
        <ManualNotice />
        <div className="workflow-actions">
          <button className="secondary-action" onClick={() => onUpdateStatus(focus.id, '已沟通')} disabled={statusUpdatingId === focus.id}>
            {statusUpdatingId === focus.id ? '更新中...' : '标记已沟通'}
          </button>
          <button className="secondary-action" onClick={() => onUpdateStatus(focus.id, '已缓解')} disabled={statusUpdatingId === focus.id}>
            标记已缓解
          </button>
        </div>
      </section>
    </div>
  );
}

function makeHRConfirmQueue(internsData, watchList, primaryRisk) {
  const riskRank = { 红色: 5, 橙色: 4, 黄色: 3, 绿色: 1 };
  const candidates = new Map();
  [primaryRisk, ...watchList, ...internsData].forEach((item) => {
    if (!item?.id) return;
    const needsHR = item.risk !== '绿色' || item.followUpStatus === '待跟进' || item.feedbackDays >= 7;
    if (needsHR || candidates.size < 10) {
      candidates.set(item.id, item);
    }
  });
  return Array.from(candidates.values()).sort((a, b) => (
    (riskRank[b.risk] || 0) - (riskRank[a.risk] || 0)
    || (b.feedbackDays || 0) - (a.feedbackDays || 0)
    || (a.id || 0) - (b.id || 0)
  ));
}
