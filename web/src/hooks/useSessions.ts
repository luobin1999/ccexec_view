import { useMemo } from 'react';
import { usePolling } from './usePolling';
import { api } from '../api/client';
import type { Session } from '../types';

export function useSessions(status?: string, limit = 50) {
  const { data, error, loading } = usePolling<Session[]>(
    () => api.getSessions(status, limit),
    5000
  );

  const sorted = useMemo(() => {
    if (!data) return [];
    return [...data].sort(
      (a, b) =>
        new Date(b.last_activity_at).getTime() -
        new Date(a.last_activity_at).getTime()
    );
  }, [data]);

  return { sessions: sorted, error, loading };
}
