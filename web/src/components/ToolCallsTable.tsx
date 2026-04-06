import { useState, useMemo } from 'react';
import type { ToolCall } from '../types';
import { formatTime, formatDuration } from '../utils';
import { JsonViewer } from './JsonViewer';

interface ToolCallsTableProps {
  toolCalls: ToolCall[];
  subagents?: { id: string; type: string }[];
}

export function ToolCallsTable({ toolCalls, subagents }: ToolCallsTableProps) {
  const [toolNameFilter, setToolNameFilter] = useState('');
  const [statusFilter, setStatusFilter] = useState<string>('all');
  const [expandedId, setExpandedId] = useState<string | null>(null);

  const subagentMap = useMemo(() => {
    const map = new Map<string, string>();
    for (const sa of subagents ?? []) {
      map.set(sa.id, sa.type);
    }
    return map;
  }, [subagents]);

  const filtered = useMemo(() => {
    return toolCalls.filter((tc) => {
      if (
        toolNameFilter &&
        !tc.tool_name.toLowerCase().includes(toolNameFilter.toLowerCase())
      ) {
        return false;
      }
      if (statusFilter !== 'all' && tc.status !== statusFilter) {
        return false;
      }
      return true;
    });
  }, [toolCalls, toolNameFilter, statusFilter]);

  if (toolCalls.length === 0) {
    return (
      <div className="text-gray-500 text-sm py-8 text-center">
        No tool calls recorded.
      </div>
    );
  }

  return (
    <div>
      <div className="flex flex-wrap items-center gap-3 mb-4">
        <input
          type="text"
          placeholder="Filter by tool name..."
          value={toolNameFilter}
          onChange={(e) => setToolNameFilter(e.target.value)}
          className="bg-[#111118] border border-[#1e1e2e] rounded-lg px-3 py-2 text-sm text-gray-200 placeholder-gray-600 focus:border-blue-500 focus:outline-none transition-colors"
        />
        <select
          value={statusFilter}
          onChange={(e) => setStatusFilter(e.target.value)}
          className="bg-[#111118] border border-[#1e1e2e] rounded-lg px-3 py-2 text-sm text-gray-200 focus:border-blue-500 focus:outline-none transition-colors"
        >
          <option value="all">All Status</option>
          <option value="success">Success</option>
          <option value="error">Error</option>
          <option value="pending">Pending</option>
        </select>
        <span className="text-xs text-gray-500">
          {filtered.length} of {toolCalls.length} calls
        </span>
      </div>

      <div className="bg-[#0a0a0f] rounded-lg border border-[#1a1a2a] overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b border-[#1a1a2a]">
              <th className="text-left text-xs font-medium text-gray-500 uppercase tracking-wider px-4 py-3">
                Time
              </th>
              <th className="text-left text-xs font-medium text-gray-500 uppercase tracking-wider px-4 py-3">
                Tool Name
              </th>
              <th className="text-left text-xs font-medium text-gray-500 uppercase tracking-wider px-4 py-3">
                Status
              </th>
              <th className="text-left text-xs font-medium text-gray-500 uppercase tracking-wider px-4 py-3">
                Duration
              </th>
              <th className="text-left text-xs font-medium text-gray-500 uppercase tracking-wider px-4 py-3">
                Subagent
              </th>
            </tr>
          </thead>
          <tbody>
            {filtered.map((tc, i) => {
              const isExpanded = expandedId === tc.id;
              const isSuccess = tc.status === 'success';
              return (
                <tr
                  key={tc.id}
                  onClick={() => setExpandedId(isExpanded ? null : tc.id)}
                  className={`cursor-pointer transition-colors hover:bg-[#0f0f1a] ${i % 2 === 0 ? 'bg-[#0a0a0f]' : 'bg-[#0c0c14]'}`}
                >
                  <td className="px-4 py-2.5 font-mono text-xs text-gray-500 whitespace-nowrap">
                    {formatTime(tc.started_at)}
                  </td>
                  <td className="px-4 py-2.5 font-mono text-blue-400">
                    {tc.tool_name}
                  </td>
                  <td className="px-4 py-2.5">
                    <span
                      className={`inline-flex items-center gap-1 text-xs ${isSuccess ? 'text-green-400' : 'text-red-400'}`}
                    >
                      {isSuccess ? '✓ success' : '✗ error'}
                    </span>
                  </td>
                  <td className="px-4 py-2.5 font-mono text-xs text-gray-400">
                    {formatDuration(tc.duration_ms)}
                  </td>
                  <td className="px-4 py-2.5 text-xs text-gray-500">
                    {subagentMap.get(tc.subagent_id) || tc.subagent_id || '-'}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>

      {expandedId && (
        <div className="mt-4 space-y-3">
          {(() => {
            const tc = filtered.find((t) => t.id === expandedId);
            if (!tc) return null;
            return (
              <div className="bg-[#111118] rounded-lg border border-[#1e1e2e] p-4">
                <h3 className="text-sm font-medium text-gray-300 mb-3">
                  {tc.tool_name} - Details
                </h3>
                <div className="space-y-3">
                  <div>
                    <div className="text-xs text-gray-500 mb-1">Input:</div>
                    <JsonViewer content={tc.tool_input} maxHeight="max-h-48" />
                  </div>
                  <div>
                    <div className="text-xs text-gray-500 mb-1">Output:</div>
                    <JsonViewer content={tc.tool_output} maxHeight="max-h-48" />
                  </div>
                </div>
              </div>
            );
          })()}
        </div>
      )}
    </div>
  );
}
