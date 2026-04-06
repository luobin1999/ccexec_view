import { Link } from 'react-router-dom';
import { useSessions } from '../hooks/useSessions';
import { SessionCard } from '../components/SessionCard';

export function SessionsPage() {
  const { sessions, error, loading } = useSessions();

  return (
    <div className="min-h-screen bg-[#09090f]">
      <div className="max-w-5xl mx-auto px-6 py-8">
        {/* Header */}
        <div className="flex items-center justify-between mb-8">
          <div>
            <h1 className="text-2xl font-bold text-gray-100">
              Claude Execution View
            </h1>
            <p className="text-sm text-gray-500 mt-1">
              Monitor Claude Code sessions in real-time
            </p>
          </div>
          <div className="flex items-center gap-4">
            <div className="flex items-center gap-2">
              <span className="inline-block w-2 h-2 rounded-full bg-green-500 animate-pulse-dot" />
              <span className="text-xs text-gray-500">Auto-refresh</span>
            </div>
            <Link
              to="/setup"
              className="text-sm text-blue-400 hover:text-blue-300 transition-colors"
            >
              Setup
            </Link>
          </div>
        </div>

        {/* Loading skeleton */}
        {loading && (
          <div className="space-y-3">
            {Array.from({ length: 3 }).map((_, i) => (
              <div
                key={i}
                className="bg-[#111118] border border-[#1e1e2e] rounded-lg p-4 animate-pulse"
              >
                <div className="flex items-center gap-2">
                  <div className="w-2.5 h-2.5 rounded-full bg-[#1e1e2e]" />
                  <div className="h-4 w-48 bg-[#1e1e2e] rounded" />
                </div>
                <div className="mt-3 h-3 w-64 bg-[#1e1e2e] rounded" />
              </div>
            ))}
          </div>
        )}

        {/* Error state */}
        {error && (
          <div className="bg-red-500/10 border border-red-500/30 rounded-lg p-4 text-red-400 text-sm">
            Failed to load sessions: {error}
          </div>
        )}

        {/* Empty state */}
        {!loading && !error && sessions.length === 0 && (
          <div className="text-center py-16">
            <div className="text-4xl mb-4">🔍</div>
            <h2 className="text-lg text-gray-300 mb-2">No sessions detected</h2>
            <p className="text-sm text-gray-500 max-w-md mx-auto">
              No Claude Code sessions detected. Configure hooks to start
              monitoring.
            </p>
            <Link
              to="/setup"
              className="inline-block mt-6 px-4 py-2 bg-blue-600 hover:bg-blue-500 text-white text-sm rounded-lg transition-colors"
            >
              Configure Hooks
            </Link>
          </div>
        )}

        {/* Session list */}
        {!loading && !error && sessions.length > 0 && (
          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            {sessions.map((session) => (
              <SessionCard key={session.id} session={session} />
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
