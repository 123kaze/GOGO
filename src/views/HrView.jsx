import React, { useMemo } from 'react';
import { AlertTriangle, Bot, BriefcaseBusiness, LineChart, MessageSquareText } from 'lucide-react';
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
import { AIBox, EvidenceList, ManualNotice, PanelHeader, RiskBadge, StatusBadge } from '../components/common';
import { makeInterventionInsight } from '../utils/aiCopy';
import { getPositionData, getPrimaryRiskIntern, getWatchList } from '../utils/metrics';

export function HrView({ internsData = interns, dashboard, selected, setSelectedId, setRole, onUpdateStatus, statusUpdatingId }) {
  const positionData = useMemo(() => dashboard?.positionData || getPositionData(internsData, positions), [dashboard, internsData]);
  const chartTrend = dashboard?.trend || trend;
  const watchList = useMemo(() => dashboard?.watchList || getWatchList(internsData), [dashboard, internsData]);
  const primaryRisk = useMemo(() => getPrimaryRiskIntern(internsData), [internsData]);
  const focus = selected.risk === '绿色' ? primaryRisk : selected;
  const intervention = makeInterventionInsight(focus);

  return (
    <div className="content-grid hr-layout">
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
