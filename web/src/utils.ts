export function formatRelativeTime(dateStr: string): string {
  const date = new Date(dateStr);
  const now = new Date();
  const diffMs = now.getTime() - date.getTime();
  const diffSec = Math.floor(diffMs / 1000);
  const diffMin = Math.floor(diffSec / 60);
  const diffHour = Math.floor(diffMin / 60);
  const diffDay = Math.floor(diffHour / 24);

  if (diffSec < 60) return `${diffSec}s ago`;
  if (diffMin < 60) return `${diffMin}m ago`;
  if (diffHour < 24) return `${diffHour}h ago`;
  return `${diffDay}d ago`;
}

export function formatDuration(ms: number): string {
  if (ms < 1000) return `${Math.round(ms)}ms`;
  const sec = ms / 1000;
  if (sec < 60) return `${sec.toFixed(1)}s`;
  const min = Math.floor(sec / 60);
  const remainSec = Math.round(sec % 60);
  return `${min}m ${remainSec}s`;
}

export function formatTime(dateStr: string): string {
  const date = new Date(dateStr);
  return date.toLocaleTimeString('en-US', {
    hour12: false,
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  });
}

export function getStatusColor(status: string): string {
  switch (status) {
    case 'running':
      return 'bg-green-500';
    case 'idle':
      return 'bg-yellow-500';
    case 'completed':
      return 'bg-gray-500';
    case 'error':
      return 'bg-red-500';
    case 'success':
      return 'bg-green-500';
    case 'pending':
      return 'bg-yellow-500';
    case 'created':
      return 'bg-gray-500';
    case 'in_progress':
      return 'bg-blue-500';
    default:
      return 'bg-gray-500';
  }
}

export function getStatusTextColor(status: string): string {
  switch (status) {
    case 'running':
      return 'text-green-400';
    case 'idle':
      return 'text-yellow-400';
    case 'completed':
    case 'success':
      return 'text-gray-400';
    case 'error':
      return 'text-red-400';
    case 'in_progress':
      return 'text-blue-400';
    case 'created':
    case 'pending':
      return 'text-gray-400';
    default:
      return 'text-gray-400';
  }
}

export function truncate(str: string, maxLength: number): string {
  if (str.length <= maxLength) return str;
  return str.slice(0, maxLength - 3) + '...';
}

export function tryParseJson(str: string): unknown | null {
  try {
    return JSON.parse(str);
  } catch {
    return null;
  }
}
