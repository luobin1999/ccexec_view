import { useState, useEffect, useMemo } from 'react';
import { useParams, Link } from 'react-router-dom';
import { useSessionDetail } from '../hooks/useSessionDetail';
import { api } from '../api/client';
import { Timeline } from '../components/Timeline';
import { ToolCallsTable } from '../components/ToolCallsTable';
import { SubagentPanel } from '../components/SubagentPanel';
import { TaskList } from '../components/TaskList';
import { formatRelativeTime, formatTime, getStatusColor } from '../utils';
import type { ToolCall, TimelineEvent } from '../types';

type TabId = 'timeline' | 'subagents' | 'tool_calls' | 'tasks';

export function SessionDetailPage() {
  const { id } = useParams<{ id: string }>();
  const { detail, error, loading } = useSessionDetail(id || '');
  const [activeTab, setActiveTab] = useState<TabId>('timeline');
  const [selectedSubagentId, setSelectedSubagentId] = useState<string | undefined>();
  const [timelineEvents, setTimelineEvents] = useState<TimelineEvent[]>([]);
  const [toolCalls, setToolCalls] = useState<ToolCall[]>([]);

  useEffect(() => {
    if (!id) return;
    api.getTimeline(id).then(setTimelineEvents).catch(() => {});
    api.getToolCalls(id).then(setToolCalls).catch(() => {});
  }, [id]);

  const subagentList = useMemo(() => {
    if (!detail) return [];
    return detail.subagents.map((sa) => ({
      id: sa.id,
      type: sa.type,
    }));
  }, [detail]);

  const handleSelectSubagent = (saId: string | undefined) => {
    setSelectedSubagentId(saId);
    if (saId) {
      setActiveTab('timeline');
    }
  };

  if (loading) {
    return (
      <div className="min-h-screen bg-[#09090f] flex items-center justify-center">
        <div className="text-gray-500">Loading session...</div>
      </div>
    );
  }

  if (error || !detail) {
    return (
      <div className="min-h-screen bg-[#09090f]">
        <div className="max-w-5xl mx-auto px-6 py-8">
          <Link
            to="/"
            className="text-sm text-blue-400 hover:text-blue-300 transition-colors"
          >
            ← Back to Sessions
          </Link>
          <div className="mt-8 text-red-400 text-sm">
            {error || 'Session not found'}
          </div>
        </div>
      </div>
    );
  }

  const session = detail.session;
  const tabs: { id: TabId; label: string; count: number }[] = [
    { id: 'timeline', label: 'Timeline', count: timelineEvents.length },
    { id: 'subagents', label: 'Subagents', count: detail.subagents.length },
    { id: 'tool_calls', label: 'Tool Calls', count: detail.tool_call_count },
    { id: 'tasks', label: 'Tasks', count: detail.tasks.length },
  ];

  return (
    <div className="min-h-screen bg-[#09090f]">
      <div className="max-w-6xl mx-auto px-6 py-8">
        {/* Back link */}
        <Link
          to="/"
          className="text-sm text-blue-400 hover:text-blue-300 transition-colors inline-flex items-center gap-1"
        >
          <span>←</span>
          <span>Sessions</span>
        </Link>

        {/* Session header */}
        <div className="mt-4 border-b border-[#1e1e2e] pb-6">
          <div className="flex items-start justify-between gap-4">
            <div>
              <div className="flex items-center gap-3">
                <span
                  className={`inline-block w-3 h-3 rounded-full ${getStatusColor(session.status)} ${session.status === 'running' ? 'animate-pulse-dot' : ''}`}
                />
                <h1 className="text-xl font-bold text-gray-100">
                  {session.project_path.split('/').pop() || session.project_path}
                </h1>
              </div>
              <p className="text-sm text-gray-500 font-mono mt-1">
                {session.project_path}
              </p>
            </div>
            <span
              className={`inline-block px-2.5 py-1 rounded text-xs font-medium capitalize ${getStatusColor(session.status)} text-white`}
            >
              {session.status}
            </span>
          </div>

          <div className="mt-4 flex flex-wrap items-center gap-6 text-sm text-gray-400">
            <span>Started: {formatRelativeTime(session.started_at)}</span>
            <span className="text-gray-600">|</span>
            <span>{formatTime(session.started_at)}</span>
            <span className="text-gray-600">|</span>
            <span>{session.model}</span>
          </div>

          <div className="mt-3 flex items-center gap-4 text-sm">
            <div className="flex items-center gap-1.5 text-gray-400">
              <span className="text-blue-400 font-medium">
                {detail.tool_call_count}
              </span>
              <span>tool calls</span>
            </div>
            <div className="flex items-center gap-1.5 text-gray-400">
              <span className="text-green-400 font-medium">
                {detail.active_subagent_count}
              </span>
              <span>active subagents</span>
            </div>
          </div>
        </div>

        {/* Tabs */}
        <div className="mt-6 flex items-center gap-1 border-b border-[#1e1e2e]">
          {tabs.map((tab) => (
            <button
              key={tab.id}
              onClick={() => setActiveTab(tab.id)}
              className={`px-4 py-2.5 text-sm font-medium transition-colors relative ${
                activeTab === tab.id
                  ? 'text-blue-400'
                  : 'text-gray-500 hover:text-gray-300'
              }`}
            >
              {tab.label}
              <span className="ml-1.5 text-xs text-gray-600">
                {tab.count}
              </span>
              {activeTab === tab.id && (
                <span className="absolute bottom-0 left-0 right-0 h-0.5 bg-blue-500" />
              )}
            </button>
          ))}
        </div>

        {/* Tab content */}
        <div className="mt-6">
          {activeTab === 'timeline' && (
            <Timeline
              events={timelineEvents}
              subagentFilter={selectedSubagentId}
            />
          )}
          {activeTab === 'subagents' && (
            <SubagentPanel
              subagents={detail.subagents}
              onSelectSubagent={handleSelectSubagent}
              selectedSubagentId={selectedSubagentId}
            />
          )}
          {activeTab === 'tool_calls' && (
            <ToolCallsTable toolCalls={toolCalls} subagents={subagentList} />
          )}
          {activeTab === 'tasks' && <TaskList tasks={detail.tasks} />}
        </div>
      </div>
    </div>
  );
}
