import React from 'react';
import { AlertTriangle, CheckCircle2, FileSearch, Gauge, ShieldCheck } from 'lucide-react';
import { EvidenceList, PanelHeader, TagList } from './common';

const suggestionLabels = {
  strong_recommend: '强推荐进入人才池',
  recommend: '进入人才池',
  observe: '继续观察',
  not_recommend: '暂不推荐',
  insufficient_evidence: '待补充评价',
};

export function EvaluationSummaryPanel({ summary, compact = false }) {
  if (!summary) return null;
  const suggestion = suggestionLabels[summary.talentPoolSuggestion] || summary.talentPoolSuggestion || '继续观察';
  const warningItems = summary.conflictWarnings || [];
  const missingItems = summary.missingEvidence || [];

  return (
    <div className={`evaluation-panel ${compact ? 'compact' : ''}`}>
      <PanelHeader
        icon={Gauge}
        title="综合过程评价"
        desc="导师评价、交付物、HR 观察与 AI 过程信号共同形成建议"
      />
      <div className="evaluation-score-grid">
        <ScoreBlock label="Performance" value={summary.performanceScore} sub="导师 40% / 交付物 25% / HR 20% / AI 15%" />
        <ScoreBlock label="Potential" value={summary.potentialScore} sub="学习敏捷、主动性、反馈吸收、成长趋势" />
        <ScoreBlock label="Fit" value={summary.fitScore} sub="岗位匹配、交付稳定、沟通协作、风险扣分" />
        <ScoreBlock label="Confidence" value={summary.confidenceScore} sub="证据覆盖度" />
      </div>

      <div className="evaluation-decision">
        <span><ShieldCheck size={16} /> 人才池建议</span>
        <b>{suggestion}</b>
        <p>AI 只汇总证据和提示矛盾，最终状态由导师 / HR / 招聘确认并留痕。</p>
      </div>

      {!compact && summary.scoreBreakdown && (
        <div className="breakdown-grid">
          {Object.entries(summary.scoreBreakdown).map(([name, value]) => (
            <div className="dimension-row" key={name}>
              <span>{name}</span>
              <div className="bar"><i style={{ width: `${value}%` }} /></div>
              <b>{value}</b>
            </div>
          ))}
        </div>
      )}

      {warningItems.length > 0 && (
        <div className="evaluation-warning">
          <b><AlertTriangle size={16} /> 评分矛盾提醒</b>
          <EvidenceList items={warningItems} />
        </div>
      )}

      {missingItems.length > 0 && (
        <div className="evaluation-missing">
          <b><FileSearch size={16} /> 待补充证据</b>
          <TagList items={missingItems} tone="warning" />
        </div>
      )}

      {!compact && summary.evidenceSummary?.length > 0 && (
        <div className="evaluation-evidence">
          <b><CheckCircle2 size={16} /> 过程证据摘要</b>
          <EvidenceList items={summary.evidenceSummary} />
        </div>
      )}
    </div>
  );
}

function ScoreBlock({ label, value, sub }) {
  return (
    <article className="evaluation-score">
      <span>{label}</span>
      <strong>{value ?? '-'}</strong>
      <small>{sub}</small>
    </article>
  );
}
