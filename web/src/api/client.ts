import type {
  Session,
  SessionDetail,
  Subagent,
  ToolCall,
  Message,
  Task,
  TimelineEvent,
} from '../types';

const BASE_URL = '/api';

async function fetchAPI<T>(path: string): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`);
  if (!res.ok) throw new Error(`API error: ${res.status}`);
  return res.json();
}

export const api = {
  getSessions: (status?: string, limit = 50) => {
    const params = new URLSearchParams();
    if (status) params.set('status', status);
    params.set('limit', String(limit));
    return fetchAPI<Session[]>(`/sessions?${params}`);
  },

  getSessionDetail: (id: string) =>
    fetchAPI<SessionDetail>(`/sessions/${id}`),

  getToolCalls: (
    sessionId: string,
    opts?: {
      subagent_id?: string;
      tool_name?: string;
      limit?: number;
      offset?: number;
    }
  ) => {
    const params = new URLSearchParams();
    if (opts?.subagent_id) params.set('subagent_id', opts.subagent_id);
    if (opts?.tool_name) params.set('tool_name', opts.tool_name);
    params.set('limit', String(opts?.limit || 100));
    params.set('offset', String(opts?.offset || 0));
    return fetchAPI<ToolCall[]>(`/sessions/${sessionId}/tool-calls?${params}`);
  },

  getSubagents: (sessionId: string) =>
    fetchAPI<Subagent[]>(`/sessions/${sessionId}/subagents`),

  getTimeline: (sessionId: string, limit = 200, offset = 0) => {
    const params = new URLSearchParams({
      limit: String(limit),
      offset: String(offset),
    });
    return fetchAPI<TimelineEvent[]>(
      `/sessions/${sessionId}/timeline?${params}`
    );
  },

  getMessages: (sessionId: string) =>
    fetchAPI<Message[]>(`/sessions/${sessionId}/messages`),

  getTasks: (sessionId: string) =>
    fetchAPI<Task[]>(`/sessions/${sessionId}/tasks`),

  getHealth: () => fetchAPI<{ status: string }>('/health'),

  getSetupConfig: () => fetchAPI<Record<string, unknown>>('/setup'),
};
