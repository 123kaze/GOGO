const API_BASE = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api';
const TIMEOUT_MS = 10000;

async function request(path, options = {}) {
  const controller = new AbortController();
  const timeout = window.setTimeout(() => controller.abort(), TIMEOUT_MS);

  try {
    const response = await fetch(`${API_BASE}${path}`, {
      ...options,
      signal: controller.signal,
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
        ...(options.headers || {}),
      },
    });
    if (!response.ok) {
      const error = new Error(`API ${response.status}: ${path}`);
      error.status = response.status;
      throw error;
    }
    if (response.status === 204) return null;
    return response.json();
  } finally {
    window.clearTimeout(timeout);
  }
}

export function getCurrentUser() {
  return request('/auth/me');
}

export function login(payload) {
  return request('/auth/login', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function demoLogin(role) {
  return request('/auth/demo-login', {
    method: 'POST',
    body: JSON.stringify({ role }),
  });
}

export function logout() {
  return request('/auth/logout', {
    method: 'POST',
    body: JSON.stringify({}),
  });
}

export function getGithubLoginURL() {
  return `${API_BASE}/auth/github/start`;
}

export function getInterns() {
  return request('/interns');
}

export function getHrDashboard() {
  return request('/dashboard/hr');
}

export function resetDemoData() {
  return request('/demo/reset', {
    method: 'POST',
    body: JSON.stringify({}),
  });
}

export function submitWeeklyReport(payload) {
  return request('/weekly-reports', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function createMentorFeedbackDraft(payload) {
  return request('/mentor-feedbacks/draft', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function confirmMentorFeedback(id) {
  return request(`/mentor-feedbacks/${id}/confirm`, {
    method: 'PATCH',
    body: JSON.stringify({}),
  });
}

export function updateInterventionStatus(internId, status) {
  return request(`/interventions/${internId}/status`, {
    method: 'PATCH',
    body: JSON.stringify({ status }),
  });
}

export function getFitAnalysis(internId) {
  return request(`/interns/${internId}/fit-analysis`);
}

export function getHrInterventionAdvice(internId) {
  return request(`/interns/${internId}/hr-intervention-advice`, {
    method: 'POST',
    body: JSON.stringify({}),
  });
}

export function getEvaluationSummary(internId) {
  return request(`/interns/${internId}/evaluation-summary`);
}

export function createRoleAction(internId, payload) {
  return request(`/interns/${internId}/actions`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function getArtifacts(internId) {
  return request(`/interns/${internId}/artifacts`);
}

export function createArtifact(internId, payload) {
  return request(`/interns/${internId}/artifacts`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function reviewArtifact(artifactId, payload) {
  return request(`/artifacts/${artifactId}/review`, {
    method: 'PATCH',
    body: JSON.stringify(payload),
  });
}

export function getMentorReviews(internId) {
  return request(`/interns/${internId}/mentor-reviews`);
}

export function createMentorReview(internId, payload) {
  return request(`/interns/${internId}/mentor-reviews`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function draftMentorReview(internId) {
  return request(`/interns/${internId}/mentor-reviews/draft`, {
    method: 'POST',
    body: JSON.stringify({}),
  });
}

export function getHrReviews(internId) {
  return request(`/interns/${internId}/hr-reviews`);
}

export function createHrReview(internId, payload) {
  return request(`/interns/${internId}/hr-reviews`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function getTalentPool(status = '') {
  const query = status ? `?status=${encodeURIComponent(status)}` : '';
  return request(`/talent-pool${query}`);
}

export function getTalentPoolDetail(internId) {
  return request(`/interns/${internId}/talent-pool`);
}

export function applyTalentPoolDecision(internId, payload) {
  return request(`/interns/${internId}/talent-pool/decision`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function getCalibrations(internId) {
  return request(`/interns/${internId}/calibrations`);
}

export function createCalibration(internId, payload) {
  return request(`/interns/${internId}/calibrations`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function addCalibrationComment(sessionId, payload) {
  return request(`/calibrations/${sessionId}/comments`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function completeCalibration(sessionId, payload) {
  return request(`/calibrations/${sessionId}/complete`, {
    method: 'PATCH',
    body: JSON.stringify(payload),
  });
}
