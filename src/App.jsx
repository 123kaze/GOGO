import React, { useEffect, useMemo, useState } from 'react';
import {
  AlertTriangle,
  Bot,
  BriefcaseBusiness,
  CalendarCheck,
  ClipboardCheck,
  GraduationCap,
  ShieldCheck,
  Sparkles,
  TrendingUp,
  Users,
  WandSparkles,
} from 'lucide-react';
import { DemoRoutePanel } from './components/DemoRoutePanel';
import { Metric } from './components/common';
import {
  confirmMentorFeedback,
  createMentorFeedbackDraft,
  getFitAnalysis,
  getHrDashboard,
  getInterns,
  submitWeeklyReport,
  updateInterventionStatus,
} from './api/client';
import { interns as staticInterns, knowledgeDocs } from './data/interns';
import { HrView } from './views/HrView';
import { InternView } from './views/InternView';
import { MentorView } from './views/MentorView';
import { RecruiterView } from './views/RecruiterView';
import { getPrimaryRiskIntern, getStats } from './utils/metrics';

const roles = [
  { id: 'intern', label: '实习生', icon: GraduationCap },
  { id: 'mentor', label: '导师', icon: ClipboardCheck },
  { id: 'hr', label: 'HR', icon: Users },
  { id: 'recruiter', label: '招聘', icon: BriefcaseBusiness },
];

const defaultSelected = getPrimaryRiskIntern(staticInterns);

export function App() {
  const [role, setRole] = useState('hr');
  const [selectedId, setSelectedId] = useState(defaultSelected.id);
  const [internsData, setInternsData] = useState(staticInterns);
  const [dashboard, setDashboard] = useState(null);
  const [apiStatus, setApiStatus] = useState('静态数据 fallback');
  const [demoOpen, setDemoOpen] = useState(false);
  const [activeDemoStep, setActiveDemoStep] = useState('hr-risk');
  const [note, setNote] = useState('本周完成了基础任务，但会议表达偏少，对业务指标的归因还不够清晰，需要导师给一个优秀复盘样例。');
  const [report, setReport] = useState(defaultSelected.weeklyLog);
  const [weeklySummary, setWeeklySummary] = useState(null);
  const [reportStatus, setReportStatus] = useState('');
  const [reportSubmitting, setReportSubmitting] = useState(false);
  const [mentorDrafts, setMentorDrafts] = useState({});
  const [mentorStatus, setMentorStatus] = useState('');
  const [mentorDrafting, setMentorDrafting] = useState(false);
  const [confirmedFeedbacks, setConfirmedFeedbacks] = useState({});
  const [statusUpdatingId, setStatusUpdatingId] = useState(null);
  const [fitAnalysis, setFitAnalysis] = useState(null);
  const selected = internsData.find((item) => item.id === selectedId) || defaultSelected;
  const stats = useMemo(() => dashboard?.stats || getStats(internsData), [dashboard, internsData]);
  const demoTarget = useMemo(() => getPrimaryRiskIntern(internsData), [internsData]);
  const demoSteps = useMemo(() => makeDemoSteps(demoTarget), [demoTarget]);
  const currentMentorDraft = mentorDrafts[selected.id];

  useEffect(() => {
    let active = true;

    async function loadBackendData() {
      try {
        const [apiInterns, apiDashboard] = await Promise.all([getInterns(), getHrDashboard()]);
        if (!active) return;
        setInternsData(apiInterns);
        setDashboard(apiDashboard);
        setApiStatus('后端 API 已连接');
      } catch {
        if (!active) return;
        setInternsData(staticInterns);
        setDashboard(null);
        setApiStatus('静态数据 fallback');
      }
    }

    loadBackendData();
    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    setWeeklySummary(null);
    setReportStatus('');
    setMentorStatus('');
  }, [selected.id]);

  useEffect(() => {
    let active = true;

    async function loadFitAnalysis() {
      if (role !== 'recruiter') return;
      try {
        const analysis = await getFitAnalysis(selected.id);
        if (active) setFitAnalysis(analysis);
      } catch {
        if (active) setFitAnalysis(null);
      }
    }

    loadFitAnalysis();
    return () => {
      active = false;
    };
  }, [role, selected.id]);

  function handleRoleChange(nextRole) {
    setRole(nextRole);
    setActiveDemoStep('');
  }

  function handleDemoStep(step) {
    setSelectedId(step.selectedId);
    setRole(step.role);
    setActiveDemoStep(step.id);
  }

  function handleConfirmFeedback() {
    confirmFeedback();
  }

  async function handleSubmitReport() {
    setReportSubmitting(true);
    setReportStatus('正在请求后端规则引擎...');
    try {
      const result = await submitWeeklyReport({
        internId: selected.id,
        week: selected.stage,
        content: report,
        selfScore: selected.selfScore,
      });
      setWeeklySummary(result.aiSummary);
      setReportStatus('后端已生成 AI 周报总结，并沉淀为过程证据。');
      setApiStatus('后端 API 已连接');
    } catch {
      setWeeklySummary(null);
      setReportStatus('后端暂不可用，当前展示前端静态规则总结，演示不受影响。');
      setApiStatus('静态数据 fallback');
    } finally {
      setReportSubmitting(false);
    }
  }

  async function handleGenerateDraft() {
    setMentorDrafting(true);
    setMentorStatus('正在请求后端生成导师反馈草稿...');
    try {
      const draft = await createMentorFeedbackDraft({
        internId: selected.id,
        mentorName: selected.mentor,
        observation: note,
      });
      setMentorDrafts((current) => ({ ...current, [selected.id]: draft }));
      setMentorStatus('后端已生成反馈草稿，可继续确认同步。');
      setApiStatus('后端 API 已连接');
      return draft;
    } catch {
      setMentorStatus('后端暂不可用，当前展示前端规则草稿，确认状态会先保存在页面内。');
      setApiStatus('静态数据 fallback');
      return null;
    } finally {
      setMentorDrafting(false);
    }
  }

  async function confirmFeedback() {
    const draft = currentMentorDraft || await handleGenerateDraft();
    if (!draft?.id) {
      setConfirmedFeedbacks((current) => ({ ...current, [selected.id]: true }));
      return;
    }

    try {
      const result = await confirmMentorFeedback(draft.id);
      setConfirmedFeedbacks((current) => ({ ...current, [selected.id]: true }));
      setMentorStatus(result.status || '已同步至 HR 看板 / 已记录为过程证据');
      setApiStatus('后端 API 已连接');
    } catch {
      setConfirmedFeedbacks((current) => ({ ...current, [selected.id]: true }));
      setMentorStatus('后端确认失败，页面已保留本次确认状态；静态 Demo 不受影响。');
      setApiStatus('静态数据 fallback');
    }
  }

  async function handleUpdateStatus(internId, status) {
    setStatusUpdatingId(internId);
    try {
      await updateInterventionStatus(internId, status);
      setInternsData((items) => items.map((item) => (
        item.id === internId ? { ...item, followUpStatus: status } : item
      )));
      const nextDashboard = await getHrDashboard();
      setDashboard(nextDashboard);
      setApiStatus('后端 API 已连接');
    } catch {
      setInternsData((items) => items.map((item) => (
        item.id === internId ? { ...item, followUpStatus: status } : item
      )));
      setApiStatus('静态数据 fallback');
    } finally {
      setStatusUpdatingId(null);
    }
  }

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand">
          <div className="brand-mark"><Sparkles size={22} /></div>
          <div>
            <strong>实习能量站</strong>
            <span>业务部新人成长导航</span>
          </div>
        </div>
        <nav className="role-nav">
          {roles.map(({ id, label, icon: Icon }) => (
            <button className={role === id ? 'active' : ''} key={id} onClick={() => handleRoleChange(id)}>
              <Icon size={18} />
              {label}工作台
            </button>
          ))}
        </nav>
        <div className="knowledge-panel">
          <div className="panel-title"><Bot size={17} /> AI 知识库</div>
          {knowledgeDocs.map((doc) => <span key={doc}>{doc}</span>)}
        </div>
      </aside>

      <main className="workspace">
        <header className="topbar">
          <div>
            <p className="eyebrow">Demo · 20 名校招实习生 · 研发/产品/销售</p>
            <h1>{getRoleTitle(role)}</h1>
            <span className={`source-badge ${apiStatus.includes('后端') ? 'connected' : ''}`}>{apiStatus}</span>
          </div>
          <div className="top-actions">
            <button className={demoOpen ? 'active' : ''} onClick={() => setDemoOpen((open) => !open)}>
              <Sparkles size={17} />
              3 分钟评委演示路线
            </button>
            <button><ShieldCheck size={17} /> 权限隔离</button>
            <button><WandSparkles size={17} /> 生成周报洞察</button>
          </div>
        </header>

        {demoOpen && (
          <DemoRoutePanel steps={demoSteps} activeStep={activeDemoStep} onSelect={handleDemoStep} />
        )}

        <section className="kpi-grid">
          <Metric icon={Users} label="实习生总数" value="20" sub="覆盖研发 / 产品 / 销售" />
          <Metric icon={CalendarCheck} label="平均任务完成率" value={`${stats.avgProgress}%`} sub="较上周 +7%" />
          <Metric icon={AlertTriangle} label="需干预人数" value={stats.watchCount} sub="红/橙风险优先处理" danger />
          <Metric icon={TrendingUp} label="平均适岗度" value={`${stats.avgFit}%`} sub="只作过程证据辅助" />
        </section>

        {role === 'intern' && (
          <InternView
            selected={selected}
            report={report}
            setReport={setReport}
            summaryOverride={weeklySummary}
            onSubmitReport={handleSubmitReport}
            isSubmitting={reportSubmitting}
            reportStatus={reportStatus}
          />
        )}
        {role === 'mentor' && (
          <MentorView
            internsData={internsData}
            selected={selected}
            setSelectedId={setSelectedId}
            note={note}
            setNote={setNote}
            draft={currentMentorDraft}
            onGenerateDraft={handleGenerateDraft}
            isDrafting={mentorDrafting}
            mentorStatus={mentorStatus}
            confirmed={Boolean(confirmedFeedbacks[selected.id])}
            onConfirm={handleConfirmFeedback}
          />
        )}
        {role === 'hr' && (
          <HrView
            internsData={internsData}
            dashboard={dashboard}
            selected={selected}
            setSelectedId={setSelectedId}
            setRole={setRole}
            onUpdateStatus={handleUpdateStatus}
            statusUpdatingId={statusUpdatingId}
          />
        )}
        {role === 'recruiter' && (
          <RecruiterView
            internsData={internsData}
            selected={selected}
            setSelectedId={setSelectedId}
            fitAnalysis={fitAnalysis}
          />
        )}
      </main>
    </div>
  );
}

function makeDemoSteps(intern) {
  return [
    {
      id: 'hr-risk',
      step: '第一步',
      title: 'HR 查看整体风险',
      desc: '看红/橙风险人数、群体趋势和 AI 干预建议。',
      role: 'hr',
      selectedId: intern.id,
    },
    {
      id: 'risk-click',
      step: '第二步',
      title: '点击红/橙风险实习生',
      desc: `模拟点击 ${intern.name}，进入导师带教视角。`,
      role: 'mentor',
      selectedId: intern.id,
    },
    {
      id: 'mentor-feedback',
      step: '第三步',
      title: '导师查看 AI 结构化反馈',
      desc: '生成三段式反馈并确认同步为过程证据。',
      role: 'mentor',
      selectedId: intern.id,
    },
    {
      id: 'recruiter-fit',
      step: '第四步',
      title: '招聘查看适岗度与转正观察',
      desc: '查看证据链、人才池标签和推荐面谈问题。',
      role: 'recruiter',
      selectedId: intern.id,
    },
  ];
}

function getRoleTitle(currentRole) {
  return {
    intern: '我的成长导航与 AI 陪伴',
    mentor: '导师标准化带教工作台',
    hr: 'HR 全局风险预警与群体洞察',
    recruiter: '招聘适岗度分析与转正观察',
  }[currentRole];
}
