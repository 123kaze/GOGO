import React from 'react';
import { BarChart3, CheckCircle2, ShieldCheck } from 'lucide-react';

export function ScorecardPanel({ scorecard, mode = 'full' }) {
  if (!scorecard) return null;
  const showRisk = mode === 'full' || mode === 'risk';
  const showFit = mode === 'full' || mode === 'fit';

  return (
    <div className="scorecard-panel">
      <div className="section-title">
        <BarChart3 size={17} />
        <strong>Scorecard v4</strong>
      </div>
      <div className="scorecard-summary">
        <ScoreTile label="风险分" value={scorecard.riskScore} sub={scorecard.riskLevel} />
        <ScoreTile label="适岗分" value={scorecard.fitScore} sub={scorecard.fitLevel} />
        <ScoreTile label="置信度" value={scorecard.confidenceScore} sub={scorecard.confidenceLevel} />
        <ScoreTile label="风险惩罚" value={`-${scorecard.riskPenalty || 0}`} sub="fit penalty" />
      </div>

      {scorecard.guardrails?.length > 0 && (
        <div className="scorecard-guardrails">
          <b><ShieldCheck size={15} /> 保护线</b>
          {scorecard.guardrails.map((item) => <span key={item}>{item}</span>)}
        </div>
      )}

      {showRisk && <CheckGroup title="风险 Rubric Checks" checks={scorecard.riskChecks} />}
      {showFit && <CheckGroup title="适岗 Rubric Checks" checks={scorecard.fitChecks} />}
      <CheckGroup title="Confidence 覆盖度" checks={scorecard.confidenceChecks} compact />

      <div className="scorecard-note">
        <CheckCircle2 size={15} />
        <span>LLM 只抽取信号和生成解释，最终评分由规则引擎按 Rubric 计算，并由 HR / 导师 / 招聘人工确认。</span>
      </div>
    </div>
  );
}

function ScoreTile({ label, value, sub }) {
  return (
    <div className="score-tile">
      <span>{label}</span>
      <b>{value}</b>
      <small>{sub}</small>
    </div>
  );
}

function CheckGroup({ title, checks = [], compact = false }) {
  if (!checks.length) return null;
  return (
    <details className="scorecard-check-group" open={!compact}>
      <summary>{title}</summary>
      <div className="scorecard-checks">
        {checks.map((check) => (
          <article className={`scorecard-check ${check.level}`} key={check.key}>
            <div className="check-head">
              <b>{check.name}</b>
              <span>{check.rawScore}/10 · 权重 {check.weight}%</span>
            </div>
            <div className="bar"><i style={{ width: `${check.normalizedScore}%` }} /></div>
            <p>{(check.evidence || []).slice(0, 2).join('；')}</p>
            <small>来源：{(check.dataSources || []).join(' / ')} · 置信度 {check.confidence}%</small>
          </article>
        ))}
      </div>
    </details>
  );
}
