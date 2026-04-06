import { useState } from 'react';
import type { TimelineEvent } from '../types';
import { formatTime, formatDuration } from '../utils';
import { JsonViewer } from './JsonViewer';

interface TimelineProps {
  events: TimelineEvent[];
  subagentFilter?: string;
}

export function Timeline({ events, subagentFilter }: TimelineProps) {
  const [expandedIds, setExpandedIds] = useState<Set<string>>(new Set());

  const toggleExpanded = (id: string) => {
    setExpandedIds((prev) => {
      const next = new Set(prev);
      if (next.has(id)) {
        next.delete(id);
      } else {
        next.add(id);
      }
      return next;
    });
  };

  const openSubagents = new Set<string>();

  const filteredEvents = subagentFilter
    ? events.filter((event) => {
        if (event.type === 'tool_call' && event.tool_call) {
          return event.tool_call.subagent_id === subagentFilter;
        }
        if (event.type === 'message' && event.message) {
          return event.message.subagent_id === subagentFilter || !event.message.subagent_id;
        }
        if (
          (event.type === 'subagent_start' || event.type === 'subagent_stop') &&
          event.subagent
        ) {
          return event.subagent.id === subagentFilter;
        }
        if (event.type === 'notification') {
          return true;
        }
        return false;
      })
    : events;

  // Track open subagent blocks
  for (const event of filteredEvents) {
    if (event.type === 'subagent_start' && event.subagent) {
      openSubagents.add(event.subagent.id);
    }
    if (event.type === 'subagent_stop' && event.subagent) {
      openSubagents.delete(event.subagent.id);
    }
  }

  const getEventId = (event: TimelineEvent, index: number): string => {
    if (event.tool_call) return `tc-${event.tool_call.id}`;
    if (event.message) return `msg-${event.message.id}`;
    if (event.subagent) return `sub-${event.subagent.id}-${event.type}`;
    if (event.notification) return `notif-${event.notification.id}`;
    return `evt-${index}`;
  };

  const getSubagentDepth = (event: TimelineEvent): number => {
    let depth = 0;
    for (const e of filteredEvents) {
      if (e === event) break;
      if (e.type === 'subagent_start' && e.subagent) {
        depth++;
      }
      if (e.type === 'subagent_stop' && e.subagent) {
        depth--;
      }
    }
    return Math.max(0, depth);
  };

  if (filteredEvents.length === 0) {
    return (
      <div className="text-gray-500 text-sm py-8 text-center">
        No timeline events to display.
      </div>
    );
  }

  return (
    <div className="bg-[#0a0a0f] rounded-lg border border-[#1a1a2a]">
      <div className="divide-y divide-[#1a1a2a]">
        {filteredEvents.map((event, index) => {
          const eventId = getEventId(event, index);
          const isExpanded = expandedIds.has(eventId);
          const depth = getSubagentDepth(event);

          // Subagent start/stop events
          if (
            (event.type === 'subagent_start' || event.type === 'subagent_stop') &&
            event.subagent
          ) {
            const isOpening = event.type === 'subagent_start';
            return (
              <div
                key={eventId}
                className={`px-4 py-2.5 ${isOpening ? 'border-l-2 border-blue-500 bg-blue-500/5' : 'border-l-2 border-blue-500/30'}`}
                style={{ paddingLeft: `${16 + depth * 24}px` }}
              >
                <div className="flex items-center gap-2">
                  <span className="text-xs font-mono text-gray-500">
                    {formatTime(event.timestamp)}
                  </span>
                  <span className="text-sm">{isOpening ? '🤖' : '🤖'}</span>
                  <span className="text-sm text-blue-300">
                    {event.subagent.type}
                  </span>
                  <span className="text-xs text-gray-500">
                    {isOpening ? 'started' : 'completed'}
                  </span>
                  {!isOpening && event.subagent.result_summary && (
                    <span className="text-xs text-gray-400 truncate ml-2">
                      {event.subagent.result_summary}
                    </span>
                  )}
                </div>
              </div>
            );
          }

          // Tool call events
          if (event.type === 'tool_call' && event.tool_call) {
            const tc = event.tool_call;
            const isSuccess = tc.status === 'success';
            return (
              <div
                key={eventId}
                className="px-4 py-2.5 cursor-pointer hover:bg-[#0f0f1a] transition-colors"
                style={{ paddingLeft: `${16 + depth * 24}px` }}
                onClick={() => toggleExpanded(eventId)}
              >
                <div className="flex items-center gap-2">
                  <span className="text-xs font-mono text-gray-500">
                    {formatTime(event.timestamp)}
                  </span>
                  <span className="text-sm">🔧</span>
                  <span className="text-sm text-blue-400 font-mono">
                    {tc.tool_name}
                  </span>
                  <span
                    className={`text-xs ${isSuccess ? 'text-green-400' : 'text-red-400'}`}
                  >
                    {isSuccess ? '✓' : '✗'}
                  </span>
                  <span className="text-xs text-gray-500">
                    {formatDuration(tc.duration_ms)}
                  </span>
                  <span className="text-xs text-gray-600 ml-auto">
                    {isExpanded ? '▾' : '▸'}
                  </span>
                </div>
                {isExpanded && (
                  <div className="mt-2 space-y-2">
                    <div>
                      <div className="text-xs text-gray-500 mb-1">Input:</div>
                      <JsonViewer content={tc.tool_input} maxHeight="max-h-40" />
                    </div>
                    <div>
                      <div className="text-xs text-gray-500 mb-1">Output:</div>
                      <JsonViewer content={tc.tool_output} maxHeight="max-h-40" />
                    </div>
                  </div>
                )}
              </div>
            );
          }

          // Message events
          if (event.type === 'message' && event.message) {
            const msg = event.message;
            const isUser = msg.role === 'user';
            return (
              <div
                key={eventId}
                className="px-4 py-2.5"
                style={{ paddingLeft: `${16 + depth * 24}px` }}
              >
                <div className="flex items-center gap-2">
                  <span className="text-xs font-mono text-gray-500">
                    {formatTime(event.timestamp)}
                  </span>
                  <span className="text-sm">💬</span>
                  <span
                    className={`text-xs font-medium ${isUser ? 'text-purple-400' : 'text-cyan-400'}`}
                  >
                    {isUser ? 'User' : 'Assistant'}
                  </span>
                </div>
                <div className="mt-1 text-sm text-gray-300 leading-relaxed line-clamp-3">
                  {msg.content}
                </div>
              </div>
            );
          }

          // Notification events
          if (event.type === 'notification' && event.notification) {
            const notif = event.notification;
            return (
              <div
                key={eventId}
                className="px-4 py-2.5 bg-yellow-500/5"
                style={{ paddingLeft: `${16 + depth * 24}px` }}
              >
                <div className="flex items-center gap-2">
                  <span className="text-xs font-mono text-gray-500">
                    {formatTime(event.timestamp)}
                  </span>
                  <span className="text-sm">🔔</span>
                  <span className="text-sm text-yellow-300 font-medium">
                    {notif.title}
                  </span>
                </div>
                {notif.message && (
                  <div className="mt-1 text-xs text-gray-400">{notif.message}</div>
                )}
              </div>
            );
          }

          return null;
        })}
      </div>
    </div>
  );
}
