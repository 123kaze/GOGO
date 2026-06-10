import React from 'react';
import { Bot, CheckCircle2, ShieldCheck } from 'lucide-react';
import { manualConfirmText } from '../utils/aiCopy';

export function AIReasoningPanel({
  title = 'AI 推理过程',
  inputTypes = [],
  signals,
  ruleResults,
  evidence = [],
  confidence,
  uncertainty,
  followUpQuestions = [],
  trace,
}) {
  const signalRows = toRows(signals);
  const ruleRows = toRows(ruleResults);
  const confidenceText = confidence === undefined || confidence === null || confidence === ''
    ? '暂无置信度'
    : `${Math.round(Number(confidence) * 100)}%`;
  const traceText = trace
    ? `${trace.provider || 'local'} / ${trace.model || 'fallback'} · ${trace.usedFallback ? '本地规则 fallback' : '真实 AI 已启用'} · ${trace.latencyMs ?? 0}ms`
    : '本地规则 fallback · 0ms';

  return (
    <div className="ai-reasoning-panel">
      <div className="section-title">
        <Bot size={17} />
        <strong>{title}</strong>
      </div>
      <div className="reasoning-grid">
        <ReasoningBlock label="输入数据" items={inputTypes} />
        <ReasoningBlock label="AI 抽取信号" items={signalRows} />
        <ReasoningBlock label="规则引擎结果" items={ruleRows} />
        <ReasoningBlock label="证据引用" items={evidence} />
      </div>
      <div className="reasoning-extra-grid">
        <div className="reasoning-block">
          <b>置信度与不确定性</b>
          <span>置信度：{confidenceText}</span>
          <span>{uncertainty || '当前证据较充分，暂无额外不确定性说明。'}</span>
        </div>
        <ReasoningBlock label="AI 追问问题" items={followUpQuestions} limit={3} />
      </div>
      <div className="reasoning-footer">
        <span><CheckCircle2 size={14} /> {traceText}</span>
        <span><ShieldCheck size={14} /> {manualConfirmText}</span>
      </div>
    </div>
  );
}

function ReasoningBlock({ label, items = [], limit = 4 }) {
  const visibleItems = items.filter((item) => {
    if (Array.isArray(item)) return item.length > 0;
    return item !== undefined && item !== null && String(item).trim() !== '';
  }).slice(0, limit);

  return (
    <div className="reasoning-block">
      <b>{label}</b>
      {visibleItems.length > 0 ? (
        visibleItems.map((item) => <span key={item}>{item}</span>)
      ) : (
        <span>暂无新增信号</span>
      )}
    </div>
  );
}

function toRows(value) {
  if (!value) return [];
  if (Array.isArray(value)) return value;
  return Object.entries(value)
    .filter(([, item]) => {
      if (Array.isArray(item)) return item.length > 0;
      return item !== undefined && item !== null && String(item).trim() !== '';
    })
    .map(([key, item]) => `${key}：${Array.isArray(item) ? item.join(' / ') : item}`);
}
