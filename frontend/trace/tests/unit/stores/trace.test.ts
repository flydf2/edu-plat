import { describe, it, expect, beforeEach, vi } from 'vitest';
import { setActivePinia, createPinia } from 'pinia';
import { useTraceStore } from '@/stores/trace';
import type { QueryTraceRequest, Trace, Span } from '@/types';

// Mock API
vi.mock('@/api/trace', () => ({
  traceApi: {
    listTraces: vi.fn(),
    getTraceDetail: vi.fn(),
    getTrace: vi.fn(),
    getSpansByTrace: vi.fn()
  },
  queryApi: {
    listTraces: vi.fn(),
    getTraceDetail: vi.fn(),
    getTrace: vi.fn(),
    getSpansByTrace: vi.fn()
  }
}));

// Mock utils
vi.mock('@/utils/format', () => ({
  formatTraceList: vi.fn((traces) => traces.map(trace => ({
    ...trace,
    displayStartTime: new Date(trace.startTime).toLocaleString(),
    displayDuration: `${trace.duration}ms`,
    statusColor: '#67C23A',
    serviceColor: '#409EFF'
  })))
}));

describe('Trace Store', () => {
  beforeEach(() => {
    setActivePinia(createPinia());
  });

  describe('State Management', () => {
    it('should initialize with default state', () => {
      const store = useTraceStore();
      
      expect(store.loading).toBe(false);
      expect(store.traceList).toEqual([]);
      expect(store.currentTrace).toBeNull();
      expect(store.traceDetail).toBeNull();
      expect(store.total).toBe(0);
      expect(store.page).toBe(1);
      expect(store.pageSize).toBe(20);
    });

    it('should set query parameters', () => {
      const store = useTraceStore();
      const params: Partial<QueryTraceRequest> = {
        serviceName: 'test-service',
        status: 'success'
      };
      
      store.setQueryParams(params);
      
      expect(store.queryParams.serviceName).toBe('test-service');
      expect(store.queryParams.status).toBe('success');
    });

    it('should set time range', () => {
      const store = useTraceStore();
      const startTime = Date.now() - 3600000; // 1 hour ago
      const endTime = Date.now();
      
      store.setTimeRange(startTime, endTime);
      
      expect(store.queryParams.startTimeFrom).toBe(startTime);
      expect(store.queryParams.startTimeTo).toBe(endTime);
    });

    it('should set service filter', () => {
      const store = useTraceStore();
      
      store.setServiceFilter('user-service');
      expect(store.queryParams.serviceName).toBe('user-service');
      
      store.setServiceFilter(undefined);
      expect(store.queryParams.serviceName).toBeUndefined();
    });

    it('should set status filter', () => {
      const store = useTraceStore();
      
      store.setStatusFilter('error');
      expect(store.queryParams.status).toBe('error');
      
      store.setStatusFilter(undefined);
      expect(store.queryParams.status).toBeUndefined();
    });

    it('should set page and page size', () => {
      const store = useTraceStore();
      
      store.setPage(3);
      expect(store.page).toBe(3);
      expect(store.queryParams.page).toBe(3);
      
      store.setPageSize(50);
      expect(store.pageSize).toBe(50);
      expect(store.queryParams.pageSize).toBe(50);
      expect(store.page).toBe(1); // Should reset to first page
    });

    it('should reset query', () => {
      const store = useTraceStore();
      
      // Set some custom values
      store.setQueryParams({
        serviceName: 'test-service',
        status: 'error',
        page: 5,
        pageSize: 100
      });
      
      store.resetQuery();
      
      expect(store.queryParams.serviceName).toBeUndefined();
      expect(store.queryParams.status).toBeUndefined();
      expect(store.queryParams.page).toBe(1);
      expect(store.queryParams.pageSize).toBe(20);
      expect(store.page).toBe(1);
      expect(store.pageSize).toBe(20);
    });
  });

  describe('Computed Properties', () => {
    it('should compute hasData correctly', () => {
      const store = useTraceStore();
      
      expect(store.hasData).toBe(false);
      
      store.traceList = [{ traceId: '1' } as any];
      expect(store.hasData).toBe(true);
    });

    it('should compute isEmpty correctly', () => {
      const store = useTraceStore();
      
      expect(store.isEmpty).toBe(true);
      
      store.loading = true;
      expect(store.isEmpty).toBe(false);
      
      store.loading = false;
      store.traceList = [{ traceId: '1' } as any];
      expect(store.isEmpty).toBe(false);
    });

    it('should compute totalPages correctly', () => {
      const store = useTraceStore();
      
      expect(store.totalPages).toBe(0);
      
      store.total = 100;
      store.pageSize = 20;
      expect(store.totalPages).toBe(5);
      
      store.total = 95;
      expect(store.totalPages).toBe(5); // Should round up
    });
  });

  describe('API Operations', () => {
    it('should fetch trace list successfully', async () => {
      const store = useTraceStore();
      const mockResponse = {
        traces: [{ traceId: '1', serviceName: 'test' }],
        total: 1,
        page: 1,
        pageSize: 20
      };
      
      // Mock API call
      const { traceApi } = await import('@/api/trace');
      vi.mocked(traceApi.listTraces).mockResolvedValue(mockResponse);
      
      // Set time range
      store.setTimeRange(Date.now() - 3600000, Date.now());
      
      const result = await store.fetchTraceList();
      
      expect(result).toEqual(mockResponse);
      expect(store.traceList).toHaveLength(1);
      expect(store.total).toBe(1);
      expect(store.loading).toBe(false);
    });

    it('should handle trace list fetch error', async () => {
      const store = useTraceStore();
      
      // Mock API call to throw error
      const { traceApi } = await import('@/api/trace');
      vi.mocked(traceApi.listTraces).mockRejectedValue(new Error('API Error'));
      
      // Set time range
      store.setTimeRange(Date.now() - 3600000, Date.now());
      
      await expect(store.fetchTraceList()).rejects.toThrow('API Error');
      expect(store.loading).toBe(false);
    });

    it('should fetch trace detail successfully', async () => {
      const store = useTraceStore();
      const mockResponse = {
        trace: { traceId: '1', serviceName: 'test' },
        spans: [],
        tree: { span: { traceId: '1' }, children: [] }
      };
      
      // Mock API call
      const { traceApi } = await import('@/api/trace');
      vi.mocked(traceApi.getTraceDetail).mockResolvedValue(mockResponse);
      
      const result = await store.fetchTraceDetail('1');
      
      expect(result).toEqual(mockResponse);
      expect(store.currentTrace).toEqual(mockResponse.trace);
      expect(store.traceDetail).toEqual(mockResponse);
      expect(store.loading).toBe(false);
    });

    it('should search traces by text', async () => {
      const store = useTraceStore();
      const mockResponse = {
        traces: [{ traceId: '1', serviceName: 'test' }],
        total: 1,
        page: 1,
        pageSize: 20
      };
      
      // Mock API call
      const { traceApi } = await import('@/api/trace');
      vi.mocked(traceApi.listTraces).mockResolvedValue(mockResponse);
      
      const result = await store.searchTraces('test');
      
      expect(result).toEqual(mockResponse);
      expect(store.traceList).toHaveLength(1);
      expect(store.total).toBe(1);
      expect(store.page).toBe(1);
    });

    it('should search traces by trace ID', async () => {
      const store = useTraceStore();
      const mockTrace = { traceId: '12345678901234567890123456789012', serviceName: 'test' };
      
      // Mock API call
      const { queryApi } = await import('@/api/trace');
      vi.mocked(queryApi.getTrace).mockResolvedValue(mockTrace);
      
      const result = await store.searchTraces('12345678901234567890123456789012');
      
      expect(store.traceList).toHaveLength(1);
      expect(store.total).toBe(1);
      expect(store.page).toBe(1);
    });
  });

  describe('Data Management', () => {
    it('should clear current trace', () => {
      const store = useTraceStore();
      
      store.currentTrace = { traceId: '1' } as any;
      store.traceDetail = { trace: { traceId: '1' }, spans: [], tree: {} } as any;
      
      store.clearCurrentTrace();
      
      expect(store.currentTrace).toBeNull();
      expect(store.traceDetail).toBeNull();
    });

    it('should clear trace list', () => {
      const store = useTraceStore();
      
      store.traceList = [{ traceId: '1' } as any];
      store.total = 1;
      store.page = 5;
      
      store.clearTraceList();
      
      expect(store.traceList).toEqual([]);
      expect(store.total).toBe(0);
      expect(store.page).toBe(1);
    });
  });

  describe('Edge Cases', () => {
    it('should handle empty time range in fetchTraceList', async () => {
      const store = useTraceStore();
      
      // Don't set time range
      const result = await store.fetchTraceList();
      
      expect(result).toBeUndefined();
      expect(console.warn).toHaveBeenCalledWith('时间范围未设置');
    });

    it('should handle API errors gracefully', async () => {
      const store = useTraceStore();
      
      // Mock API call to throw error
      const { traceApi } = await import('@/api/trace');
      vi.mocked(traceApi.listTraces).mockRejectedValue(new Error('Network Error'));
      
      // Set time range
      store.setTimeRange(Date.now() - 3600000, Date.now());
      
      await expect(store.fetchTraceList()).rejects.toThrow('Network Error');
      expect(store.loading).toBe(false);
    });
  });
});
