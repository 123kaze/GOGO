const API_BASE = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api';
const TIMEOUT_MS = 1200;

async function request(path, options = {}) {
  const controller = new AbortController();
  const timeout = window.setTimeout(() => controller.abort(), TIMEOUT_MS);

  try {
    const response = await fetch(`${API_BASE}${path}`, {
      ...options,
      signal: controller.signal,
      headers: {
        'Content-Type': 'application/json',
        ...(options.headers || {}),
      },
    });
    if (!response.ok) {
      throw new Error(`API ${response.status}: ${path}`);
    }
    return response.json();
  } finally {
    window.clearTimeout(timeout);
  }
}

export function getInterns() {
  return request('/interns');
}

export function getHrDashboard() {
  return request('/dashboard/hr');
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
