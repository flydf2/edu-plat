# Search.vue 表单信息全部添加到API接口的修改记录

## 修改概述

本次修改将Search.vue组件中的所有表单信息都添加到API接口中，确保搜索请求能够传递完整的搜索条件。

## 主要修改内容

### 1. 类型定义更新 (src/types/index.ts)

更新了`QueryTraceRequest`接口，添加了以下字段：

```typescript
export interface QueryTraceRequest {
  // 快速搜索
  quickSearch?: string;
  
  // 基础搜索条件
  traceId?: string;
  serviceName?: string;
  operationName?: string;
  status?: TraceStatus;
  
  // 时间范围
  startTimeFrom?: number;
  startTimeTo?: number;
  
  // 持续时间范围
  durationFrom?: number;
  durationTo?: number;
  
  // 标签搜索
  tags?: Record<string, string>;
  
  // 分页
  page?: number;
  pageSize?: number;
  
  // 排序
  sortBy?: 'start_time' | 'duration' | 'created_at' | 'service_name';
  sortOrder?: 'asc' | 'desc';
}
```

### 2. Trace Store 更新 (src/stores/trace.ts)

添加了新的`searchTracesWithParams`方法：

```typescript
const searchTracesWithParams = async (params: QueryTraceRequest) => {
  try {
    loading.value = true;
    
    // 确保时间范围已设置
    if (!params.startTimeFrom || !params.startTimeTo) {
      // 设置默认时间范围（最近24小时）
      const now = Date.now();
      const oneDayAgo = now - 24 * 60 * 60 * 1000;
      params.startTimeFrom = oneDayAgo;
      params.startTimeTo = now;
    }

    console.log('使用完整参数搜索链路:', params);
    
    const response = await traceApi.listTraces(params);
    
    traceList.value = formatTraceList(response.traces);
    total.value = response.total;
    page.value = response.page || 1;
    pageSize.value = response.pageSize || 20;
    
    return response;
  } catch (error) {
    console.error('使用参数搜索链路失败:', error);
    throw error;
  } finally {
    loading.value = false;
  }
};
```

### 3. Search.vue 组件更新

#### 表单类型定义
更新了`searchForm`的类型定义，确保所有字段都有正确的类型：

```typescript
const searchForm = reactive<{
  quickSearch: string;
  traceId: string;
  serviceName: string;
  operationName: string;
  status: TraceStatus | undefined;
  startTimeFrom: number;
  startTimeTo: number;
  durationFrom: number | undefined;
  durationTo: number | undefined;
  tags: string;
  sortBy: 'start_time' | 'duration' | 'created_at' | 'service_name';
  sortOrder: 'asc' | 'desc';
  page: number;
  pageSize: number;
}>({...});
```

#### 搜索参数构建
更新了`performSearch`方法，将所有表单字段都包含在API请求中：

```typescript
const searchParams: QueryTraceRequest = {
  // 快速搜索
  quickSearch: searchForm.quickSearch || undefined,
  
  // 基础搜索条件
  traceId: searchForm.traceId || undefined,
  serviceName: searchForm.serviceName || undefined,
  operationName: searchForm.operationName || undefined,
  status: searchForm.status,
  
  // 时间范围
  startTimeFrom: searchForm.startTimeFrom,
  startTimeTo: searchForm.startTimeTo,
  
  // 持续时间范围
  durationFrom: searchForm.durationFrom,
  durationTo: searchForm.durationTo,
  
  // 标签搜索
  tags: searchForm.tags ? parseTags(searchForm.tags) : undefined,
  
  // 分页
  page: currentPage.value,
  pageSize: pageSize.value,
  
  // 排序
  sortBy: searchForm.sortBy,
  sortOrder: searchForm.sortOrder
};
```

#### 标签解析
添加了`parseTags`方法来解析标签字符串：

```typescript
const parseTags = (tagsString: string): Record<string, string> => {
  const tags: Record<string, string> = {};
  const tagPairs = tagsString.split(',').map(tag => tag.trim());
  
  tagPairs.forEach(tagPair => {
    if (tagPair.includes('=')) {
      const [key, value] = tagPair.split('=');
      if (key && value) {
        tags[key.trim()] = value.trim();
      }
    }
  });
  
  return tags;
};
```

### 4. 排序字段值更新

将排序字段的值从驼峰命名改为下划线命名，与API接口保持一致：

- `startTime` → `start_time`
- `serviceName` → `service_name`

## 技术要点

1. **类型安全**: 使用TypeScript确保所有表单字段都有正确的类型定义
2. **参数完整性**: 所有表单字段都会被包含在API请求中
3. **标签处理**: 支持key=value格式的标签搜索
4. **默认值处理**: 为时间范围等必要字段提供默认值
5. **错误处理**: 完善的错误处理和用户提示

## 影响范围

- 搜索功能更加完整和准确
- API接口能够接收所有搜索条件
- 用户体验得到改善
- 代码类型安全性提升

## 测试建议

1. 测试所有搜索字段是否都能正确传递到API
2. 验证标签搜索功能是否正常工作
3. 确认排序功能使用正确的字段名
4. 测试时间范围和持续时间范围搜索
5. 验证分页功能是否正常

## 注意事项

- 确保后端API能够处理新增的字段
- 标签搜索功能需要后端支持
- 排序字段名需要与后端保持一致
- 时间戳格式需要与后端API兼容
