import http from './http';
import { 
  Trace, 
  Span, 
  SpanEvent, 
  TraceDetailResponse, 
  TraceListResponse,
  QueryTraceRequest,
  CreateTraceRequest,
  UpdateTraceRequest,
  CreateSpanRequest,
  UpdateSpanRequest,
  CreateSpanEventRequest
} from '@/types';

/**
 * 链路相关API
 */
export const traceApi = {
  /**
   * 查询链路列表
   */
  async listTraces(params: QueryTraceRequest): Promise<TraceListResponse> {
    const response = await http.get('/api/v1/traces', { params });
    return response.data.data;
  },

  /**
   * 获取链路详情
   */
  async getTrace(traceId: string): Promise<Trace> {
    const response = await http.get(`/api/v1/traces/${traceId}`);
    return response.data.data;
  },

  /**
   * 创建链路
   */
  async createTrace(data: CreateTraceRequest): Promise<Trace> {
    const response = await http.post('/api/v1/traces', data);
    return response.data.data;
  },

  /**
   * 更新链路
   */
  async updateTrace(traceId: string, data: UpdateTraceRequest): Promise<Trace> {
    const response = await http.put(`/api/v1/traces/${traceId}`, data);
    return response.data.data;
  },

  /**
   * 删除链路
   */
  async deleteTrace(traceId: string): Promise<void> {
    await http.delete(`/api/v1/traces/${traceId}`);
  },

  /**
   * 完成链路
   */
  async finishTrace(traceId: string, status: string, errorMessage?: string): Promise<void> {
    await http.post(`/api/v1/traces/${traceId}/finish`, {
      status,
      errorMessage
    });
  },

  /**
   * 获取链路的所有跨度
   */
  async getSpansByTrace(traceId: string): Promise<Span[]> {
    const response = await http.get(`/api/v1/traces/${traceId}/spans`);
    return response.data.data;
  },

  /**
   * 获取链路详细信息（包含span树）
   */
  async getTraceDetail(traceId: string): Promise<TraceDetailResponse> {
    const [trace, spans] = await Promise.all([
      this.getTrace(traceId),
      this.getSpansByTrace(traceId)
    ]);

    // 构建span树
    const spanMap = new Map<string, Span>();
    const rootSpans: Span[] = [];

    spans.forEach(span => {
      spanMap.set(span.spanId, span);
    });

    spans.forEach(span => {
      if (!span.parentSpanId) {
        rootSpans.push(span);
      }
    });

    const buildTree = (span: Span): any => {
      const children = spans.filter(s => s.parentSpanId === span.spanId);
      return {
        span,
        children: children.map(buildTree)
      };
    };

    const tree = rootSpans.length > 0 ? buildTree(rootSpans[0]) : null;

    return {
      trace,
      spans,
      tree
    };
  },

  /**
   * 查询跨度列表
   */
  async listSpans(params: any): Promise<Span[]> {
    const response = await http.get('/api/v1/spans', { params });
    return response.data.data;
  },

  /**
   * 获取跨度详情
   */
  async getSpan(spanId: string): Promise<Span> {
    const response = await http.get(`/api/v1/spans/${spanId}`);
    return response.data.data;
  },

  /**
   * 创建跨度
   */
  async createSpan(data: CreateSpanRequest): Promise<Span> {
    const response = await http.post('/api/v1/spans', data);
    return response.data.data;
  },

  /**
   * 更新跨度
   */
  async updateSpan(spanId: string, data: UpdateSpanRequest): Promise<Span> {
    const response = await http.put(`/api/v1/spans/${spanId}`, data);
    return response.data.data;
  },

  /**
   * 删除跨度
   */
  async deleteSpan(spanId: string): Promise<void> {
    await http.delete(`/api/v1/spans/${spanId}`);
  },

  /**
   * 完成跨度
   */
  async finishSpan(spanId: string, status: string, errorMessage?: string): Promise<void> {
    await http.post(`/api/v1/spans/${spanId}/finish`, {
      status,
      errorMessage
    });
  },

  /**
   * 获取跨度事件列表
   */
  async getSpanEvents(spanId: string): Promise<SpanEvent[]> {
    const response = await http.get(`/api/v1/spans/${spanId}/events`);
    return response.data.data;
  },

  /**
   * 创建跨度事件
   */
  async createSpanEvent(data: CreateSpanEventRequest): Promise<SpanEvent> {
    const response = await http.post('/api/v1/events', data);
    return response.data.data;
  },

  /**
   * 批量创建跨度
   */
  async batchCreateSpans(spans: CreateSpanRequest[]): Promise<void> {
    await http.post('/api/v1/spans/batch', { spans });
  },

  /**
   * 批量更新跨度
   */
  async batchUpdateSpans(updates: Array<{ spanId: string; data: UpdateSpanRequest }>): Promise<void> {
    await http.put('/api/v1/spans/batch', { updates });
  }
};

/**
 * 查询接口（可选认证）
 */
export const queryApi = {
  /**
   * 查询链路列表（无需强制认证）
   */
  async listTraces(params: QueryTraceRequest): Promise<TraceListResponse> {
    const response = await http.get('/query/traces', { params });
    return response.data.data;
  },

  /**
   * 获取链路详情（无需强制认证）
   */
  async getTrace(traceId: string): Promise<Trace> {
    const response = await http.get(`/query/traces/${traceId}`);
    return response.data.data;
  },

  /**
   * 查询跨度列表（无需强制认证）
   */
  async listSpans(params: any): Promise<Span[]> {
    const response = await http.get('/query/spans', { params });
    return response.data.data;
  },

  /**
   * 获取跨度详情（无需强制认证）
   */
  async getSpan(spanId: string): Promise<Span> {
    const response = await http.get(`/query/spans/${spanId}`);
    return response.data.data;
  }
};

export default traceApi;
