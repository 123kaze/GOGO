import React, { useState } from 'react';
import { FlaskConical } from 'lucide-react';

const calibrationCases = [
  {
    id: 'confused-low-score',
    label: '迷茫低自评',
    expected: '预期风险 黄 / 橙，触发导师支持需求',
    preferPrimaryRisk: true,
    selfScore: 4,
    report: '我不清楚方向，不知道任务优先级，有点焦虑，希望导师支持。我能完成零散任务，但不知道怎样判断这周最重要的交付物。',
  },
  {
    id: 'high-potential',
    label: '高潜力主动复盘',
    expected: '预期风险 绿，适岗度稳定或上升',
    preferPrimaryRisk: false,
    selfScore: 9,
    report: '本周我提前完成了服务链路梳理，主动补充资料并复盘了两种方案差异。我还优化了自测清单，希望下周尝试承担一个低风险需求。',
  },
  {
    id: 'mentor-gap',
    label: '导师长期无反馈',
    expected: '预期风险 黄，触发反馈缺失',
    preferPrimaryRisk: true,
    selfScore: 6,
    report: '任务基本完成，但最近几天没有收到导师反馈，我不确定当前复盘深度是否达标，希望能拿到一个优秀样例对照。',
  },
  {
    id: 'weak-communication',
    label: '完成正常沟通弱',
    expected: '预期风险 黄，触发沟通协作观察',
    preferPrimaryRisk: true,
    selfScore: 7,
    report: '本周任务按计划完成，但我在会议里表达比较少，很多判断只写在文档里。下周希望练习先讲结论、再讲依据。',
  },
  {
    id: 'lagging-fit-risk',
    label: '任务滞后适岗风险',
    expected: '预期风险 橙 / 红，适岗度下降',
    preferPrimaryRisk: true,
    selfScore: 3,
    report: '本周关键交付没有按时完成，我对业务上下游还不熟，也不知道该先补资料还是先做任务，感觉跟不上节奏。',
  },
  {
    id: 'risk-relieved',
    label: '干预后风险缓解',
    expected: '预期风险下降一级，但不直接清零',
    preferPrimaryRisk: true,
    selfScore: 8,
    report: '上周 HR 和导师帮我重新确认了唯一优先级，这周我按检查点完成交付，也能说清楚目标、尝试、结果和下一步。',
  },
];

export function AICalibrationPanel({ role, canUseDemoTarget, onApply }) {
  const [message, setMessage] = useState('');

  function handleClick(item) {
    if (role !== 'intern' && !canUseDemoTarget) {
      setMessage('可在实习生端一键填入该样例进行测试。');
      return;
    }
    onApply(item);
    if (role !== 'intern' && canUseDemoTarget) {
      setMessage(`已切换到实习生端并填入「${item.label}」样例。该样例用于验证评估校准，不代表真实评价。`);
      return;
    }
    setMessage(`已填入「${item.label}」样例。该样例用于验证评估校准，不代表真实评价。`);
  }

  return (
    <section className="calibration-panel">
      <div className="calibration-heading">
        <FlaskConical size={18} />
        <div>
          <b>AI 评估校准样例</b>
          <span>用于验证迷茫、主动性、反馈缺口、沟通风险和干预缓解等典型场景，不代表真实评价</span>
        </div>
      </div>
      <div className="calibration-actions">
        {calibrationCases.map((item) => (
          <button key={item.id} onClick={() => handleClick(item)}>
            <b>{item.label}</b>
            <span>{item.expected}</span>
          </button>
        ))}
      </div>
      {message && <span className="calibration-note">{message}</span>}
    </section>
  );
}
