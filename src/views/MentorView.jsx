import React, { useMemo } from 'react';
import { ClipboardCheck, LineChart, MessageSquareText, ShieldCheck, Users } from 'lucide-react';
import { interns } from '../data/interns';
import { AIBox, EvidenceList, PanelHeader, RiskBadge, Status, StatusBadge } from '../components/common';
import { makeMentorFeedback, makeThreePartFeedback } from '../utils/aiCopy';

export function MentorView({
  internsData = interns,
  selected,
  setSelectedId,
  note,
  setNote,
  draft,
  onGenerateDraft,
  isDrafting,
  mentorStatus,
  confirmed,
  onConfirm,
}) {
  const threePartFeedback = draft?.threePartFeedback || makeThreePartFeedback(selected, note);
  const aiDraftText = draft?.aiDraft || makeMentorFeedback(selected, note);
  const mentees = useMemo(() => {
    const riskRank = { 红色: 4, 橙色: 3, 黄色: 2, 绿色: 1 };

    return internsData
      .filter((item) => item.mentor === selected.mentor || item.risk !== '绿色' || item.id === selected.id)
      .sort((a, b) => riskRank[b.risk] - riskRank[a.risk] || a.feedbackDays - b.feedbackDays)
      .slice(0, 9);
  }, [internsData, selected.id, selected.mentor]);

  return (
    <div className="content-grid mentor-layout">
      <section className="panel list-panel">
        <PanelHeader icon={Users} title="我的带教对象" desc="按风险与反馈缺口排序" />
        <div className="intern-list">
          {mentees.map((item) => (
            <button key={item.id} className={selected.id === item.id ? 'selected' : ''} onClick={() => setSelectedId(item.id)}>
              <span>{item.name}<small>{item.position} · {item.stage} · 反馈间隔 {item.feedbackDays} 天</small></span>
              <RiskBadge risk={item.risk} />
            </button>
          ))}
        </div>
      </section>

      <section className="panel wide">
        <PanelHeader icon={ClipboardCheck} title={`${selected.name} 带教反馈助手`} desc="输入观察记录，生成可落地反馈" />
        <textarea value={note} onChange={(event) => setNote(event.target.value)} />
        <div className="workflow-actions">
          <button className="secondary-action" onClick={onGenerateDraft} disabled={isDrafting}>
            {isDrafting ? '生成中...' : '请求后端生成草稿'}
          </button>
          {mentorStatus && <span className="action-note">{mentorStatus}</span>}
        </div>
        <AIBox title="AI 结构化反馈草稿" text={aiDraftText} />

        <div className="feedback-template">
          <div className="section-title">
            <MessageSquareText size={17} />
            <strong>三段式反馈模板</strong>
          </div>
          {threePartFeedback.map((item) => (
            <article key={item.title}>
              <span>{item.title}</span>
              <p>{item.text}</p>
            </article>
          ))}
        </div>

        <div className="confirm-row">
          <button className="primary-action" onClick={onConfirm}>
            <ShieldCheck size={17} />
            确认反馈
          </button>
          {confirmed && <StatusBadge value="已同步至 HR 看板 / 已记录为过程证据" />}
        </div>
      </section>

      <section className="panel">
        <PanelHeader icon={LineChart} title="本周节奏" desc="任务、反馈、风险同步看" />
        <div className="status-stack">
          <Status label="任务完成率" value={selected.progress} />
          <Status label="适岗度" value={selected.fit} />
          <Status label="AI 协作" value={selected.aiUsage} />
        </div>
      </section>

      <section className="panel">
        <PanelHeader icon={ShieldCheck} title="风险证据链" desc="解释系统为什么提醒导师关注" />
        <EvidenceList items={selected.riskEvidence} />
        <div className="intervention-card">
          <span>建议干预</span>
          <p>{selected.interventionPlan}</p>
        </div>
      </section>
    </div>
  );
}
