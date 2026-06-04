export const manualConfirmText = 'AI 输出仅作辅助参考，最终风险、反馈和转正判断需由 HR / 导师 / 招聘人工确认。';

export function makeWeeklySummary(intern, report) {
  const needHelp = /希望|不清楚|不熟|迷茫|支持|样例/.test(report);
  const brightSpot = intern.progress >= 86
    ? '能在既定任务外主动补充资料和复盘，成长主动性较强。'
    : '能按节奏记录任务过程，已经形成基础复盘习惯。';
  const blocker = needHelp
    ? '周报中出现求助信号，需要导师帮助澄清交付标准和业务优先级。'
    : intern.risk === '绿色'
      ? '当前主要卡点是提升复盘深度，而不是任务完成本身。'
      : '当前任务完成和业务理解仍有波动，需要把问题拆得更小。';

  return {
    brightSpot,
    blocker,
    nextStep: `下周建议围绕“问题、尝试、结果、下一步”提交一份 ${intern.position} 岗结构化复盘。`,
    needMentorSupport: needHelp || ['红色', '橙色'].includes(intern.risk)
      ? '需要导师支持：建议安排 30 分钟一对一，给出优秀样例并确认检查点。'
      : '暂不需要额外升级支持，保持每周一次导师反馈即可。',
  };
}

export function makeMentorFeedback(intern, note) {
  return `本周反馈：${intern.name}在${intern.position}岗当前完成率为 ${intern.progress}%，观察记录显示“${note}”。建议导师先肯定已完成交付，再明确一个可练习动作，并在下周用可验证交付物检查。风险等级：${intern.risk}，AI 判断依据来自任务进度、周报语义、反馈间隔和 AI 协作数据；${manualConfirmText}`;
}

export function makeThreePartFeedback(intern, note) {
  return [
    {
      title: '肯定已完成交付',
      text: `${intern.name}本周已经完成 ${intern.position} 岗核心学习任务的一部分，能把观察记录沉淀下来，这是后续迭代的基础。`,
    },
    {
      title: '指出一个具体可改进点',
      text: note.includes('表达') || intern.skills['沟通协作'] < 72
        ? '下次同步时先讲结论、再讲依据和风险，减少只描述过程的情况。'
        : '复盘里需要补充“为什么这样做”的判断依据，让任务结果能连接到业务指标。',
    },
    {
      title: '给出下周可验证动作',
      text: `下周提交一份 ${intern.phasePlan[0].deliverable} 的简版复盘，导师按完成标准确认是否达标。`,
    },
  ];
}

export function makeInterventionInsight(intern) {
  return {
    summary: `${intern.name}当前为${intern.risk}风险，主要触发信号是：${intern.riskEvidence.join('；')}`,
    talkScript: `建议 HR / 导师开场：“我们看到你在${intern.position}岗的任务节奏有一些信号，不是为了贴标签，而是想帮你把下周最关键的一件事拆清楚。你觉得目前最不确定的是目标、方法还是反馈？”`,
    checkpoints: [
      `确认 ${intern.position} 岗本周唯一优先交付物。`,
      '导师在 3 个工作日内给一次结构化反馈。',
      `下周复盘时检查：${intern.phasePlan[0].evaluationStandard}`,
    ],
  };
}

export function makeRecruiterConclusion(intern) {
  return `${intern.name}适岗度 ${intern.fit}%，当前转正观察建议为“${intern.conversionAdvice}”。证据包括 ${intern.fitEvidence.slice(0, 3).join('；')} 该评分不是录用结论，只是帮助招聘把实习过程数据带入面谈和复盘。`;
}
