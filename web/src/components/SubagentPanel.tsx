import type { Subagent } from '../types';
import { formatDuration, truncate } from '../utils';

interface SubagentPanelProps {
  subagents: Subagent[];
  onSelectSubagent: (subagentId: string | undefined) => void;
  selectedSubagentId?: string;
}

export function SubagentPanel({
  subagents,
  onSelectSubagent,
  selectedSubagentId,
}: SubagentPanelProps) {
  if (subagents.length === 0) {
    return (
      <div className="text-gray-500 text-sm py-8 text-center">
        No subagents in this session.
      </div>
    );
  }

  return (
    <div>
      {selectedSubagentId && (
        <div className="mb-4 flex items-center gap-2">
          <span className="text-xs text-gray-500">Filtered by subagent:</span>
          <button
            onClick={() => onSelectSubagent(undefined)}
            className="text-xs text-blue-400 hover:text-blue-300 transition-colors"
          >
            Clear filter
          </button>
        </div>
      )}

      <div className="space-y-3">
        {subagents.map((sa) => {
          const isRunning = sa.status === 'running';
          const isSelected = selectedSubagentId === sa.id;
          const durationMs = sa.ended_at
            ? new Date(sa.ended_at).getTime() -
              new Date(sa.started_at).getTime()
            : Date.now() - new Date(sa.started_at).getTime();

          return (
            <div
              key={sa.id}
              onClick={() =>
                onSelectSubagent(isSelected ? undefined : sa.id)
              }
              className={`bg-[#111118] border rounded-lg p-4 cursor-pointer transition-colors ${
                isSelected
                  ? 'border-blue-500'
                  : 'border-[#1e1e2e] hover:border-blue-500/50'
              }`}
            >
              <div className="flex items-center justify-between gap-3">
                <div className="flex items-center gap-2 min-w-0">
                  <span className="text-lg">{isRunning ? '🤖' : '📦'}</span>
                  <span className="inline-block px-2 py-0.5 rounded text-xs font-medium bg-blue-500/20 text-blue-300">
                    {sa.type}
                  </span>
                  <span
                    className={`inline-block px-2 py-0.5 rounded text-xs font-medium ${
                      isRunning
                        ? 'bg-green-500/20 text-green-400'
                        : 'bg-gray-500/20 text-gray-400'
                    }`}
                  >
                    {sa.status}
                    {isRunning && (
                      <span className="inline-block w-1.5 h-1.5 rounded-full bg-green-500 ml-1.5 animate-pulse-dot" />
                    )}
                  </span>
                </div>
                <span className="text-xs text-gray-500 whitespace-nowrap">
                  {formatDuration(durationMs)}
                </span>
              </div>

              <div className="mt-2 text-xs text-gray-400">
                {sa.tool_call_count} tool calls
              </div>

              {sa.result_summary && (
                <div className="mt-2 text-xs text-gray-500 leading-relaxed">
                  {truncate(sa.result_summary, 200)}
                </div>
              )}

              {sa.prompt && (
                <div className="mt-2 text-xs text-gray-600 leading-relaxed line-clamp-2 font-mono">
                  {truncate(sa.prompt, 150)}
                </div>
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
}
