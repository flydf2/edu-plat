import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import { 
  Trace, 
  Span, 
  TraceDetailResponse, 
  TraceListResponse,
  QueryTraceRequest,
  TraceListItem
} from '@/types';
import { traceApi, queryApi } from '@/api/trace';
import { formatTraceList } from '@/utils/format';

export const useTraceStore = defineStore('trace', () => {
  // 状态
  const loading = ref(false);
  const traceList = ref<TraceListItem[]>([]);
  const currentTrace = ref<Trace | null>(null);
  const traceDetail = ref<TraceDetailResponse | null>(null);
  const total = ref(0);
  const page = ref(1);
  const pageSize = ref(20);
  
  // 查询参数
  const queryParams = ref<QueryTraceRequest>({
    startTimeFrom: 0,
    startTimeTo: 0,
    page: 1,
    pageSize: 20,
    sortBy: 'start_time',
    sortOrder: 'desc'
  });

  // 计算属性
  const hasData = computed(() => traceList.value.length > 0);
  const isEmpty = computed(() => !loading.value && traceList.value.length === 0);
  const totalPages = computed(() => Math.ceil(total.value / pageSize.value));

  // 操作方法
  const setQueryParams = (params: Partial<QueryTraceRequest>) => {
    queryParams.value = { ...queryParams.value, ...params };
  };

  const setTimeRange = (startTime: number, endTime: number) => {
    queryParams.value.startTimeFrom = startTime;
    queryParams.value.startTimeTo = endTime;
  };

  const setServiceFilter = (serviceName?: string) => {
    queryParams.value.serviceName = serviceName;
  };

  const setStatusFilter = (status?: string) => {
    queryParams.value.status = status as any;
  };

  const setPage = (newPage: number) => {
    page.value = newPage;
    queryParams.value.page = newPage;
  };

  const setPageSize = (newPageSize: number) => {
    pageSize.value = newPageSize;
    queryParams.value.pageSize = newPageSize;
    page.value = 1; // 重置到第一页
  };

  const resetQuery = () => {
    queryParams.value = {
      startTimeFrom: 0,
      startTimeTo: 0,
      page: 1,
      pageSize: 20,
      sortBy: 'start_time',
      sortOrder: 'desc'
    };
    page.value = 1;
    pageSize.value = 20;
  };

  // 获取链路列表
  const fetchTraceList = async (useQueryApi = false) => {
    if (!queryParams.value.startTimeFrom || !queryParams.value.startTimeTo) {
      console.warn('时间范围未设置');
      return;
    }

    try {
      loading.value = true;
      
      const api = useQueryApi ? queryApi : traceApi;
      const response = await api.listTraces(queryParams.value);
      
      traceList.value = formatTraceList(response.traces);
      total.value = response.total;
      page.value = response.page;
      pageSize.value = response.pageSize;
      
      return response;
    } catch (error) {
      console.error('获取链路列表失败:', error);
      throw error;
    } finally {
      loading.value = false;
    }
  };

  // 获取链路详情
  const fetchTraceDetail = async (traceId: string, useQueryApi = false) => {
    try {
      loading.value = true;
      
      const api = useQueryApi ? queryApi : traceApi;
      const response = await api.getTraceDetail(traceId);
      
      currentTrace.value = response.trace;
      traceDetail.value = response;
      
      return response;
    } catch (error) {
      console.error('获取链路详情失败:', error);
      throw error;
    } finally {
      loading.value = false;
    }
  };

  // 获取链路详情（简单版本）
  const fetchTrace = async (traceId: string, useQueryApi = false) => {
    try {
      const api = useQueryApi ? queryApi : traceApi;
      const trace = await api.getTrace(traceId);
      
      currentTrace.value = trace;
      return trace;
    } catch (error) {
      console.error('获取链路失败:', error);
      throw error;
    }
  };

  // 获取链路的所有跨度
  const fetchSpansByTrace = async (traceId: string, useQueryApi = false) => {
    try {
      const api = useQueryApi ? queryApi : traceApi;
      const spans = await api.getSpansByTrace(traceId);
      
      if (traceDetail.value && traceDetail.value.trace.traceId === traceId) {
        traceDetail.value.spans = spans;
      }
      
      return spans;
    } catch (error) {
      console.error('获取跨度列表失败:', error);
      throw error;
    }
  };

  // 搜索链路
  const searchTraces = async (searchText: string) => {
    if (!searchText.trim()) {
      return fetchTraceList();
    }

    // 尝试按traceId搜索
    if (searchText.length >= 32) {
      try {
        const trace = await fetchTrace(searchText, true);
        if (trace) {
          traceList.value = formatTraceList([trace]);
          total.value = 1;
          page.value = 1;
          return;
        }
      } catch (error) {
        // 如果按traceId搜索失败，继续按其他条件搜索
      }
    }

    // 按服务名称或操作名称搜索
    const params = { ...queryParams.value };
    if (searchText.includes(':')) {
      const [key, value] = searchText.split(':');
      if (key === 'service') {
        params.serviceName = value.trim();
      } else if (key === 'operation') {
        params.operationName = value.trim();
      } else if (key === 'status') {
        params.status = value.trim() as any;
      }
    } else {
      // 模糊搜索
      params.serviceName = searchText;
      params.operationName = searchText;
    }

    try {
      loading.value = true;
      const response = await traceApi.listTraces(params);
      
      traceList.value = formatTraceList(response.traces);
      total.value = response.total;
      page.value = 1;
      
      return response;
    } catch (error) {
      console.error('搜索链路失败:', error);
      throw error;
    } finally {
      loading.value = false;
    }
  };

  // 清除当前链路
  const clearCurrentTrace = () => {
    currentTrace.value = null;
    traceDetail.value = null;
  };

  // 清除链路列表
  const clearTraceList = () => {
    traceList.value = [];
    total.value = 0;
    page.value = 1;
  };

  return {
    // 状态
    loading,
    traceList,
    currentTrace,
    traceDetail,
    total,
    page,
    pageSize,
    queryParams,
    
    // 计算属性
    hasData,
    isEmpty,
    totalPages,
    
    // 操作方法
    setQueryParams,
    setTimeRange,
    setServiceFilter,
    setStatusFilter,
    setPage,
    setPageSize,
    resetQuery,
    fetchTraceList,
    fetchTraceDetail,
    fetchTrace,
    fetchSpansByTrace,
    searchTraces,
    clearCurrentTrace,
    clearTraceList
  };
});
