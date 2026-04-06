import { useNavigate } from 'react-router-dom';
import type { Session } from '../types';
import { formatRelativeTime, formatDuration, getStatusColor } from '../utils';

interface SessionCardProps {
  session: Session;
}

export function SessionCard({ session }: SessionCardProps) {
  const navigate = useNavigate();
  const statusColor = getStatusColor(session.status);
  const isRunning = session.status === 'running';

  const durationMs = session.ended_at
    ? new Date(session.ended_at).getTime() -
      new Date(session.started_at).getTime()
    : Date.now() - new Date(session.started_at).getTime();

  const projectName = session.project_path.split('/').pop() || session.project_path;

  return (
    <div
      onClick={() => navigate(`/session/${session.id}`)}
      className="bg-[#111118] border border-[#1e1e2e] rounded-lg p-4 hover:border-blue-500 transition-colors cursor-pointer"
    >
      <div className="flex items-start justify-between gap-3">
        <div className="flex items-center gap-2 min-w-0 flex-1">
          <span
            className={`inline-block w-2.5 h-2.5 rounded-full flex-shrink-0 ${statusColor} ${isRunning ? 'animate-pulse-dot' : ''}`}
          />
          <span className="font-semibold text-gray-100 truncate block">
            {projectName}
          </span>
        </div>
        <span className="text-xs text-gray-500 whitespace-nowrap flex-shrink-0">
          {formatRelativeTime(session.last_activity_at)}
        </span>
      </div>

      <div className="mt-1.5 text-xs text-gray-500 truncate font-mono">
        {session.project_path}
      </div>

      <div className="mt-3 flex items-center gap-4 text-xs text-gray-400">
        <span>{formatDuration(durationMs)}</span>
        <span>{session.model}</span>
      </div>

      <div className="mt-2 flex items-center gap-2">
        <span
          className={`inline-block px-2 py-0.5 rounded text-xs font-medium ${getStatusColor(session.status)} text-white`}
        >
          {session.status}
        </span>
      </div>
    </div>
  );
}
