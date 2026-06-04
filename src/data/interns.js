export const names = [
  '陈知予',
  '林鹿鸣',
  '周启航',
  '沈若安',
  '梁嘉禾',
  '顾明澈',
  '许云舟',
  '叶星澜',
  '赵亦辰',
  '何清越',
  '唐一诺',
  '苏景行',
  '孟语桐',
  '陆庭深',
  '韩思远',
  '秦沐阳',
  '宋晚晴',
  '姜砚舟',
  '程予夏',
  '白栩然',
];

export const positions = ['研发', '产品', '销售'];

const mentors = ['王导师', '李导师', '张导师', '赵导师', '刘导师'];
const riskTypes = ['正常成长', '进度滞后', '角色迷茫', '反馈缺失', '融入风险', '高潜力'];
const progressScores = [92, 68, 81, 74, 56, 88, 63, 95, 71, 84, 49, 77, 90, 66, 58, 86, 73, 61, 97, 79];
const fitScores = [91, 72, 83, 78, 59, 88, 66, 94, 74, 86, 54, 80, 92, 68, 62, 87, 75, 64, 96, 82];
const aiUsageScores = [82, 64, 91, 73, 58, 86, 62, 95, 69, 80, 51, 76, 93, 61, 55, 84, 71, 60, 97, 79];
const feedbackGaps = [1, 3, 5, 8, 11];

const weeklyLogs = {
  low: '本周能完成基础学习，但对业务上下游和任务优先级仍不够清楚，希望导师能给更明确的样例。',
  high: '本周在完成既定任务外主动补充了竞品和技术方案，对下周实践任务有明确计划。',
  normal: '本周按节奏完成主要任务，遇到问题能主动记录，但在表达结论和复盘方法上还需要训练。',
};

export const roleTemplates = {
  研发: ['完成服务链路梳理', '提交一次代码评审', '修复一个 P1 缺陷', '沉淀接口文档'],
  产品: ['完成竞品拆解', '输出需求分析文档', '参与一次用户访谈', '绘制核心流程图'],
  销售: ['完成客户画像分析', '复盘一次跟进记录', '模拟产品讲解', '整理高频异议话术'],
};

const phasePlanTemplates = {
  研发: [
    {
      phase: '30 天',
      stageGoal: '读懂部门业务链路、研发规范和服务边界。',
      weeklyTasks: ['完成服务链路梳理', '提交一次代码评审记录'],
      deliverable: '服务链路图 + 一份代码评审记录',
      evaluationStandard: '能说明上游输入、核心接口、异常边界，并通过导师复核。',
    },
    {
      phase: '60 天',
      stageGoal: '独立承担一个低风险需求或缺陷修复。',
      weeklyTasks: ['修复一个 P1/P2 缺陷', '补齐接口文档与自测用例'],
      deliverable: '合并请求 + 自测清单 + 复盘记录',
      evaluationStandard: '代码评审一次通过率提升，能清楚解释方案取舍。',
    },
    {
      phase: '90 天',
      stageGoal: '能对一个模块提出优化建议并形成可复用沉淀。',
      weeklyTasks: ['提出一个性能或稳定性优化点', '沉淀新人可复用文档'],
      deliverable: '模块优化方案 + 新人上手文档',
      evaluationStandard: '方案被导师采纳，文档可被下一位新人直接使用。',
    },
  ],
  产品: [
    {
      phase: '30 天',
      stageGoal: '理解业务指标、用户画像和产品协作流程。',
      weeklyTasks: ['完成竞品拆解', '绘制核心流程图'],
      deliverable: '竞品拆解页 + 当前流程图',
      evaluationStandard: '能讲清目标用户、关键指标和当前流程痛点。',
    },
    {
      phase: '60 天',
      stageGoal: '参与一个真实需求，从问题到方案完成闭环。',
      weeklyTasks: ['输出需求分析文档', '参与一次用户访谈或评审'],
      deliverable: 'PRD 初稿 + 访谈纪要 + 指标假设',
      evaluationStandard: '需求边界清晰，能用数据或用户证据支持判断。',
    },
    {
      phase: '90 天',
      stageGoal: '独立推动一个小需求上线并复盘效果。',
      weeklyTasks: ['跟进需求排期', '整理上线后数据和复盘'],
      deliverable: '上线复盘 + 迭代建议清单',
      evaluationStandard: '能解释上线结果，对下一轮迭代给出可执行建议。',
    },
  ],
  销售: [
    {
      phase: '30 天',
      stageGoal: '熟悉产品卖点、客户画像和标准跟进流程。',
      weeklyTasks: ['完成客户画像分析', '模拟产品讲解'],
      deliverable: '客户分层表 + 一段 5 分钟产品讲解',
      evaluationStandard: '能准确匹配客户痛点和产品价值，不遗漏关键卖点。',
    },
    {
      phase: '60 天',
      stageGoal: '在导师陪同下完成真实客户跟进和复盘。',
      weeklyTasks: ['复盘一次跟进记录', '整理高频异议话术'],
      deliverable: '客户跟进纪要 + 异议处理话术库',
      evaluationStandard: '能识别客户阶段，下一步动作明确且可追踪。',
    },
    {
      phase: '90 天',
      stageGoal: '能独立维护一组线索并形成销售节奏。',
      weeklyTasks: ['维护重点线索清单', '输出一份成交流程复盘'],
      deliverable: '线索推进看板 + 成交流程复盘',
      evaluationStandard: '客户推进节奏稳定，关键风险能提前暴露给导师。',
    },
  ],
};

export const trend = [
  { week: 'W1', 完成率: 58, 反馈率: 42, 风险数: 8 },
  { week: 'W2', 完成率: 66, 反馈率: 55, 风险数: 6 },
  { week: 'W3', 完成率: 72, 反馈率: 68, 风险数: 5 },
  { week: 'W4', 完成率: 79, 反馈率: 76, 风险数: 4 },
  { week: 'W5', 完成率: 84, 反馈率: 82, 风险数: 3 },
];

export const knowledgeDocs = [
  '岗位能力模型：研发/产品/销售分层标准',
  '30/60/90 天带教 SOP',
  '一对一反馈话术模板',
  '风险干预手册：迷茫、滞后、融入困难',
];

export const interns = names.map((name, index) => {
  const position = positions[index % positions.length];
  const progress = progressScores[index];
  const fit = fitScores[index];
  const aiUsage = aiUsageScores[index];
  const feedbackDays = feedbackGaps[index % feedbackGaps.length];
  const risk = progress < 60 ? '红色' : progress < 70 ? '橙色' : progress < 78 ? '黄色' : '绿色';
  const riskType = progress > 90 ? '高潜力' : riskTypes[(index + (progress < 70 ? 2 : 0)) % 5];
  const weeklyLog = progress < 65 ? weeklyLogs.low : progress > 90 ? weeklyLogs.high : weeklyLogs.normal;
  const skills = {
    '任务完成': progress,
    '学习敏捷': Math.min(99, progress + 7 - (index % 4) * 3),
    '沟通协作': Math.max(45, progress - 6 + (index % 5) * 2),
    '业务理解': Math.min(96, fit - 2 + (index % 3) * 4),
    'AI 协作': aiUsage,
    '成长潜力': fit,
  };
  const mentor = mentors[index % mentors.length];
  const riskEvidence = makeRiskEvidence({ progress, risk, weeklyLog, feedbackDays, aiUsage, position });
  const conversionAdvice = getConversionAdvice({ fit, progress, risk });

  return {
    id: index + 1,
    name,
    position,
    stage: `第 ${1 + (index % 6)} 周`,
    mentor,
    progress,
    fit,
    risk,
    riskType,
    selfScore: Math.round((progress + 8) / 10),
    feedbackDays,
    aiUsage,
    skills,
    weeklyLog,
    riskEvidence,
    interventionPlan: getInterventionPlan(risk, position),
    fitEvidence: makeFitEvidence(skills, progress, fit, aiUsage),
    conversionAdvice,
    followUpStatus: getFollowUpStatus(risk, index),
    phasePlan: phasePlanTemplates[position],
    owner: getOwner(risk, mentor),
    advantageTags: makeAdvantageTags(skills, conversionAdvice),
    riskTags: makeRiskTags(risk, riskEvidence),
    talentPoolTag: getTalentPoolTag(conversionAdvice),
    interviewQuestions: makeInterviewQuestions(position, risk),
  };
});

function makeRiskEvidence({ progress, risk, weeklyLog, feedbackDays, aiUsage, position }) {
  const evidence = [];

  if (progress < 60) {
    evidence.push(`任务完成率 ${progress}%，低于小组均值，关键交付存在滞后。`);
  } else if (progress < 70) {
    evidence.push(`任务完成率 ${progress}%，处于红橙观察线附近，需要重新校准优先级。`);
  } else if (progress < 78) {
    evidence.push(`完成率 ${progress}%，交付稳定性尚未完全达标，需关注复盘质量。`);
  }

  if (/不清楚|希望|迷茫|不熟/.test(weeklyLog)) {
    evidence.push('周报出现“不清楚 / 希望导师给样例”等求助表达。');
  }

  if (feedbackDays >= 8) {
    evidence.push(`导师反馈间隔 ${feedbackDays} 天，超过建议的 7 天节奏。`);
  }

  if (aiUsage < 65) {
    evidence.push(`AI 协作使用率 ${aiUsage}%，${position}岗资料检索和复盘效率偏低。`);
  }

  if (risk === '绿色') {
    evidence.push('暂无红橙触发信号，建议保持每周一次结构化反馈。');
  }

  return evidence.slice(0, 4);
}

function getInterventionPlan(risk, position) {
  const positionFocus = {
    研发: '用一个真实模块重排任务边界，提供代码评审样例。',
    产品: '用一个真实需求拆解目标用户、指标和交付标准。',
    销售: '用一个真实客户案例演练客户分层和下一步跟进。',
  }[position];

  if (risk === '红色') {
    return `HR 24 小时内约 30 分钟澄清会，导师同步降低任务粒度；${positionFocus}`;
  }

  if (risk === '橙色') {
    return `导师本周安排一对一，确认任务优先级和交付样例；${positionFocus}`;
  }

  if (risk === '黄色') {
    return `保持周反馈节奏，要求实习生提交一次结构化复盘；${positionFocus}`;
  }

  return '保持常规带教节奏，增加可独立承担的小任务，沉淀为过程证据。';
}

function makeFitEvidence(skills, progress, fit, aiUsage) {
  return [
    `完成率 ${progress}%：反映当前交付稳定性。`,
    `学习敏捷 ${skills['学习敏捷']}%：观察吸收反馈后的迭代速度。`,
    `AI 协作 ${aiUsage}%：衡量资料检索、复盘和方案生成能力。`,
    `业务理解 ${skills['业务理解']}%：用于判断是否能把任务连接到业务目标。`,
    `综合适岗度 ${fit}%：只作为过程数据辅助，不代表最终录用结论。`,
  ];
}

function getConversionAdvice({ fit, progress, risk }) {
  if (fit >= 88 && progress >= 86 && !['红色', '橙色'].includes(risk)) return '强推荐';
  if (risk === '红色' || fit < 66 || progress < 62) return '需重点干预';
  return '继续观察';
}

function getFollowUpStatus(risk, index) {
  if (risk === '红色') return index % 2 === 0 ? '待跟进' : '已沟通';
  if (risk === '橙色') return index % 3 === 0 ? '待跟进' : '已沟通';
  if (risk === '黄色') return '已沟通';
  return '已缓解';
}

function getOwner(risk, mentor) {
  if (risk === '红色') return `HRBP + ${mentor}`;
  if (risk === '橙色') return `${mentor}主责 / HR复核`;
  return mentor;
}

function makeAdvantageTags(skills, conversionAdvice) {
  const topSkills = Object.entries(skills)
    .sort(([, a], [, b]) => b - a)
    .slice(0, 2)
    .map(([label]) => label);

  return conversionAdvice === '强推荐'
    ? [...topSkills, '主动复盘', '可进入人才池']
    : [...topSkills, '有成长信号'];
}

function makeRiskTags(risk, riskEvidence) {
  if (risk === '绿色') return ['低风险', '节奏稳定'];
  return riskEvidence.map((item) => {
    if (item.includes('完成率')) return '交付节奏';
    if (item.includes('周报')) return '目标迷茫';
    if (item.includes('反馈间隔')) return '反馈缺口';
    if (item.includes('AI 协作')) return '工具使用';
    return '需观察';
  });
}

function getTalentPoolTag(conversionAdvice) {
  if (conversionAdvice === '强推荐') return '进入人才池';
  if (conversionAdvice === '需重点干预') return '暂不推荐';
  return '继续观察';
}

function makeInterviewQuestions(position, risk) {
  const base = {
    研发: ['请讲一个你最近处理的服务边界问题。', '如果代码评审意见互相冲突，你会如何推进？'],
    产品: ['请讲一个你把用户问题转成产品需求的例子。', '如果业务方只给结论不给数据，你会如何追问？'],
    销售: ['请讲一个你判断客户阶段的例子。', '如果客户反复提出价格异议，你会如何处理？'],
  }[position];

  const riskQuestion = risk === '绿色'
    ? '你希望 90 天后独立承担哪类任务？'
    : '你最近最卡的一件事是什么，已经尝试过哪些解决方式？';

  return [...base, riskQuestion];
}
