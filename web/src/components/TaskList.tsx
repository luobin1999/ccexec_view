import type { Task } from '../types';
import { formatRelativeTime } from '../utils';

interface TaskListProps {
  tasks: Task[];
}

export function TaskList({ tasks }: TaskListProps) {
  const total = tasks.length;
  const completed = tasks.filter((t) => t.status === 'completed').length;
  const inProgress = tasks.filter((t) => t.status === 'in_progress').length;
  const progressPct = total > 0 ? (completed / total) * 100 : 0;

  const statusBadge = (status: string) => {
    switch (status) {
      case 'completed':
        return 'bg-green-500/20 text-green-400';
      case 'in_progress':
        return 'bg-blue-500/20 text-blue-400';
      default:
        return 'bg-gray-500/20 text-gray-400';
    }
  };

  if (tasks.length === 0) {
    return (
      <div className="text-gray-500 text-sm py-8 text-center">
        No tasks recorded for this session.
      </div>
    );
  }

  return (
    <div>
      <div className="mb-4">
        <div className="flex items-center justify-between mb-2">
          <span className="text-sm text-gray-400">Task Progress</span>
          <span className="text-xs text-gray-500">
            {completed}/{total} completed
            {inProgress > 0 && ` · ${inProgress} in progress`}
          </span>
        </div>
        <div className="w-full h-2 bg-[#1a1a2a] rounded-full overflow-hidden">
          <div
            className="h-full bg-blue-500 rounded-full transition-all duration-500"
            style={{ width: `${progressPct}%` }}
          />
        </div>
      </div>

      <div className="space-y-2">
        {tasks.map((task) => (
          <div
            key={task.id}
            className="bg-[#111118] border border-[#1e1e2e] rounded-lg px-4 py-3 flex items-start gap-3"
          >
            <span
              className={`inline-block px-2 py-0.5 rounded text-xs font-medium flex-shrink-0 mt-0.5 ${statusBadge(task.status)}`}
            >
              {task.status === 'in_progress' ? 'in progress' : task.status}
            </span>
            <div className="min-w-0 flex-1">
              <div className="text-sm text-gray-200 leading-relaxed">
                {task.subject}
              </div>
              <div className="text-xs text-gray-600 mt-1">
                {formatRelativeTime(task.created_at)}
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
