import React, { useMemo, useState } from 'react';
import { Card, CardContent, Chip } from '@heroui/react';
import { ClipboardPlus, Send } from 'lucide-react';
import { HeroButton, PanelHeader } from './common';

const rolePresets = {
  intern: [
    { actionType: 'request_mentor_support', title: '请求导师支持', content: '我希望导师帮我确认当前任务优先级和判断标准。', nextStep: '约 30 分钟 1v1，拆解一个具体卡点。' },
    { actionType: 'submit_learning_goal', title: '记录学习目标', content: '本周目标是把交付物和业务指标关联起来。', nextStep: '下次周报补充目标、尝试、结果和复盘。', polarity: 'positive' },
    { actionType: 'request_artifact_review', title: '申请交付物复评', content: '我已经补充了交付物说明，希望导师重新评价。', nextStep: '导师在本周内完成复评。', polarity: 'positive' },
  ],
  mentor: [
    { actionType: 'schedule_1on1', title: '安排 1v1', content: '围绕当前风险证据和下周交付动作进行一次结构化 1v1。', nextStep: '会后记录一个可验证行动。', polarity: 'positive' },
    { actionType: 'request_revision', title: '要求交付物返工', content: '当前交付物缺少目标、过程和结果说明，需要补齐证据。', nextStep: '下周三前提交返工版本。' },
    { actionType: 'request_hr_support', title: '请求 HR 协同', content: '该实习生需要 HR 参与成长沟通，避免导师单点判断。', nextStep: 'HR 安排融入访谈。' },
  ],
  hr: [
    { actionType: 'request_mentor_review', title: '要求导师补评', content: '该实习生缺少最近导师阶段评价，需要补齐过程证据。', nextStep: '导师在 48 小时内提交阶段评分。' },
    { actionType: 'schedule_hr_interview', title: '安排融入访谈', content: 'HR 将补充组织融入和稳定性观察。', nextStep: '访谈后更新 HRReview。', polarity: 'positive' },
    { actionType: 'open_calibration_todo', title: '标记校准待办', content: '当前评分和过程证据存在不一致，需要发起多人校准。', nextStep: 'HR 发起校准会并邀请导师、招聘参与。' },
  ],
  recruiter: [
    { actionType: 'schedule_interview', title: '安排招聘面谈', content: '围绕岗位理解、反馈吸收和风险标签安排一次面谈。', nextStep: '面谈后更新人才池决策。', polarity: 'positive' },
    { actionType: 'request_business_recheck', title: '请求业务复评', content: '人才池状态需要业务侧复核交付物和岗位匹配。', nextStep: '导师补充业务复评意见。' },
    { actionType: 'set_recheck_reminder', title: '设置复评提醒', content: '候选人进入继续观察，需设置下次复评时间。', nextStep: '两周后复评 Performance / Potential。' },
  ],
  admin: [
    { actionType: 'demo_note', title: '记录演示备注', content: '管理员记录一次演示过程动作，用于验证证据链写入。', nextStep: '刷新综合评价查看证据变化。' },
  ],
};

export function RoleActionPanel({ role, selected, status, isSaving, onSubmit }) {
  const presets = useMemo(() => rolePresets[role] || rolePresets.admin, [role]);
  const [active, setActive] = useState(presets[0]);
  const [content, setContent] = useState(presets[0].content);
  const [nextStep, setNextStep] = useState(presets[0].nextStep);

  function choosePreset(preset) {
    setActive(preset);
    setContent(preset.content);
    setNextStep(preset.nextStep);
  }

  function submit() {
    onSubmit?.({
      ...active,
      content,
      nextStep,
      polarity: active.polarity || 'neutral',
    });
  }

  return (
    <Card className="role-action-panel heroui-surface">
      <CardContent>
        <PanelHeader icon={ClipboardPlus} title="角色动作中心" desc={`${selected.name} · 记录真实协同动作并写入过程证据`} />
        <div className="role-action-presets">
          {presets.map((preset) => (
            <HeroButton
              key={preset.actionType}
              className={active.actionType === preset.actionType ? 'active' : ''}
              variant={active.actionType === preset.actionType ? 'solid' : 'flat'}
              onClick={() => choosePreset(preset)}
            >
              {preset.title}
            </HeroButton>
          ))}
        </div>
        <div className="role-action-form">
          <label>
            动作说明
            <textarea value={content} onChange={(event) => setContent(event.target.value)} />
          </label>
          <label>
            下一步
            <textarea value={nextStep} onChange={(event) => setNextStep(event.target.value)} />
          </label>
        </div>
        <div className="workflow-actions">
          <HeroButton className="primary-action" onClick={submit} disabled={isSaving}>
            <Send size={16} />
            {isSaving ? '记录中...' : '写入过程证据'}
          </HeroButton>
          <Chip size="sm" color="success">会刷新 EvaluationSummary</Chip>
          {status && <span className="action-note">{status}</span>}
        </div>
      </CardContent>
    </Card>
  );
}
