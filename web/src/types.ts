export interface Session {
  id: string;
  project_path: string;
  started_at: string;
  ended_at: string;
  last_activity_at: string;
  status: 'running' | 'idle' | 'completed' | 'error';
  model: string;
}

export interface Subagent {
  id: string;
  session_id: string;
  type: string;
  prompt: string;
  started_at: string;
  ended_at: string;
  status: string;
  result_summary: string;
  tool_call_count: number;
}

export interface ToolCall {
  id: string;
  session_id: string;
  subagent_id: string;
  tool_name: string;
  tool_input: string;
  tool_output: string;
  status: string;
  started_at: string;
  ended_at: string;
  duration_ms: number;
}

export interface Message {
  id: string;
  session_id: string;
  subagent_id: string;
  role: 'user' | 'assistant';
  content: string;
  created_at: string;
}

export interface Task {
  id: string;
  session_id: string;
  subagent_id: string;
  subject: string;
  status: 'created' | 'in_progress' | 'completed';
  created_at: string;
  completed_at: string;
}

export interface Notification {
  id: string;
  session_id: string;
  type: string;
  title: string;
  message: string;
  created_at: string;
}

export interface SessionDetail {
  session: Session;
  subagents: Subagent[];
  messages: Message[];
  tasks: Task[];
  tool_call_count: number;
  active_subagent_count: number;
}

export interface TimelineEvent {
  type: 'tool_call' | 'message' | 'subagent_start' | 'subagent_stop' | 'notification';
  tool_call?: ToolCall;
  message?: Message;
  subagent?: Subagent;
  notification?: Notification;
  timestamp: string;
}
