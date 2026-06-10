import React, { useEffect, useMemo, useState } from 'react';
import { ClipboardCheck, FileCheck2, LineChart, MessageSquareText, ShieldCheck, Star, Users } from 'lucide-react';
import { interns } from '../data/interns';
import { AIBox, EvidenceList, PanelHeader, RiskBadge, Status, StatusBadge } from '../components/common';
import { AIReasoningPanel } from '../components/AIReasoningPanel';
import { ArtifactDocumentModal } from '../components/ArtifactDocumentModal';
import { EvaluationSummaryPanel } from '../components/EvaluationSummaryPanel';
import { makeMentorFeedback, makeThreePartFeedback } from '../utils/aiCopy';

const mentorDimensions = ['任务完成质量', '学习吸收能力', '主动性', '沟通协作', '岗位基础能力', 'AI 协作能力', '可靠性'];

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
  artifacts = [],
  mentorReviews = [],
  evaluationSummary,
  enterpriseStatus,
  isEnterpriseSaving,
  mentorReviewDraft,
  onReviewArtifact,
  onDraftMentorReview,
  onCreateMentorReview,
}) {
  const [reviewForm, setReviewForm] = useState(makeDefaultReviewForm(selected));
  const [openArtifact, setOpenArtifact] = useState(null);
  const threePartFeedback = draft?.threePartFeedback || makeThreePartFeedback(selected, note);
  const aiDraftText = draft?.aiDraft || makeMentorFeedback(selected, note);
  const aiDraftParagraphs = splitDraftParagraphs(aiDraftText);
  const aiSourceText = getAISourceText(draft?.aiTrace);
  const mentees = useMemo(() => {
    const riskRank = { 红色: 4, 橙色: 3, 黄色: 2, 绿色: 1 };

    return internsData
      .filter((item) => item.mentor === selected.mentor || item.risk !== '绿色' || item.id === selected.id)
      .sort((a, b) => riskRank[b.risk] - riskRank[a.risk] || a.feedbackDays - b.feedbackDays)
      .slice(0, 9);
  }, [internsData, selected.id, selected.mentor]);

  useEffect(() => {
    setReviewForm(makeDefaultReviewForm(selected));
  }, [selected.id]);

  useEffect(() => {
    if (!mentorReviewDraft) return;
    setReviewForm((current) => ({
      ...current,
      overallScore: mentorReviewDraft.overallScore || current.overallScore,
      recommendationLevel: mentorReviewDraft.recommendationLevel || current.recommendationLevel,
      recommendTalentPool: ['strong_recommend', 'recommend'].includes(mentorReviewDraft.recommendationLevel),
      comment: mentorReviewDraft.comment || current.comment,
      evidence: mentorReviewDraft.evidence || current.evidence,
      nextAction: mentorReviewDraft.nextAction || current.nextAction,
      dimensions: mentorReviewDraft.suggestedDimensions || current.dimensions,
    }));
  }, [mentorReviewDraft]);

  function updateDimension(dimension, patch) {
    setReviewForm((current) => ({
      ...current,
      dimensions: current.dimensions.map((item) => (
        item.dimension === dimension ? { ...item, ...patch } : item
      )),
    }));
  }

  function submitReview() {
    onCreateMentorReview?.({
      ...reviewForm,
      status: 'submitted',
    });
  }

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
        <AIBox title="AI 结构化反馈草稿">
          {draft?.aiTrace && (
            <b className={`ai-source-pill ${draft.aiTrace.usedFallback ? 'fallback' : 'live'}`}>
              {aiSourceText}
            </b>
          )}
          <div className="draft-paragraphs">
            {aiDraftParagraphs.map((paragraph, index) => <p key={`${paragraph}-${index}`}>{paragraph}</p>)}
          </div>
        </AIBox>
        {draft?.mentorTalkScript && (
          <div className="talk-card">
            <span><MessageSquareText size={16} /> 一对一沟通话术</span>
            <p>{draft.mentorTalkScript}</p>
          </div>
        )}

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
        {draft && (
          <AIReasoningPanel
            inputTypes={['导师观察记录', '风险证据链', '最近周报', '岗位能力模型']}
            signals={{
              风险提醒: draft.riskReminder,
              使用证据: draft.evidenceUsed,
            }}
            ruleResults={{
              当前风险: selected.risk,
              反馈间隔: `${selected.feedbackDays} 天`,
            }}
            evidence={draft.evidenceUsed || selected.riskEvidence}
            trace={draft.aiTrace}
          />
        )}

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

      <section className="panel wide">
        <PanelHeader icon={Star} title="阶段评价中心" desc="导师评分是综合评价的核心输入，AI 只生成草稿和证据建议" />
        <div className="mentor-review-layout">
          <div className="review-form">
            <div className="workflow-actions">
              <button className="secondary-action" onClick={onDraftMentorReview} disabled={isEnterpriseSaving}>
                {isEnterpriseSaving ? '生成中...' : 'AI 生成导师评分草稿'}
              </button>
              {enterpriseStatus && <span className="action-note">{enterpriseStatus}</span>}
            </div>
            <div className="form-grid">
              <label>
                总评 1-5
                <input
                  type="number"
                  min="1"
                  max="5"
                  value={reviewForm.overallScore}
                  onChange={(event) => setReviewForm({ ...reviewForm, overallScore: Number(event.target.value) })}
                />
              </label>
              <label>
                推荐等级
                <select
                  value={reviewForm.recommendationLevel}
                  onChange={(event) => setReviewForm({ ...reviewForm, recommendationLevel: event.target.value, recommendTalentPool: ['strong_recommend', 'recommend'].includes(event.target.value) })}
                >
                  <option value="strong_recommend">强推荐</option>
                  <option value="recommend">推荐</option>
                  <option value="observe">继续观察</option>
                  <option value="not_recommend">不推荐</option>
                </select>
              </label>
              <label className="checkbox-field">
                <input
                  type="checkbox"
                  checked={reviewForm.recommendTalentPool}
                  onChange={(event) => setReviewForm({ ...reviewForm, recommendTalentPool: event.target.checked })}
                />
                推荐进入人才池
              </label>
              <label className="wide-field">
                评价意见
                <textarea value={reviewForm.comment} onChange={(event) => setReviewForm({ ...reviewForm, comment: event.target.value })} />
              </label>
              <label className="wide-field">
                评分证据
                <textarea value={reviewForm.evidence} onChange={(event) => setReviewForm({ ...reviewForm, evidence: event.target.value })} />
              </label>
              <label className="wide-field">
                下周行动
                <textarea value={reviewForm.nextAction} onChange={(event) => setReviewForm({ ...reviewForm, nextAction: event.target.value })} />
              </label>
            </div>
            <div className="dimension-score-grid">
              {reviewForm.dimensions.map((item) => (
                <label key={item.dimension}>
                  <span>{item.dimension}<b>{item.score}/5</b></span>
                  <input
                    type="range"
                    min="1"
                    max="5"
                    value={item.score}
                    onChange={(event) => updateDimension(item.dimension, { score: Number(event.target.value) })}
                  />
                  <input
                    value={item.evidence}
                    onChange={(event) => updateDimension(item.dimension, { evidence: event.target.value })}
                    placeholder="证据"
                  />
                </label>
              ))}
            </div>
            <button className="primary-action" onClick={submitReview} disabled={isEnterpriseSaving}>
              <ShieldCheck size={17} />
              提交导师阶段评价
            </button>
          </div>
          <EvaluationSummaryPanel summary={evaluationSummary} compact />
        </div>
      </section>

      <section className="panel">
        <PanelHeader icon={FileCheck2} title="交付物评价" desc="评价真实工作证据，而不是只看周报文本" />
        <div className="artifact-list">
          {artifacts.length === 0 && <p className="empty-note">暂无交付物，提醒实习生提交需求文档、PR、客户纪要或复盘。</p>}
          {artifacts.slice(0, 4).map((artifact) => (
            <article className="artifact-card" key={artifact.id}>
              <span>{artifact.type} · {artifact.status}</span>
              <b>{artifact.title}</b>
              <p>{artifact.description}</p>
              <div className="workflow-actions compact-actions">
                <button
                  className="secondary-action"
                  onClick={() => setOpenArtifact(artifact)}
                >
                  查看文档
                </button>
                <button
                  className="secondary-action"
                  disabled={isEnterpriseSaving}
                  onClick={() => onReviewArtifact?.(artifact.id, {
                    status: 'reviewed',
                    comment: '导师已确认交付物质量，可作为阶段评价证据。',
                    dimensions: [
                      { dimension: '交付质量', score: 4, evidence: artifact.title },
                      { dimension: '完整性', score: 4, evidence: artifact.description },
                      { dimension: '业务理解', score: 3, evidence: '需结合业务指标继续深化。' },
                      { dimension: '可复用价值', score: 3, evidence: '可沉淀为团队参考样例。' },
                    ],
                  })}
                >
                  标记已评价
                </button>
                <button
                  className="secondary-action"
                  disabled={isEnterpriseSaving}
                  onClick={() => onReviewArtifact?.(artifact.id, {
                    status: 'needs_revision',
                    comment: '需要补充目标、过程、结果和复盘证据后再评价。',
                    dimensions: [
                      { dimension: '交付质量', score: 2, evidence: artifact.title },
                      { dimension: '完整性', score: 2, evidence: '过程证据不足。' },
                    ],
                  })}
                >
                  需返工
                </button>
              </div>
            </article>
          ))}
        </div>
        <ArtifactDocumentModal artifact={openArtifact} intern={selected} onClose={() => setOpenArtifact(null)} />
      </section>

      <section className="panel">
        <PanelHeader icon={ShieldCheck} title="风险证据链" desc="解释系统为什么提醒导师关注" />
        <EvidenceList items={selected.riskEvidence} />
        <div className="intervention-card">
          <span>建议干预</span>
          <p>{selected.interventionPlan}</p>
        </div>
      </section>

      <section className="panel">
        <PanelHeader icon={ClipboardCheck} title="最近阶段评价" desc="提交后会同步进入 HR / 招聘过程证据" />
        <div className="artifact-list">
          {mentorReviews.length === 0 && <p className="empty-note">暂无导师阶段评价。</p>}
          {mentorReviews.slice(0, 3).map((review) => (
            <article className="artifact-card" key={review.id}>
              <span>{review.reviewCycle} · {review.status}</span>
              <b>总评 {review.overallScore}/5 · {review.recommendationLevel}</b>
              <p>{review.evidence || review.comment}</p>
            </article>
          ))}
        </div>
      </section>
    </div>
  );
}

function makeDefaultReviewForm(selected) {
  const baseScore = selected.progress >= 85 ? 4 : selected.progress >= 65 ? 3 : 2;
  return {
    reviewCycle: selected.stage?.replace(/\s+/g, '_') || 'week_current',
    overallScore: baseScore,
    recommendTalentPool: selected.fit >= 78 && selected.risk !== '红色',
    recommendationLevel: selected.fit >= 85 ? 'strong_recommend' : selected.fit >= 75 ? 'recommend' : selected.risk === '红色' ? 'not_recommend' : 'observe',
    comment: `${selected.name}当前完成率 ${selected.progress}%，建议结合交付物质量和反馈吸收情况确认阶段表现。`,
    evidence: `任务完成率 ${selected.progress}%；当前风险 ${selected.risk}；AI 协作 ${selected.aiUsage}%。`,
    nextAction: '下周提交一份围绕目标、过程、结果、下一步的结构化复盘。',
    dimensions: mentorDimensions.map((dimension) => ({
      dimension,
      score: baseScore,
      evidence: `基于${selected.stage}交付、周报和 1v1 观察。`,
    })),
  };
}

function getAISourceText(trace) {
  if (!trace) return '';
  if (trace.usedFallback) {
    return `本地规则 fallback · ${trace.promptVersion || 'ai-hr-v2'} · ${trace.latencyMs ?? 0}ms`;
  }
  return `${trace.provider || 'AI'} / ${trace.model || 'model'} · 真实 AI 已启用 · ${trace.latencyMs ?? 0}ms`;
}

function splitDraftParagraphs(text) {
  return String(text || '')
    .split(/\n+/)
    .map((item) => item.trim())
    .filter(Boolean);
}
