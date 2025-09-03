import http from './http';
import type { 
  Trace, 
  Span, 
  SpanEvent, 
  TraceDetailResponse, 
  TraceListResponse,
  QueryTraceRequest,
  SpanTreeNode
} from '@/types';

// 临时类型定义
type CreateTraceRequest = Omit<Trace, 'traceId' | 'rootSpanId' | 'createdAt' | 'updatedAt'>;
type UpdateTraceRequest = Partial<Trace>;
type CreateSpanRequest = Omit<Span, 'spanId' | 'traceId' | 'createdAt' | 'updatedAt'>;
type UpdateSpanRequest = Partial<Span>;
type CreateSpanEventRequest = Omit<SpanEvent, 'id' | 'createdAt'>;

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
    console.log('调用 getTrace 接口:', traceId);
    
    try {
      // 尝试从 /api/v1/traces/{traceId} 获取数据
      const response = await http.get(`/api/v1/traces/${traceId}`);
      console.log('getTrace 接口返回:', response);
      
      const data = response.data.data;
      console.log('getTrace 提取的数据:', data);
      
      // 如果返回的是 spans 数组，从第一个 span 中提取 trace 信息
      if (Array.isArray(data)) {
        const firstSpan = data[0];
        const trace: Trace = {
          traceId: firstSpan.traceId,
          rootSpanId: firstSpan.spanId, // 假设第一个是根span
          serviceName: firstSpan.serviceName,
          operationName: firstSpan.operationName,
          startTime: firstSpan.startTime,
          endTime: firstSpan.endTime || 0,
          duration: firstSpan.duration || 0,
          status: firstSpan.status,
          tags: firstSpan.tags,
          createdAt: firstSpan.createdAt,
          updatedAt: firstSpan.updatedAt
        };
        console.log('从 spans 构建的 trace:', trace);
        return trace;
      }
      
      // 如果返回的是 trace 对象，直接返回
      if (data && typeof data === 'object' && 'traceId' in data) {
        return data;
      }
      
      // 如果数据格式不正确，抛出错误
      throw new Error(`无法从接口获取有效的 trace 数据: ${JSON.stringify(data)}`);
    } catch (error) {
      console.error('getTrace 接口调用失败:', error);
      throw error;
    }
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
    console.log('调用 getSpansByTrace 接口:', traceId);
    const response = await http.get(`/api/v1/traces/${traceId}/spans`);
    console.log('getSpansByTrace 接口返回:', response);
    const result = response.data.data;
    console.log('getSpansByTrace 提取的数据:', result);
    return result;
  },

  /**
   * 获取链路详细信息（包含span树）
   */
  async getTraceDetail(traceId: string): Promise<TraceDetailResponse> {
    try {
      console.log('开始获取链路详情:', traceId);
      
      // 直接获取 spans 数据，从中构建 trace 信息
      const spansResponse = await this.getSpansByTrace(traceId);
      console.log('获取到的 spans 数据:', spansResponse);
      
      if (!spansResponse || !Array.isArray(spansResponse) || spansResponse.length === 0) {
        throw new Error('获取 spans 数据失败或数据为空');
      }
      
      // 从第一个 span 中提取 trace 信息
      const firstSpan = spansResponse[0];
      const trace: Trace = {
        traceId: firstSpan.traceId,
        rootSpanId: firstSpan.spanId, // 假设第一个是根span
        serviceName: firstSpan.serviceName,
        operationName: firstSpan.operationName,
        startTime: firstSpan.startTime,
        endTime: firstSpan.endTime || 0,
        duration: firstSpan.duration || 0,
        status: firstSpan.status,
        tags: firstSpan.tags,
        createdAt: firstSpan.createdAt,
        updatedAt: firstSpan.updatedAt
      };
      
      console.log('从 spans 构建的 trace:', trace);
      
      // 构建 span 树
      const spans = spansResponse;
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
      
      const buildTree = (span: Span): SpanTreeNode => {
        const children = spans.filter(s => s.parentSpanId === span.spanId);
        return {
          span,
          children: children.map(buildTree)
        };
      };
      
      const tree = rootSpans.length > 0 ? buildTree(rootSpans[0]) : { span: firstSpan, children: [] };
      
      const result = {
        trace,
        spans,
        tree
      };
      
      console.log('构建完成的 TraceDetailResponse:', result);
      return result;
    } catch (error) {
      console.error('获取链路详情失败:', error);
      throw error;
    }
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