import { useState } from 'react';
import { Link } from 'react-router-dom';
import { usePolling } from '../hooks/usePolling';
import { api } from '../api/client';

export function SetupPage() {
  const { data: config, error, loading } = usePolling(
    () => api.getSetupConfig(),
    10000
  );
  const [copied, setCopied] = useState(false);

  const configJson = config ? JSON.stringify(config, null, 2) : '';

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(configJson);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // Fallback for environments without clipboard API
      const textarea = document.createElement('textarea');
      textarea.value = configJson;
      document.body.appendChild(textarea);
      textarea.select();
      document.execCommand('copy');
      document.body.removeChild(textarea);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  };

  return (
    <div className="min-h-screen bg-[#09090f]">
      <div className="max-w-4xl mx-auto px-6 py-8">
        <Link
          to="/"
          className="text-sm text-blue-400 hover:text-blue-300 transition-colors inline-flex items-center gap-1"
        >
          <span>←</span>
          <span>Sessions</span>
        </Link>

        <h1 className="text-2xl font-bold text-gray-100 mt-4">
          Hook Configuration
        </h1>
        <p className="text-sm text-gray-500 mt-2">
          Add the following configuration to your{' '}
          <code className="bg-[#1a1a2a] px-1.5 py-0.5 rounded text-xs font-mono text-gray-300">
            ~/.claude/settings.json
          </code>{' '}
          to enable Claude Code session monitoring.
        </p>

        <div className="mt-6">
          <div className="flex items-center justify-between mb-2">
            <span className="text-sm text-gray-400">
              Configuration JSON
            </span>
            {config && (
              <button
                onClick={handleCopy}
                className={`text-xs px-3 py-1.5 rounded-lg transition-colors ${
                  copied
                    ? 'bg-green-500/20 text-green-400'
                    : 'bg-[#1a1a2a] text-gray-400 hover:text-gray-200 hover:bg-[#222236]'
                }`}
              >
                {copied ? 'Copied!' : 'Copy'}
              </button>
            )}
          </div>

          {loading && (
            <div className="bg-[#0a0a12] border border-[#1a1a2a] rounded-lg p-4 animate-pulse">
              <div className="h-4 w-3/4 bg-[#1a1a2a] rounded mb-2" />
              <div className="h-4 w-1/2 bg-[#1a1a2a] rounded" />
            </div>
          )}

          {error && (
            <div className="bg-red-500/10 border border-red-500/30 rounded-lg p-4 text-red-400 text-sm">
              Failed to load setup configuration: {error}
            </div>
          )}

          {config && (
            <pre className="bg-[#0a0a12] border border-[#1a1a2a] rounded-lg p-4 overflow-x-auto text-sm font-mono text-gray-300 leading-relaxed">
              {configJson}
            </pre>
          )}
        </div>

        <div className="mt-8 bg-[#111118] border border-[#1e1e2e] rounded-lg p-6">
          <h2 className="text-lg font-medium text-gray-200 mb-3">
            Installation Steps
          </h2>
          <ol className="space-y-3 text-sm text-gray-400 list-decimal list-inside">
            <li>
              Copy the JSON configuration above using the "Copy" button.
            </li>
            <li>
              Open your Claude settings file:{' '}
              <code className="bg-[#1a1a2a] px-1.5 py-0.5 rounded text-xs font-mono text-gray-300">
                ~/.claude/settings.json
              </code>
            </li>
            <li>
              Merge the hooks configuration into the settings file. If the file
              already has a <code className="text-xs font-mono text-gray-300">hooks</code> key,
              merge the hook definitions under it.
            </li>
            <li>
              Restart Claude Code or start a new session for the hooks to take effect.
            </li>
            <li>
              Return to the{' '}
              <Link
                to="/"
                className="text-blue-400 hover:text-blue-300 transition-colors"
              >
                main page
              </Link>{' '}
              to see your monitored sessions.
            </li>
          </ol>
        </div>

        <div className="mt-6 bg-yellow-500/5 border border-yellow-500/20 rounded-lg p-4">
          <h3 className="text-sm font-medium text-yellow-300 mb-1">
            Note
          </h3>
          <p className="text-xs text-gray-500 leading-relaxed">
            The hooks send session metadata to the local server at the configured
            endpoint. Ensure the Claude Execution View backend is running before
            starting Claude Code sessions.
          </p>
        </div>
      </div>
    </div>
  );
}
