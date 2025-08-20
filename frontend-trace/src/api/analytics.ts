import http from './http';
import type {
  StatisticsResponse,
  ServiceStatisticsResponse,
  OperationStatisticsResponse,
  ServiceTopologyResponse,
  TimeSeriesResponse,
  GetStatisticsRequest
} from '../types/analytics';

/**
 * 统计分析相关API
 */
export const analyticsApi = {
  /**
   * 获取统计信息
   */
  async getStatistics(params: GetStatisticsRequest): Promise<StatisticsResponse> {
    const response = await http.get('/api/v1/analytics/statistics', { params });
    return response.data.data;
  },

  /**
   * 获取服务统计信息
   */
  async getServiceStatistics(params: GetStatisticsRequest): Promise<ServiceStatisticsResponse[]> {
    const response = await http.get('/api/v1/analytics/services', { params });
    return response.data.data;
  },

  /**
   * 获取操作统计信息
   */
  async getOperationStatistics(params: GetStatisticsRequest): Promise<OperationStatisticsResponse[]> {
    const response = await http.get('/api/v1/analytics/operations', { params });
    return response.data.data;
  },

  /**
   * 获取服务拓扑
   */
  async getServiceTopology(startTimeFrom: number, startTimeTo: number): Promise<ServiceTopologyResponse> {
    const response = await http.get('/api/v1/analytics/topology', {
      params: { startTimeFrom, startTimeTo }
    });
    return response.data.data;
  },

  /**
   * 获取时序数据
   */
  async getTimeSeries(
    metric: string,
    startTimeFrom: number,
    startTimeTo: number,
    serviceName?: string,
    interval = '1h'
  ): Promise<TimeSeriesResponse> {
    const params: any = {
      metric,
      startTimeFrom,
      startTimeTo,
      interval
    };
    
    if (serviceName) {
      params.serviceName = serviceName;
    }
    
    const response = await http.get('/api/v1/analytics/timeseries', { params });
    return response.data.data;
  },

  /**
   * 获取PV时序数据
   */
  async getPVTimeSeries(
    startTimeFrom: number,
    startTimeTo: number,
    serviceName?: string
  ): Promise<TimeSeriesResponse> {
    return this.getTimeSeries('pv', startTimeFrom, startTimeTo, serviceName);
  },

  /**
   * 获取UV时序数据
   */
  async getUVTimeSeries(
    startTimeFrom: number,
    startTimeTo: number,
    serviceName?: string
  ): Promise<TimeSeriesResponse> {
    return this.getTimeSeries('uv', startTimeFrom, startTimeTo, serviceName);
  },

  /**
   * 获取响应时间时序数据
   */
  async getDurationTimeSeries(
    startTimeFrom: number,
    startTimeTo: number,
    serviceName?: string
  ): Promise<TimeSeriesResponse> {
    return this.getTimeSeries('duration', startTimeFrom, startTimeTo, serviceName);
  },

  /**
   * 获取错误率时序数据
   */
  async getErrorRateTimeSeries(
    startTimeFrom: number,
    startTimeTo: number,
    serviceName?: string
  ): Promise<TimeSeriesResponse> {
    return this.getTimeSeries('error_rate', startTimeFrom, startTimeTo, serviceName);
  },

  /**
   * 获取成功率时序数据
   */
  async getSuccessRateTimeSeries(
    startTimeFrom: number,
    startTimeTo: number,
    serviceName?: string
  ): Promise<TimeSeriesResponse> {
    return this.getTimeSeries('success_rate', startTimeFrom, startTimeTo, serviceName);
  },

  /**
   * 获取综合统计数据（包含所有指标）
   */
  async getComprehensiveStatistics(
    startTimeFrom: number,
    startTimeTo: number,
    serviceName?: string
  ): Promise<{
    overview: StatisticsResponse;
    services: ServiceStatisticsResponse[];
    pv: TimeSeriesResponse;
    uv: TimeSeriesResponse;
    duration: TimeSeriesResponse;
    errorRate: TimeSeriesResponse;
    successRate: TimeSeriesResponse;
    topology: ServiceTopologyResponse;
  }> {
    const [
      overview,
      services,
      pv,
      uv,
      duration,
      errorRate,
      successRate,
      topology
    ] = await Promise.all([
      // 概览统计不需要 serviceName 参数
      this.getStatistics({ startTimeFrom, startTimeTo, groupBy: 'day' }),
      // 服务统计不需要 serviceName 参数，因为要获取所有服务
      this.getServiceStatistics({ startTimeFrom, startTimeTo, groupBy: 'service' }),
      this.getPVTimeSeries(startTimeFrom, startTimeTo, serviceName),
      this.getUVTimeSeries(startTimeFrom, startTimeTo, serviceName),
      this.getDurationTimeSeries(startTimeFrom, startTimeTo, serviceName),
      this.getErrorRateTimeSeries(startTimeFrom, startTimeTo, serviceName),
      this.getSuccessRateTimeSeries(startTimeFrom, startTimeTo, serviceName),
      this.getServiceTopology(startTimeFrom, startTimeTo)
    ]);

    return {
      overview,
      services,
      pv,
      uv,
      duration,
      errorRate,
      successRate,
      topology
    };
  }
};

/**
 * 查询接口（可选认证）
 */
export const queryAnalyticsApi = {
  /**
   * 获取统计信息（无需强制认证）
   */
  async getStatistics(params: GetStatisticsRequest): Promise<StatisticsResponse> {
    const response = await http.get('/query/analytics/statistics', { params });
    return response.data.data;
  },

  /**
   * 获取服务统计信息（无需强制认证）
   */
  async getServiceStatistics(params: GetStatisticsRequest): Promise<ServiceStatisticsResponse[]> {
    const response = await http.get('/query/analytics/services', { params });
    return response.data.data;
  },

  /**
   * 获取服务拓扑（无需强制认证）
   */
  async getServiceTopology(startTimeFrom: number, startTimeTo: number): Promise<ServiceTopologyResponse> {
    const response = await http.get('/query/analytics/topology', {
      params: { startTimeFrom, startTimeTo }
    });
    return response.data.data;
  },

  /**
   * 获取时序数据（无需强制认证）
   */
  async getTimeSeries(
    metric: string,
    startTimeFrom: number,
    startTimeTo: number,
    serviceName?: string,
    interval = '1h'
  ): Promise<TimeSeriesResponse> {
    const params: any = {
      metric,
      startTimeFrom,
      startTimeTo,
      interval
    };
    
    if (serviceName) {
      params.serviceName = serviceName;
    }
    
    const response = await http.get('/query/analytics/timeseries', { params });
    return response.data.data;
  },

  /**
   * 获取PV时序数据（无需强制认证）
   */
  async getPVTimeSeries(
    startTimeFrom: number,
    startTimeTo: number,
    serviceName?: string
  ): Promise<TimeSeriesResponse> {
    return this.getTimeSeries('pv', startTimeFrom, startTimeTo, serviceName);
  },

  /**
   * 获取UV时序数据（无需强制认证）
   */
  async getUVTimeSeries(
    startTimeFrom: number,
    startTimeTo: number,
    serviceName?: string
  ): Promise<TimeSeriesResponse> {
    return this.getTimeSeries('uv', startTimeFrom, startTimeTo, serviceName);
  },

  /**
   * 获取响应时间时序数据（无需强制认证）
   */
  async getDurationTimeSeries(
    startTimeFrom: number,
    startTimeTo: number,
    serviceName?: string
  ): Promise<TimeSeriesResponse> {
    return this.getTimeSeries('duration', startTimeFrom, startTimeTo, serviceName);
  },

  /**
   * 获取错误率时序数据（无需强制认证）
   */
  async getErrorRateTimeSeries(
    startTimeFrom: number,
    startTimeTo: number,
    serviceName?: string
  ): Promise<TimeSeriesResponse> {
    return this.getTimeSeries('error_rate', startTimeFrom, startTimeTo, serviceName);
  },

  /**
   * 获取成功率时序数据（无需强制认证）
   */
  async getSuccessRateTimeSeries(
    startTimeFrom: number,
    startTimeTo: number,
    serviceName?: string
  ): Promise<TimeSeriesResponse> {
    return this.getTimeSeries('success_rate', startTimeFrom, startTimeTo, serviceName);
  }
};

export default analyticsApi;
