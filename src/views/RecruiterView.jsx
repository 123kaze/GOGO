import React from 'react';
import { BriefcaseBusiness, Radar, Sparkles, Target } from 'lucide-react';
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
import { makeRecruiterConclusion } from '../utils/aiCopy';

const talentPoolTags = ['进入人才池', '继续观察', '暂不推荐'];

export function RecruiterView({ internsData = interns, selected, setSelectedId, fitAnalysis }) {
  const sortedInterns = [...internsData].sort((a, b) => b.fit - a.fit);
  const analysis = fitAnalysis?.internId === selected.id ? fitAnalysis : null;
  const fitEvidence = analysis?.processEvidence || analysis?.fitEvidence || selected.fitEvidence;
  const advantageTags = analysis?.advantageTags || selected.advantageTags;
  const riskTags = analysis?.riskTags || selected.riskTags;
  const conversionAdvice = analysis?.conversionAdvice || selected.conversionAdvice;
  const talentPoolTag = analysis?.talentPoolTag || selected.talentPoolTag;
  const interviewQuestions = analysis?.interviewQuestions || selected.interviewQuestions;

  return (
    <div className="content-grid recruiter-layout">
      <section className="panel wide">
        <PanelHeader icon={BriefcaseBusiness} title="适岗度人才池" desc="沉淀过程数据，辅助转正与复盘" />
        <div className="talent-grid">
          {sortedInterns.slice(0, 12).map((item) => (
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

      <section className="panel candidate-detail">
        <PanelHeader icon={Target} title="候选人详情卡" desc={`${selected.name} · ${selected.position} · ${selected.stage}`} />
        <div className="fit-score">
          <span>{selected.fit}</span>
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
          <b>证据链</b>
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
        <PanelHeader icon={Sparkles} title="AI 转正观察摘要" desc="为招聘复盘提供证据链" />
        <AIBox title="转正建议" text={makeRecruiterConclusion(selected)} />
        <div className="selected-risk">
          <span>当前风险</span>
          <RiskBadge risk={selected.risk} />
        </div>
        <ManualNotice text="招聘面谈和录用结论必须结合业务面试、导师评价和 HR 复核，适岗度只提供过程线索。" />
      </section>
    </div>
  );
}
