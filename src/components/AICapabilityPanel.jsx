import React from 'react';
import { Bot, CheckCircle2, FileSearch, ShieldCheck } from 'lucide-react';
import { EvidenceList, PanelHeader } from './common';

export function AICapabilityPanel({ status, trace, signals, evidence = [] }) {
  const isRealAI = trace && !trace.usedFallback;
  const currentStatus = isRealAI ? '真实 AI 已启用' : status?.includes('真实 AI') ? '真实 AI 已启用' : '本地规则 fallback';
  const evidenceItems = signals?.evidenceQuotes?.length ? signals.evidenceQuotes : evidence.slice(0, 3);
  const followUps = signals?.followUpQuestions || [];

  return (
    <div className="ai-capability-panel">
      <PanelHeader icon={Bot} title="AI 能力证明" desc="把模型能力约束在可解释、可追溯、可人工确认的判断链路里" />
      <div className="ai-capability-grid">
        <div className="mechanism-list">
          {[
            'LLM 理解周报 / 导师反馈中的非结构化文本',
            '抽取迷茫、情绪、主动性、沟通风险等结构化信号',
            '规则引擎根据证据计算风险和适岗分',
            '证据链、AITrace 和人工确认降低黑箱风险',
          ].map((item) => (
            <span key={item}><CheckCircle2 size={16} /> {item}</span>
          ))}
        </div>
        <div className="ai-trace-card">
          <b><FileSearch size={16} /> 当前 AI 状态</b>
          <dl>
            <dt>状态</dt>
            <dd>{currentStatus}</dd>
            <dt>Prompt</dt>
            <dd>{trace?.promptVersion || 'ai-hr-v2'}</dd>
            <dt>Provider</dt>
            <dd>{trace?.provider || 'local'}</dd>
            <dt>Model</dt>
            <dd>{trace?.model || 'local-rule-engine'}</dd>
            <dt>Latency</dt>
            <dd>{trace?.latencyMs ?? 0} ms</dd>
          </dl>
        </div>
      </div>
      <div className="ai-output-grid">
        <div>
          <b>最近一次抽取信号</b>
          <div className="signal-pills">
            {(signals?.confusionSignals || []).map((item) => <span key={`c-${item}`}>迷茫：{item}</span>)}
            {(signals?.emotionSignals || []).map((item) => <span key={`e-${item}`}>情绪：{item}</span>)}
            {(signals?.initiativeSignals || []).map((item) => <span key={`i-${item}`}>主动：{item}</span>)}
            {signals?.needsMentorSupport && <span>需要导师支持</span>}
            {!signals && <span>等待周报 / 反馈触发下一次 AITrace</span>}
          </div>
        </div>
        <div>
          <b>最近一次证据引用</b>
          <EvidenceList items={evidenceItems.length ? evidenceItems : ['暂无新证据，系统将展示当前风险证据链。']} />
        </div>
        <div>
          <b>追问问题</b>
          <EvidenceList items={followUps.length ? followUps : ['当周报信息不足时，Prompt v2 会要求模型生成 2-3 个追问。']} />
        </div>
      </div>
      <div className="calibration-rules">
        <b>Scorecard v4 机制</b>
        {[
          '多检查项 Rubric：风险、适岗、置信度分别评分。',
          '每个 check 独立展示权重、分数、证据和数据来源。',
          'Confidence 控制信息不足时的推荐强度。',
          'LLM 只抽取信号，不直接决定风险等级。',
          '规则引擎负责最终评分、风险新鲜度惩罚和保护线。',
          '新风险晚于已缓解记录时，系统重新打开观察。',
          '人工确认兜底，最终判断需 HR / 导师 / 招聘确认。',
        ].map((item) => (
          <span key={item}><CheckCircle2 size={15} /> {item}</span>
        ))}
      </div>
      <div className="ai-boundary-note">
        <ShieldCheck size={16} />
        <span>AI 不直接决定录用，不直接决定最终风险处理；HR / 导师 / 招聘保留最终确认权。</span>
      </div>
    </div>
  );
}
