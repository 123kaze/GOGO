import React, { useEffect, useMemo, useState } from 'react';
import {
  AlertTriangle,
  Bot,
  BriefcaseBusiness,
  CalendarCheck,
  ClipboardCheck,
  GraduationCap,
  LogOut,
  Sparkles,
  RefreshCcw,
  ShieldCheck,
  TrendingUp,
  Users,
} from 'lucide-react';
import { AuthGate } from './components/AuthGate';
import { AICalibrationPanel } from './components/AICalibrationPanel';
import { DemoRoutePanel } from './components/DemoRoutePanel';
import { HeroButton, Metric } from './components/common';
import { RoleActionPanel } from './components/RoleActionPanel';
import {
  confirmMentorFeedback,
  addCalibrationComment,
  applyTalentPoolDecision,
  createArtifact,
  createCalibration,
  createHrReview,
  createMentorFeedbackDraft,
  createMentorReview,
  createRoleAction,
  demoLogin,
  draftMentorReview,
  getFitAnalysis,
  getArtifacts,
  getCalibrations,
  getCurrentUser,
  getEvaluationSummary,
  getHrDashboard,
  getHrInterventionAdvice,
  getHrReviews,
  getInterns,
  getMentorReviews,
  getTalentPool,
  getTalentPoolDetail,
  login,
  logout,
  resetDemoData,
  reviewArtifact,
  submitWeeklyReport,
  updateInterventionStatus,
  completeCalibration,
} from './api/client';
import { interns as staticInterns, knowledgeDocs } from './data/interns';
import { HrView } from './views/HrView';
import { InternView } from './views/InternView';
import { LoginView } from './views/LoginView';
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
  const [currentUser, setCurrentUser] = useState(null);
  const [authStatus, setAuthStatus] = useState('checking');
  const [authMessage, setAuthMessage] = useState('');
  const [selectedId, setSelectedId] = useState(defaultSelected.id);
  const [internsData, setInternsData] = useState(staticInterns);
  const [dashboard, setDashboard] = useState(null);
  const [apiStatus, setApiStatus] = useState('正在连接后端 API...');
  const [demoResetStatus, setDemoResetStatus] = useState('');
  const [resettingDemo, setResettingDemo] = useState(false);
  const [demoOpen, setDemoOpen] = useState(false);
  const [activeDemoStep, setActiveDemoStep] = useState('hr-risk');
  const [note, setNote] = useState('本周完成了基础任务，但会议表达偏少，对业务指标的归因还不够清晰，需要导师给一个优秀复盘样例。');
  const [report, setReport] = useState(defaultSelected.weeklyLog);
  const [reportSelfScore, setReportSelfScore] = useState(defaultSelected.selfScore);
  const [weeklySummary, setWeeklySummary] = useState(null);
  const [weeklySignals, setWeeklySignals] = useState(null);
  const [weeklyTrace, setWeeklyTrace] = useState(null);
  const [reportStatus, setReportStatus] = useState('');
  const [reportSubmitting, setReportSubmitting] = useState(false);
  const [calibrationDraft, setCalibrationDraft] = useState(null);
  const [mentorDrafts, setMentorDrafts] = useState({});
  const [mentorStatus, setMentorStatus] = useState('');
  const [mentorDrafting, setMentorDrafting] = useState(false);
  const [confirmedFeedbacks, setConfirmedFeedbacks] = useState({});
  const [statusUpdatingId, setStatusUpdatingId] = useState(null);
  const [fitAnalysis, setFitAnalysis] = useState(null);
  const [hrAdvice, setHrAdvice] = useState(null);
  const [artifacts, setArtifacts] = useState([]);
  const [mentorReviews, setMentorReviews] = useState([]);
  const [hrReviews, setHrReviews] = useState([]);
  const [talentPoolDetail, setTalentPoolDetail] = useState(null);
  const [talentPoolItems, setTalentPoolItems] = useState([]);
  const [calibrations, setCalibrations] = useState([]);
  const [evaluationSummary, setEvaluationSummary] = useState(null);
  const [enterpriseStatus, setEnterpriseStatus] = useState('');
  const [enterpriseSaving, setEnterpriseSaving] = useState(false);
  const [mentorReviewDraft, setMentorReviewDraft] = useState(null);
  const selected = internsData.find((item) => item.id === selectedId) || internsData[0] || defaultSelected;
  const stats = useMemo(() => dashboard?.stats || getStats(internsData), [dashboard, internsData]);
  const demoTarget = useMemo(() => getPrimaryRiskIntern(internsData), [internsData]);
  const demoSteps = useMemo(() => makeDemoSteps(demoTarget), [demoTarget]);
  const currentMentorDraft = mentorDrafts[selected.id];
  const canSwitchRoles = authStatus === 'offline' || currentUser?.role === 'admin';
  const visibleRoles = canSwitchRoles ? roles : roles.filter((item) => item.id === role);
  const aiCapability = useMemo(() => ({
    status: apiStatus,
    trace: weeklyTrace || currentMentorDraft?.aiTrace || fitAnalysis?.aiTrace || hrAdvice?.aiTrace,
    signals: weeklySignals,
    evidence: weeklySignals?.evidenceQuotes?.length ? weeklySignals.evidenceQuotes : selected.riskEvidence,
  }), [apiStatus, weeklyTrace, currentMentorDraft, fitAnalysis, hrAdvice, weeklySignals, selected.riskEvidence]);
  const githubMessage = useMemo(() => {
    const params = new URLSearchParams(window.location.search);
    if (params.get('auth') === 'github_success') return '已通过 GitHub 验证身份，并进入系统。';
    if (params.get('auth') === 'github_failed') return 'GitHub 登录失败，请使用密码或评委快捷登录。';
    return '';
  }, []);

  useEffect(() => {
    let active = true;

    async function checkAuth() {
      try {
        const result = await getCurrentUser();
        if (!active) return;
        applyAuthenticatedUser(result.user);
        setApiStatus('后端 API 已连接');
      } catch (error) {
        if (!active) return;
        if (error.status === 401 || error.status === 403) {
          setAuthStatus('unauthenticated');
          setCurrentUser(null);
          setApiStatus('后端 API 已连接');
        } else {
          setAuthStatus('offline');
          setCurrentUser(null);
          setInternsData(staticInterns);
          setDashboard(null);
          setApiStatus('静态数据 fallback');
        }
      }
    }

    checkAuth();
    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    let active = true;

    async function loadBackendData() {
      if (authStatus === 'checking' || authStatus === 'unauthenticated') return;
      if (authStatus === 'offline') {
        setInternsData(staticInterns);
        setDashboard(null);
        return;
      }
      try {
        const apiInterns = await getInterns();
        if (!active) return;
        const nextInterns = apiInterns.length > 0 ? apiInterns : staticInterns;
        setInternsData(nextInterns);
        setSelectedId(selectInitialInternId(currentUser, nextInterns));
        if (canViewHRDashboard(currentUser)) {
          const apiDashboard = await getHrDashboard();
          if (active) setDashboard(apiDashboard);
        } else {
          setDashboard(null);
        }
        setApiStatus('后端 API 已连接');
      } catch (error) {
        if (!active) return;
        if (error.status === 401) {
          setAuthStatus('unauthenticated');
          setCurrentUser(null);
        } else {
          setInternsData(staticInterns);
          setDashboard(null);
          setApiStatus('静态数据 fallback');
        }
      }
    }

    loadBackendData();
    return () => {
      active = false;
    };
  }, [authStatus, currentUser?.id]);

  useEffect(() => {
    if (calibrationDraft?.targetId === selected.id) {
      setWeeklySummary(null);
      setWeeklySignals(null);
      setWeeklyTrace(null);
      setMentorStatus('');
      setReport(calibrationDraft.report);
      setReportSelfScore(calibrationDraft.selfScore);
      setReportStatus(`已填入「${calibrationDraft.label}」校准样例，自评分 ${calibrationDraft.selfScore}。提交后可观察信号抽取、保护线和评分重算。`);
      setCalibrationDraft(null);
      return;
    }
    setWeeklySummary(null);
    setWeeklySignals(null);
    setWeeklyTrace(null);
    setReportStatus('');
    setMentorStatus('');
    setReport(selected.weeklyLog);
    setReportSelfScore(selected.selfScore);
  }, [selected.id, selected.selfScore, selected.weeklyLog, calibrationDraft]);

  useEffect(() => {
    let active = true;

    async function loadFitAnalysis() {
      if (role !== 'recruiter' || authStatus === 'checking' || authStatus === 'unauthenticated') return;
      try {
        const analysis = await getFitAnalysis(selected.id);
        if (active) {
          setFitAnalysis(analysis);
          setApiStatus(statusFromAITrace(analysis.aiTrace, '后端 API 已连接'));
        }
      } catch {
        if (active) setFitAnalysis(null);
      }
    }

    loadFitAnalysis();
    return () => {
      active = false;
    };
  }, [authStatus, role, selected.id]);

  useEffect(() => {
    let active = true;

    async function loadHrAdvice() {
      if (role !== 'hr' || authStatus === 'checking' || authStatus === 'unauthenticated') return;
      try {
        const advice = await getHrInterventionAdvice(selected.id);
        if (active) {
          setHrAdvice(advice);
          setApiStatus(statusFromAITrace(advice.aiTrace, '后端 API 已连接'));
        }
      } catch {
        if (active) setHrAdvice(null);
      }
    }

    loadHrAdvice();
    return () => {
      active = false;
    };
  }, [authStatus, role, selected.id]);

  useEffect(() => {
    let active = true;

    async function loadEnterpriseData() {
      if (authStatus === 'checking' || authStatus === 'unauthenticated') return;
      if (authStatus === 'offline') {
        if (!active) return;
        setArtifacts([]);
        setMentorReviews([]);
        setHrReviews([]);
        setTalentPoolDetail(null);
        setTalentPoolItems([]);
        setCalibrations([]);
        setEvaluationSummary(makeFallbackEvaluation(selected));
        return;
      }
      try {
        const [summaryResult, artifactsResult] = await Promise.all([
          getEvaluationSummary(selected.id),
          getArtifacts(selected.id),
        ]);
        if (!active) return;
        setEvaluationSummary(summaryResult);
        setArtifacts(artifactsResult.artifacts || []);

        if (role === 'mentor' || role === 'intern' || role === 'hr') {
          try {
            const result = await getMentorReviews(selected.id);
            if (active) setMentorReviews(result.reviews || []);
          } catch {
            if (active) setMentorReviews([]);
          }
        }
        if (role === 'hr') {
          const [hrResult, calibrationResult, talentResult] = await Promise.all([
            getHrReviews(selected.id),
            getCalibrations(selected.id),
            getTalentPoolDetail(selected.id),
          ]);
          if (!active) return;
          setHrReviews(hrResult.reviews || []);
          setCalibrations(calibrationResult.sessions || []);
          setTalentPoolDetail(talentResult);
        } else if (role === 'recruiter') {
          const [talentResult, poolResult] = await Promise.all([
            getTalentPoolDetail(selected.id),
            getTalentPool(),
          ]);
          if (!active) return;
          setTalentPoolDetail(talentResult);
          setTalentPoolItems(poolResult.items || []);
          setHrReviews([]);
          setCalibrations([]);
        } else {
          setTalentPoolDetail(null);
          setTalentPoolItems([]);
          if (role !== 'mentor' && role !== 'intern') setMentorReviews([]);
          setHrReviews([]);
          setCalibrations([]);
        }
        setEnterpriseStatus('');
      } catch {
        if (!active) return;
        setEvaluationSummary(makeFallbackEvaluation(selected));
        setEnterpriseStatus('企业评价接口暂不可用，当前保留静态过程评价用于演示。');
      }
    }

    loadEnterpriseData();
    return () => {
      active = false;
    };
  }, [authStatus, role, selected.id]);

  function handleRoleChange(nextRole) {
    if (!canSwitchRoles && nextRole !== currentUser?.role) return;
    setRole(nextRole);
    setActiveDemoStep('');
  }

  function handleDemoStep(step) {
    if (!canSwitchRoles) return;
    setSelectedId(step.selectedId);
    setRole(step.role);
    setActiveDemoStep(step.id);
  }

  function handleConfirmFeedback() {
    confirmFeedback();
  }

  function handleApplyCalibrationSample(sample) {
    let target = selected;
    if (canSwitchRoles) {
      target = sample.preferPrimaryRisk ? getPrimaryRiskIntern(internsData) : selected;
      setSelectedId(target.id);
      setRole('intern');
    }
    setCalibrationDraft({ ...sample, targetId: target.id });
  }

  async function handleResetDemoData() {
    setResettingDemo(true);
    setDemoResetStatus('正在重置演示数据...');
    try {
      const result = await resetDemoData();
      const nextInterns = result.interns || staticInterns;
      const nextSelected = getPrimaryRiskIntern(nextInterns);
      setInternsData(nextInterns);
      setDashboard(result.hrDashboard || null);
      setSelectedId(nextSelected.id);
      setRole('hr');
      setWeeklySummary(null);
      setWeeklySignals(null);
      setWeeklyTrace(null);
      setReport(nextSelected.weeklyLog);
      setReportSelfScore(nextSelected.selfScore);
      setReportStatus('');
      setMentorDrafts({});
      setMentorStatus('');
      setConfirmedFeedbacks({});
      setFitAnalysis(null);
      setHrAdvice(null);
      setArtifacts([]);
      setMentorReviews([]);
      setHrReviews([]);
      setTalentPoolDetail(null);
      setTalentPoolItems([]);
      setCalibrations([]);
      setEvaluationSummary(null);
      setMentorReviewDraft(null);
      setEnterpriseStatus('');
      setActiveDemoStep('hr-risk');
      setApiStatus('后端 API 已连接');
      setDemoResetStatus(result.message || '演示数据已重置，可重新开始 3 分钟演示。');
    } catch {
      const fallbackSelected = getPrimaryRiskIntern(staticInterns);
      setInternsData(staticInterns);
      setDashboard(null);
      setSelectedId(fallbackSelected.id);
      setRole('hr');
      setWeeklySummary(null);
      setWeeklySignals(null);
      setWeeklyTrace(null);
      setReport(fallbackSelected.weeklyLog);
      setReportSelfScore(fallbackSelected.selfScore);
      setReportStatus('');
      setMentorDrafts({});
      setMentorStatus('');
      setConfirmedFeedbacks({});
      setFitAnalysis(null);
      setHrAdvice(null);
      setArtifacts([]);
      setMentorReviews([]);
      setHrReviews([]);
      setTalentPoolDetail(null);
      setTalentPoolItems([]);
      setCalibrations([]);
      setEvaluationSummary(makeFallbackEvaluation(fallbackSelected));
      setMentorReviewDraft(null);
      setEnterpriseStatus('后端不可用，企业评价数据使用静态 fallback。');
      setActiveDemoStep('hr-risk');
      setApiStatus('静态数据 fallback');
      setDemoResetStatus('后端不可用，当前仍可使用静态数据 fallback。');
    } finally {
      setResettingDemo(false);
    }
  }

  async function handleSubmitReport() {
    setReportSubmitting(true);
    setReportStatus('正在请求后端规则引擎...');
    try {
      const result = await submitWeeklyReport({
        internId: selected.id,
        week: selected.stage,
        content: report,
        selfScore: reportSelfScore,
      });
      setWeeklySummary(result.aiSummary);
      setWeeklySignals(result.aiSignals);
      setWeeklyTrace(result.aiTrace);
      if (result.updatedIntern) {
        setInternsData((items) => mergeIntern(items, result.updatedIntern));
      }
      if (result.fitAnalysis) {
        setFitAnalysis(result.fitAnalysis);
      }
      if (canViewHRDashboard(currentUser)) {
        const nextDashboard = await getHrDashboard();
        setDashboard(nextDashboard);
      }
      try {
        setEvaluationSummary(await getEvaluationSummary(selected.id));
      } catch {
        setEvaluationSummary(makeFallbackEvaluation(result.updatedIntern || selected));
      }
      setReportStatus('最近一次提交已影响风险评估 / 适岗度评估，并沉淀为过程证据。');
      setApiStatus(statusFromAITrace(result.aiTrace, '后端 API 已连接'));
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
      const normalizedDraft = {
        ...draft,
        id: draft.feedback?.id || draft.id,
        aiDraft: draft.feedback?.aiDraft || draft.aiDraft,
        confirmed: draft.feedback?.confirmed || false,
      };
      setMentorDrafts((current) => ({ ...current, [selected.id]: normalizedDraft }));
      setMentorStatus(normalizedDraft.aiTrace?.usedFallback
        ? '后端本地规则已生成反馈草稿，当前未调用真实 AI；可继续确认同步。'
        : '真实 AI 已生成反馈草稿，可继续确认同步。');
      setApiStatus(statusFromAITrace(normalizedDraft.aiTrace, '后端 API 已连接'));
      return normalizedDraft;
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
      if (result.updatedIntern) {
        setInternsData((items) => mergeIntern(items, result.updatedIntern));
      }
      if (canViewHRDashboard(currentUser)) {
        const nextDashboard = await getHrDashboard();
        setDashboard(nextDashboard);
      }
      if (role === 'recruiter') {
        const analysis = await getFitAnalysis(selected.id);
        setFitAnalysis(analysis);
      }
      try {
        setEvaluationSummary(await getEvaluationSummary(selected.id));
      } catch {
        setEvaluationSummary(makeFallbackEvaluation(result.updatedIntern || selected));
      }
      setMentorStatus(result.message || result.status || '已同步至 HR 看板 / 已记录为过程证据');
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
      const result = await updateInterventionStatus(internId, status);
      if (result.updatedIntern) {
        setInternsData((items) => mergeIntern(items, result.updatedIntern));
      } else {
        setInternsData((items) => items.map((item) => (
          item.id === internId ? { ...item, followUpStatus: status } : item
        )));
      }
      if (result.hrDashboard) {
        setDashboard(result.hrDashboard);
      } else {
        const nextDashboard = await getHrDashboard();
        setDashboard(nextDashboard);
      }
      if (role === 'recruiter' && selected.id === internId) {
        const analysis = await getFitAnalysis(internId);
        setFitAnalysis(analysis);
      }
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

  async function refreshEvaluation(internId = selected.id) {
    try {
      const summary = await getEvaluationSummary(internId);
      setEvaluationSummary(summary);
      return summary;
    } catch {
      const target = internsData.find((item) => item.id === internId) || selected;
      const fallback = makeFallbackEvaluation(target);
      setEvaluationSummary(fallback);
      return fallback;
    }
  }

  async function handleCreateArtifact(payload) {
    setEnterpriseSaving(true);
    setEnterpriseStatus('正在提交工作交付物...');
    try {
      const created = await createArtifact(selected.id, payload);
      setArtifacts((items) => [created, ...items]);
      await refreshEvaluation(selected.id);
      setEnterpriseStatus('交付物已提交，已进入导师评价与综合评价证据链。');
      setApiStatus('后端 API 已连接');
    } catch {
      setEnterpriseStatus('交付物提交失败：后端暂不可用或当前角色无权限。');
      setApiStatus('静态数据 fallback');
    } finally {
      setEnterpriseSaving(false);
    }
  }

  async function handleReviewArtifact(artifactId, payload) {
    setEnterpriseSaving(true);
    setEnterpriseStatus('正在保存交付物评价...');
    try {
      const updated = await reviewArtifact(artifactId, payload);
      setArtifacts((items) => items.map((item) => (item.id === updated.id ? updated : item)));
      await refreshEvaluation(selected.id);
      setEnterpriseStatus('交付物评价已沉淀为导师过程证据。');
      setApiStatus('后端 API 已连接');
    } catch {
      setEnterpriseStatus('交付物评价保存失败：请确认导师 / HR / 管理员权限。');
    } finally {
      setEnterpriseSaving(false);
    }
  }

  async function handleDraftMentorReview() {
    setEnterpriseSaving(true);
    setEnterpriseStatus('正在生成导师阶段评价草稿...');
    try {
      const draft = await draftMentorReview(selected.id);
      setMentorReviewDraft(draft);
      setEnterpriseStatus('AI 已生成评分建议和证据草稿，最终分数需导师确认。');
      setApiStatus('后端 API 已连接');
      return draft;
    } catch {
      setEnterpriseStatus('导师评价草稿生成失败，仍可手动提交评分。');
      return null;
    } finally {
      setEnterpriseSaving(false);
    }
  }

  async function handleCreateMentorReview(payload) {
    setEnterpriseSaving(true);
    setEnterpriseStatus('正在提交导师阶段评价...');
    try {
      const created = await createMentorReview(selected.id, payload);
      setMentorReviews((items) => [created, ...items]);
      setMentorReviewDraft(null);
      await refreshEvaluation(selected.id);
      setEnterpriseStatus('导师阶段评价已提交，并进入人才池综合评价。');
      setApiStatus('后端 API 已连接');
    } catch {
      setEnterpriseStatus('导师阶段评价提交失败：请确认该实习生属于当前导师或使用管理员账号演示。');
    } finally {
      setEnterpriseSaving(false);
    }
  }

  async function handleCreateHRReview(payload) {
    setEnterpriseSaving(true);
    setEnterpriseStatus('正在提交 HR 观察评价...');
    try {
      const created = await createHrReview(selected.id, payload);
      setHrReviews((items) => [created, ...items]);
      await refreshEvaluation(selected.id);
      setEnterpriseStatus('HR 观察评价已提交，可用于校准和人才池决策。');
      setApiStatus('后端 API 已连接');
    } catch {
      setEnterpriseStatus('HR 观察评价提交失败：请确认 HR / 管理员权限。');
    } finally {
      setEnterpriseSaving(false);
    }
  }

  async function handleTalentPoolDecision(payload) {
    setEnterpriseSaving(true);
    setEnterpriseStatus('正在写入人才池决策留痕...');
    try {
      const detail = await applyTalentPoolDecision(selected.id, payload);
      setTalentPoolDetail(detail);
      await refreshEvaluation(selected.id);
      try {
        const pool = await getTalentPool();
        setTalentPoolItems(pool.items || []);
      } catch {
        // 详情页已经更新，列表刷新失败不影响本次决策展示。
      }
      setEnterpriseStatus('人才池状态已更新，并写入 TalentPoolDecision 决策记录。');
      setApiStatus('后端 API 已连接');
    } catch {
      setEnterpriseStatus('人才池操作失败：招聘 / HR / 管理员才可执行决策。');
    } finally {
      setEnterpriseSaving(false);
    }
  }

  async function handleRoleAction(payload) {
    setEnterpriseSaving(true);
    setEnterpriseStatus('正在写入角色动作...');
    try {
      const result = await createRoleAction(selected.id, payload);
      setEvaluationSummary(result.evaluation || await refreshEvaluation(selected.id));
      setEnterpriseStatus('角色动作已写入过程证据，并刷新综合评价。');
      setApiStatus('后端 API 已连接');
    } catch {
      setEnterpriseStatus('角色动作写入失败：请确认当前角色有权访问该实习生。');
      setApiStatus('静态数据 fallback');
    } finally {
      setEnterpriseSaving(false);
    }
  }

  async function handleCreateCalibration(payload) {
    setEnterpriseSaving(true);
    setEnterpriseStatus('正在发起校准会...');
    try {
      const created = await createCalibration(selected.id, payload);
      setCalibrations((items) => [created, ...items]);
      await refreshEvaluation(selected.id);
      setEnterpriseStatus('校准会已发起，可邀请导师 / HR / 招聘补充意见。');
    } catch {
      setEnterpriseStatus('校准会发起失败：请确认 HR / 管理员权限。');
    } finally {
      setEnterpriseSaving(false);
    }
  }

  async function handleAddCalibrationComment(sessionId, comment) {
    if (!comment.trim()) return;
    setEnterpriseSaving(true);
    try {
      await addCalibrationComment(sessionId, { comment });
      const result = await getCalibrations(selected.id);
      setCalibrations(result.sessions || []);
      setEnterpriseStatus('校准意见已记录。');
    } catch {
      setEnterpriseStatus('校准意见保存失败。');
    } finally {
      setEnterpriseSaving(false);
    }
  }

  async function handleCompleteCalibration(sessionId, payload) {
    setEnterpriseSaving(true);
    setEnterpriseStatus('正在完成校准...');
    try {
      const completed = await completeCalibration(sessionId, payload);
      setCalibrations((items) => items.map((item) => (item.id === completed.id ? completed : item)));
      await refreshEvaluation(selected.id);
      setEnterpriseStatus('校准已完成，最终人才池状态已留痕。');
    } catch {
      setEnterpriseStatus('校准完成失败。');
    } finally {
      setEnterpriseSaving(false);
    }
  }

  async function handlePasswordLogin(credentials) {
    setAuthMessage('');
    try {
      const result = await login(credentials);
      applyAuthenticatedUser(result.user);
      setAuthMessage(result.message || '登录成功');
    } catch {
      setAuthMessage('登录失败，请检查邮箱和密码。');
    }
  }

  async function handleDemoLogin(nextRole) {
    setAuthMessage('');
    try {
      const result = await demoLogin(nextRole);
      applyAuthenticatedUser(result.user);
      setAuthMessage(result.message || '已进入评委演示账号');
    } catch {
      setAuthMessage('演示快捷登录不可用，请确认后端已启动且 DEMO_AUTH_ENABLED=true。');
    }
  }

  async function handleLogout() {
    try {
      await logout();
    } catch {
      // 前端仍回到登录页，避免过期 cookie 影响演示节奏。
    }
    setCurrentUser(null);
    setAuthStatus('unauthenticated');
    setRole('hr');
    setInternsData(staticInterns);
    setDashboard(null);
    setSelectedId(defaultSelected.id);
    setAuthMessage('已退出登录。');
  }

  function applyAuthenticatedUser(user) {
    setCurrentUser(user);
    setAuthStatus('authenticated');
    setRole(defaultRoleForUser(user));
    if (user?.internId) setSelectedId(user.internId);
  }

  return (
    <AuthGate
      status={authStatus}
      loginView={(
        <LoginView
          onPasswordLogin={handlePasswordLogin}
          onDemoLogin={handleDemoLogin}
          statusText={authMessage}
          githubMessage={githubMessage}
        />
      )}
    >
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand">
          <div className="brand-mark"><Sparkles size={22} /></div>
          <div>
            <strong>实习能量站</strong>
            <span>过程评价与人才池转化</span>
          </div>
        </div>
        <nav className="role-nav">
          {visibleRoles.map(({ id, label, icon: Icon }) => (
            <HeroButton className={role === id ? 'active' : ''} key={id} onClick={() => handleRoleChange(id)} variant={role === id ? 'solid' : 'flat'}>
              <Icon size={18} />
              {label}工作台
            </HeroButton>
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
            <span className={`source-badge ${isLiveStatus(apiStatus) ? 'connected' : ''}`}>{apiStatus}</span>
          </div>
          <div className="top-actions">
            {currentUser && (
              <div className="user-chip">
                <ShieldCheck size={16} />
                <div>
                  <b>{currentUser.name}</b>
                  <span>{roleLabel(currentUser.role)} · {currentUser.accessScope}</span>
                </div>
              </div>
            )}
            {canSwitchRoles && (
              <HeroButton className={demoOpen ? 'active' : ''} onClick={() => setDemoOpen((open) => !open)}>
                <Sparkles size={17} />
                3 分钟评委演示路线
              </HeroButton>
            )}
            {canSwitchRoles && (
              <HeroButton onClick={handleResetDemoData} disabled={resettingDemo}>
                <RefreshCcw size={17} />
                {resettingDemo ? '重置中...' : '重置演示数据'}
              </HeroButton>
            )}
            {authStatus !== 'offline' && (
              <HeroButton onClick={handleLogout}>
                <LogOut size={17} />
                退出登录
              </HeroButton>
            )}
            {demoResetStatus && <span className="top-action-note">{demoResetStatus}</span>}
          </div>
        </header>

        {demoOpen && canSwitchRoles && (
          <DemoRoutePanel steps={demoSteps} activeStep={activeDemoStep} onSelect={handleDemoStep} />
        )}

        <AICalibrationPanel role={role} canUseDemoTarget={canSwitchRoles} onApply={handleApplyCalibrationSample} />

        <RoleActionPanel
          role={currentUser?.role === 'admin' ? role : currentUser?.role || role}
          selected={selected}
          status={enterpriseStatus}
          isSaving={enterpriseSaving}
          onSubmit={handleRoleAction}
        />

        <section className="kpi-grid">
          <Metric icon={Users} label="授权可见实习生" value={internsData.length} sub="按当前登录身份过滤" />
          <Metric icon={CalendarCheck} label="平均任务完成率" value={`${stats.avgProgress}%`} sub="较上周 +7%" />
          <Metric icon={AlertTriangle} label="需干预人数" value={stats.watchCount} sub="红/橙风险优先处理" danger />
          <Metric icon={TrendingUp} label="平均适岗度" value={`${stats.avgFit}%`} sub="只作过程证据辅助" />
        </section>

        {role === 'intern' && (
          <InternView
            selected={selected}
            report={report}
            setReport={setReport}
            selfScore={reportSelfScore}
            setSelfScore={setReportSelfScore}
            summaryOverride={weeklySummary}
            aiSignals={weeklySignals}
            aiTrace={weeklyTrace}
            onSubmitReport={handleSubmitReport}
            isSubmitting={reportSubmitting}
            reportStatus={reportStatus}
            artifacts={artifacts}
            mentorReviews={mentorReviews}
            evaluationSummary={evaluationSummary}
            enterpriseStatus={enterpriseStatus}
            isEnterpriseSaving={enterpriseSaving}
            onCreateArtifact={handleCreateArtifact}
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
            artifacts={artifacts}
            mentorReviews={mentorReviews}
            evaluationSummary={evaluationSummary}
            enterpriseStatus={enterpriseStatus}
            isEnterpriseSaving={enterpriseSaving}
            mentorReviewDraft={mentorReviewDraft}
            onReviewArtifact={handleReviewArtifact}
            onDraftMentorReview={handleDraftMentorReview}
            onCreateMentorReview={handleCreateMentorReview}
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
            hrAdvice={hrAdvice}
            aiCapability={aiCapability}
            evaluationSummary={evaluationSummary}
            hrReviews={hrReviews}
            calibrations={calibrations}
            enterpriseStatus={enterpriseStatus}
            isEnterpriseSaving={enterpriseSaving}
            onCreateHRReview={handleCreateHRReview}
            onCreateCalibration={handleCreateCalibration}
            onAddCalibrationComment={handleAddCalibrationComment}
            onCompleteCalibration={handleCompleteCalibration}
          />
        )}
        {role === 'recruiter' && (
          <RecruiterView
            internsData={internsData}
            selected={selected}
            setSelectedId={setSelectedId}
            fitAnalysis={fitAnalysis}
            talentPoolDetail={talentPoolDetail}
            talentPoolItems={talentPoolItems}
            evaluationSummary={evaluationSummary}
            enterpriseStatus={enterpriseStatus}
            isEnterpriseSaving={enterpriseSaving}
            onTalentPoolDecision={handleTalentPoolDecision}
          />
        )}
      </main>
    </div>
    </AuthGate>
  );
}

function makeDemoSteps(intern) {
  return [
    {
      id: 'hr-risk',
      step: '第一步',
      title: 'HR 发现红/橙风险人员',
      desc: `定位 ${intern.name}，查看判断依据和干预建议。`,
      role: 'hr',
      selectedId: intern.id,
    },
    {
      id: 'risk-click',
      step: '第二步',
      title: '导师查看风险证据链',
      desc: '解释系统为什么提醒导师关注这个人。',
      role: 'mentor',
      selectedId: intern.id,
    },
    {
      id: 'mentor-feedback',
      step: '第三步',
      title: '导师确认三段式反馈',
      desc: '确认反馈后，系统沉淀为过程证据并同步 HR 看板。',
      role: 'mentor',
      selectedId: intern.id,
    },
    {
      id: 'recruiter-fit',
      step: '第四步',
      title: '招聘查看适岗闭环',
      desc: '查看适岗度、过程证据、人才池标签和面谈问题。',
      role: 'recruiter',
      selectedId: intern.id,
    },
  ];
}

function getRoleTitle(currentRole) {
  return {
    intern: '我的任务交付与成长反馈',
    mentor: '导师阶段评价与带教协同',
    hr: 'HR 过程评价、风险与校准',
    recruiter: '人才池转化与候选人决策',
  }[currentRole];
}

function defaultRoleForUser(user) {
  if (!user) return 'hr';
  if (user.role === 'admin') return 'hr';
  return user.role;
}

function selectInitialInternId(user, interns) {
  if (user?.internId && interns.some((item) => item.id === user.internId)) {
    return user.internId;
  }
  return (getPrimaryRiskIntern(interns) || interns[0] || defaultSelected).id;
}

function canViewHRDashboard(user) {
  return user?.role === 'hr' || user?.role === 'admin';
}

function roleLabel(role) {
  return {
    intern: '实习生',
    mentor: '导师',
    hr: 'HR',
    recruiter: '招聘',
    admin: '管理员',
  }[role] || '未授权';
}

function mergeIntern(items, updatedIntern) {
  const exists = items.some((item) => item.id === updatedIntern.id);
  if (!exists) return [...items, updatedIntern];
  return items.map((item) => (item.id === updatedIntern.id ? { ...item, ...updatedIntern } : item));
}

function statusFromAITrace(trace, fallback) {
  if (!trace) return fallback;
  return trace.usedFallback ? '本地规则 fallback' : '真实 AI 已启用';
}

function isLiveStatus(status) {
  return status.includes('后端') || status.includes('真实 AI') || status.includes('本地规则');
}

function makeFallbackEvaluation(intern) {
  const performance = Math.round((intern.progress * 0.45) + (intern.fit * 0.35) + ((100 - riskWeight(intern.risk)) * 0.2));
  const potential = Math.round(((intern.skills?.学习敏捷 || intern.fit) * 0.45) + (intern.aiUsage * 0.25) + (intern.fit * 0.3));
  const fit = intern.fit;
  const confidence = intern.riskEvidence?.length > 2 ? 64 : 48;
  return {
    performanceScore: performance,
    potentialScore: potential,
    fitScore: fit,
    talentPoolSuggestion: confidence < 60 ? 'insufficient_evidence' : (fit >= 82 ? 'recommend' : 'observe'),
    scoreBreakdown: {
      导师工作评价: Math.max(50, performance - 4),
      工作交付物质量: Math.max(50, intern.progress),
      'HR 观察评价': Math.max(50, 100 - riskWeight(intern.risk)),
      'AI 过程信号': Math.max(45, 100 - riskWeight(intern.risk)),
    },
    evidenceSummary: [
      `任务完成率 ${intern.progress}%，当前风险 ${intern.risk}。`,
      ...(intern.riskEvidence || []).slice(0, 2),
    ],
    conflictWarnings: intern.risk === '红色' && fit >= 75 ? ['高适岗度与红色风险并存，建议发起多人校准。'] : [],
    missingEvidence: ['后端暂不可用，缺少实时导师评价 / HR 观察 / 人才池决策记录。'],
    confidenceScore: confidence,
    disclaimer: 'AI 仅作辅助参考，最终结论需由 HR / 导师 / 招聘确认',
  };
}

function riskWeight(risk) {
  return {
    红色: 35,
    橙色: 22,
    黄色: 12,
    绿色: 4,
  }[risk] || 10;
}
