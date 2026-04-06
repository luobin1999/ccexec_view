import { useCallback, useRef } from 'react';
import { usePolling } from './usePolling';
import { api } from '../api/client';
import type { SessionDetail } from '../types';

export function useSessionDetail(sessionId: string) {
  const detailRef = useRef<SessionDetail | null>(null);

  const { data, error, loading } = usePolling<SessionDetail>(
    () => api.getSessionDetail(sessionId),
    3000,
    !!sessionId
  );

  if (data) {
    detailRef.current = data;
  }

  const refetch = useCallback(() => {
    api.getSessionDetail(sessionId).then((d) => {
      detailRef.current = d;
    });
  }, [sessionId]);

  return {
    detail: detailRef.current,
    error,
    loading,
    refetch,
  };
}
