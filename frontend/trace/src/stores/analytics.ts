import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import type { 
  StatisticsResponse,
  ServiceStatisticsResponse,
  ServiceTopologyResponse,
  TimeSeriesResponse,
  GetStatisticsRequest
} from '@/types';
import { analyticsApi, queryAnalyticsApi } from '@/api/analytics';
import { getTimeRange } from '@/utils/time';

export const useAnalyticsStore = defineStore('analytics', () => {
  // 状态
  const loading = ref(false);
  const overview = ref<StatisticsResponse | null>(null);
  const services = ref<ServiceStatisticsResponse[]>([]);
  const topology = ref<ServiceTopologyResponse | null>(null);
  const pvData = ref<TimeSeriesResponse | null>(null);
  const uvData = ref<TimeSeriesResponse | null>(null);
  const durationData = ref<TimeSeriesResponse | null>(null);
  const errorRateData = ref<TimeSeriesResponse | null>(null);
  const successRateData = ref<TimeSeriesResponse | null>(null);

  // 查询参数
  const queryParams = ref<GetStatisticsRequest>({
    startTimeFrom: 0,
    startTimeTo: 0,
    groupBy: 'day'
  });

  // 选中的服务
  const selectedServices = ref<string[]>([]);

  // 计算属性
  const hasData = computed(() => 
    overview.value || 
    services.value.length > 0 || 
    topology.value || 
    pvData.value || 
    uvData.value
  );

  const isEmpty = computed(() => !loading.value && !hasData.value);

  const availableServices = computed(() => {
    if (services.value.length === 0) return [];
    return services.value.map(s => s.serviceName);
  });

  const filteredServices = computed(() => {
    if (selectedServices.value.length === 0) return services.value;
    return services.value.filter(s => selectedServices.value.includes(s.serviceName));
  });

  // 操作方法
  const setTimeRange = (startTime: number, endTime: number) => {
    console.log('setTimeRange 被调用:', { startTime, endTime });
    console.log('设置前的时间参数:', queryParams.value);
    
    queryParams.value.startTimeFrom = startTime;
    queryParams.value.startTimeTo = endTime;
    
    console.log('设置后的时间参数:', queryParams.value);
  };

  const setTimePreset = (preset: string) => {
    const [start, end] = getTimeRange(preset);
    setTimeRange(start, end);
  };

  const setServiceFilter = (services: string[]) => {
    selectedServices.value = services;
  };

  const setGroupBy = (groupBy: 'service' | 'hour' | 'day') => {
    queryParams.value.groupBy = groupBy;
  };

  const resetQuery = () => {
    queryParams.value = {
      startTimeFrom: 0,
      startTimeTo: 0,
      groupBy: 'day'
    };
    selectedServices.value = [];
  };

  // 获取概览统计
  const fetchOverview = async (useQueryApi = false) => {
    if (!queryParams.value.startTimeFrom || !queryParams.value.startTimeTo) {
      console.warn('时间范围未设置');
      return;
    }

    try {
      loading.value = true;
      
      const api = useQueryApi ? queryAnalyticsApi : analyticsApi;
      const data = await api.getStatistics(queryParams.value);
      
      overview.value = data;
      return data;
    } catch (error) {
      console.error('获取概览统计失败:', error);
      throw error;
    } finally {
      loading.value = false;
    }
  };

  // 获取服务统计
  const fetchServiceStatistics = async (useQueryApi = false) => {
    if (!queryParams.value.startTimeFrom || !queryParams.value.startTimeTo) {
      console.warn('时间范围未设置');
      return;
    }

    try {
      loading.value = true;
      
      const api = useQueryApi ? queryAnalyticsApi : analyticsApi;
      const data = await api.getServiceStatistics(queryParams.value);
      
      services.value = data;
      return data;
    } catch (error) {
      console.error('获取服务统计失败:', error);
      throw error;
    } finally {
      loading.value = false;
    }
  };

  // 获取服务拓扑
  const fetchServiceTopology = async (useQueryApi = false) => {
    if (!queryParams.value.startTimeFrom || !queryParams.value.startTimeTo) {
      console.warn('时间范围未设置');
      return;
    }

    try {
      loading.value = true;
      
      const api = useQueryApi ? queryAnalyticsApi : analyticsApi;
      const data = await api.getServiceTopology(
        queryParams.value.startTimeFrom,
        queryParams.value.startTimeTo
      );
      
      topology.value = data;
      return data;
    } catch (error) {
      console.error('获取服务拓扑失败:', error);
      throw error;
    } finally {
      loading.value = false;
    }
  };

  // 获取PV时序数据
  const fetchPVData = async (useQueryApi = false) => {
    if (!queryParams.value.startTimeFrom || !queryParams.value.startTimeTo) {
      console.warn('时间范围未设置');
      return;
    }

    try {
      loading.value = true;
      
      // 始终使用analyticsApi，因为queryAnalyticsApi可能没有此方法
      const data = await analyticsApi.getPVTimeSeries(
        queryParams.value.startTimeFrom,
        queryParams.value.startTimeTo,
        selectedServices.value.length === 1 ? selectedServices.value[0] : undefined
      );
      
      pvData.value = data;
      return data;
    } catch (error) {
      console.error('获取PV数据失败:', error);
      throw error;
    } finally {
      loading.value = false;
    }
  };

  // 获取UV时序数据
  const fetchUVData = async (useQueryApi = false) => {
    if (!queryParams.value.startTimeFrom || !queryParams.value.startTimeTo) {
      console.warn('时间范围未设置');
      return;
    }

    try {
      loading.value = true;
      
      // 始终使用analyticsApi，因为queryAnalyticsApi可能没有此方法
      const data = await analyticsApi.getUVTimeSeries(
        queryParams.value.startTimeFrom,
        queryParams.value.startTimeTo,
        selectedServices.value.length === 1 ? selectedServices.value[0] : undefined
      );
      
      uvData.value = data;
      return data;
    } catch (error) {
      console.error('获取UV数据失败:', error);
      throw error;
    } finally {
      loading.value = false;
    }
  };

  // 获取响应时间时序数据
  const fetchDurationData = async (useQueryApi = false) => {
    if (!queryParams.value.startTimeFrom || !queryParams.value.startTimeTo) {
      console.warn('时间范围未设置');
      return;
    }

    try {
      loading.value = true;
      
      // 始终使用analyticsApi，因为queryAnalyticsApi可能没有此方法
      const data = await analyticsApi.getDurationTimeSeries(
        queryParams.value.startTimeFrom,
        queryParams.value.startTimeTo,
        selectedServices.value.length === 1 ? selectedServices.value[0] : undefined
      );
      
      durationData.value = data;
      return data;
    } catch (error) {
      console.error('获取响应时间数据失败:', error);
      throw error;
    } finally {
      loading.value = false;
    }
  };

  // 获取错误率时序数据
  const fetchErrorRateData = async (useQueryApi = false) => {
    if (!queryParams.value.startTimeFrom || !queryParams.value.startTimeTo) {
      console.warn('时间范围未设置');
      return;
    }

    try {
      loading.value = true;
      
      // 始终使用analyticsApi，因为queryAnalyticsApi可能没有此方法
      const data = await analyticsApi.getErrorRateTimeSeries(
        queryParams.value.startTimeFrom,
        queryParams.value.startTimeTo,
        selectedServices.value.length === 1 ? selectedServices.value[0] : undefined
      );
      
      errorRateData.value = data;
      return data;
    } catch (error) {
      console.error('获取错误率数据失败:', error);
      throw error;
    } finally {
      loading.value = false;
    }
  };

  // 获取成功率时序数据
  const fetchSuccessRateData = async (useQueryApi = false) => {
    if (!queryParams.value.startTimeFrom || !queryParams.value.startTimeTo) {
      console.warn('时间范围未设置');
      return;
    }

    try {
      loading.value = true;
      
      // 始终使用analyticsApi，因为queryAnalyticsApi可能没有此方法
      const data = await analyticsApi.getSuccessRateTimeSeries(
        queryParams.value.startTimeFrom,
        queryParams.value.startTimeTo,
        selectedServices.value.length === 1 ? selectedServices.value[0] : undefined
      );
      
      successRateData.value = data;
      return data;
    } catch (error) {
      console.error('获取成功率数据失败:', error);
      throw error;
    } finally {
      loading.value = false;
    }
  };

  // 获取综合统计数据
  const fetchComprehensiveData = async (useQueryApi = false) => {
    if (!queryParams.value.startTimeFrom || !queryParams.value.startTimeTo) {
      console.warn('时间范围未设置');
      return;
    }

    try {
      loading.value = true;
      
      // 始终使用analyticsApi，因为queryAnalyticsApi可能没有此方法
      const data = await analyticsApi.getComprehensiveStatistics(
        queryParams.value.startTimeFrom,
        queryParams.value.startTimeTo,
        selectedServices.value.length === 1 ? selectedServices.value[0] : undefined
      );
      
      // 确保数据正确设置
      if (data.overview) {
        overview.value = data.overview;
        console.log('设置概览数据:', data.overview);
      }
      
      if (data.services && Array.isArray(data.services)) {
        services.value = data.services;
        console.log('设置服务数据:', data.services);
      }
      
      if (data.topology) {
        topology.value = data.topology;
        console.log('设置拓扑数据:', data.topology);
      }
      
      if (data.pv) {
        pvData.value = data.pv;
        console.log('设置PV数据:', data.pv);
      }
      
      if (data.uv) {
        uvData.value = data.uv;
        console.log('设置UV数据:', data.uv);
      }
      
      if (data.duration) {
        durationData.value = data.duration;
        console.log('设置响应时间数据:', data.duration);
      }
      
      if (data.errorRate) {
        errorRateData.value = data.errorRate;
        console.log('设置错误率数据:', data.errorRate);
      }
      
      if (data.successRate) {
        successRateData.value = data.successRate;
        console.log('设置成功率数据:', data.successRate);
      }
      
      return data;
    } catch (error) {
      console.error('获取综合统计数据失败:', error);
      throw error;
    } finally {
      loading.value = false;
    }
  };

  // 刷新所有数据
  const refreshAllData = async (useQueryApi = false) => {
    if (!queryParams.value.startTimeFrom || !queryParams.value.startTimeTo) {
      console.warn('时间范围未设置');
      return;
    }

    try {
      loading.value = true;
      
      await Promise.all([
        fetchOverview(useQueryApi),
        fetchServiceStatistics(useQueryApi),
        fetchServiceTopology(useQueryApi),
        fetchPVData(useQueryApi),
        fetchUVData(useQueryApi),
        fetchDurationData(useQueryApi),
        fetchErrorRateData(useQueryApi),
        fetchSuccessRateData(useQueryApi)
      ]);
    } catch (error) {
      console.error('刷新数据失败:', error);
      throw error;
    } finally {
      loading.value = false;
    }
  };

  // 清除数据
  const clearData = () => {
    overview.value = null;
    services.value = [];
    topology.value = null;
    pvData.value = null;
    uvData.value = null;
    durationData.value = null;
    errorRateData.value = null;
    successRateData.value = null;
  };

  return {
    // 状态
    loading,
    overview,
    services,
    topology,
    pvData,
    uvData,
    durationData,
    errorRateData,
    successRateData,
    queryParams,
    selectedServices,
    
    // 计算属性
    hasData,
    isEmpty,
    availableServices,
    filteredServices,
    
    // 操作方法
    setTimeRange,
    setTimePreset,
    setServiceFilter,
    setGroupBy,
    resetQuery,
    fetchOverview,
    fetchServiceStatistics,
    fetchServiceTopology,
    fetchPVData,
    fetchUVData,
    fetchDurationData,
    fetchErrorRateData,
    fetchSuccessRateData,
    fetchComprehensiveData,
    refreshAllData,
    clearData
  };
});
