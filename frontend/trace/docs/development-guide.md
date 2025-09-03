# 前端链路追踪系统开发指南

## 项目概述

前端链路追踪系统是一个基于 Vue 3 + TypeScript + Element Plus 的现代化 Web 应用，用于展示和分析分布式系统的链路追踪数据。系统提供了链路列表、详情查看、服务拓扑等核心功能。

## 技术栈

- **前端框架**: Vue 3 (Composition API)
- **构建工具**: Vite
- **类型系统**: TypeScript
- **UI 组件库**: Element Plus
- **状态管理**: Pinia
- **路由管理**: Vue Router
- **测试框架**: Vitest + Vue Test Utils
- **代码规范**: ESLint + Prettier

## 项目结构

```
frontend-trace/
├── src/
│   ├── api/              # API 接口定义
│   ├── components/        # 可复用组件
│   ├── stores/           # 状态管理
│   ├── types/            # TypeScript 类型定义
│   ├── utils/            # 工具函数
│   ├── views/            # 页面组件
│   ├── router/           # 路由配置
│   └── main.ts           # 应用入口
├── tests/                # 测试文件
├── docs/                 # 项目文档
└── package.json          # 项目配置
```

## 核心功能模块

### 1. 链路列表页面 (TraceList.vue)

**功能特性:**
- 多条件搜索和筛选
- 分页显示
- 排序功能
- 导出功能
- 响应式设计

**主要组件:**
- 搜索表单
- 数据表格
- 分页器
- 时间范围选择器

**使用说明:**
```typescript
// 搜索链路
const handleSearch = async () => {
  await traceStore.fetchTraceList();
};

// 设置筛选条件
traceStore.setServiceFilter('user-service');
traceStore.setStatusFilter('error');
```

### 2. 链路详情页面 (TraceDetail.vue)

**功能特性:**
- 链路概览信息
- Span 树形结构展示
- 时间线视图
- Span 详情面板
- 错误信息展示

**主要组件:**
- 链路信息卡片
- Span 树形组件
- 时间线组件
- 详情抽屉

**使用说明:**
```typescript
// 获取链路详情
const traceId = route.params.traceId;
await traceStore.fetchTraceDetail(traceId);

// 切换视图模式
const showTimeline = ref(false);
```

### 3. 服务拓扑页面 (ServiceTopology.vue)

**功能特性:**
- 服务依赖关系图
- 多种布局算法
- 交互式操作
- 统计信息展示
- 服务详情面板

**主要组件:**
- 拓扑图控制面板
- ECharts 图表
- 统计卡片
- 服务详情抽屉

**使用说明:**
```typescript
// 渲染拓扑图
const renderTopologyChart = () => {
  const option = {
    series: [{
      type: 'graph',
      layout: 'force',
      data: nodes,
      links: edges
    }]
  };
  chart.setOption(option);
};
```

## 核心组件

### 1. TimeRangePicker 时间范围选择器

**功能特性:**
- 预设时间范围
- 自定义时间选择
- 日期验证
- 响应式设计

**Props:**
```typescript
interface Props {
  startTime?: number;    // 开始时间戳
  endTime?: number;      // 结束时间戳
  disabled?: boolean;    // 是否禁用
}
```

**Events:**
```typescript
interface Emits {
  change: [startTime: number, endTime: number];
  apply: [startTime: number, endTime: number];
}
```

**使用示例:**
```vue
<TimeRangePicker
  :start-time="startTime"
  :end-time="endTime"
  @change="handleTimeChange"
  @apply="handleTimeApply"
/>
```

### 2. SpanTree Span 树形组件

**功能特性:**
- 递归树形结构
- 展开/折叠控制
- 搜索高亮
- 响应式设计

**Props:**
```typescript
interface Props {
  spans: Span[];         // Span 数据
  trace: Trace;          // 链路信息
}
```

**Events:**
```typescript
interface Emits {
  'span-click': [span: Span];
  'expand': [spanId: string];
  'collapse': [spanId: string];
}
```

**使用示例:**
```vue
<SpanTree
  :spans="traceDetail.spans"
  :trace="currentTrace"
  @span-click="handleSpanClick"
  ref="spanTreeRef"
/>
```

### 3. TimelineView 时间线组件

**功能特性:**
- 时间轴展示
- 服务分组显示
- 缩放控制
- 交互式操作

**Props:**
```typescript
interface Props {
  spans: Span[];         // Span 数据
  trace: Trace;          // 链路信息
}
```

**Events:**
```typescript
interface Emits {
  'span-click': [span: Span];
}
```

## 状态管理

### Trace Store

**状态结构:**
```typescript
interface TraceStore {
  // 基础状态
  loading: boolean;
  traceList: TraceListItem[];
  currentTrace: Trace | null;
  traceDetail: TraceDetailResponse | null;
  
  // 分页信息
  total: number;
  page: number;
  pageSize: number;
  
  // 查询参数
  queryParams: QueryTraceRequest;
}
```

**主要方法:**
```typescript
// 查询操作
fetchTraceList(): Promise<TraceListResponse>;
fetchTraceDetail(traceId: string): Promise<TraceDetailResponse>;
searchTraces(searchText: string): Promise<TraceListResponse>;

// 参数设置
setQueryParams(params: Partial<QueryTraceRequest>): void;
setTimeRange(startTime: number, endTime: number): void;
setServiceFilter(serviceName?: string): void;
setStatusFilter(status?: string): void;

// 分页控制
setPage(page: number): void;
setPageSize(pageSize: number): void;

// 数据清理
clearCurrentTrace(): void;
clearTraceList(): void;
```

## 性能优化

### 1. 虚拟滚动

对于大数据量的列表，使用虚拟滚动技术：

```typescript
import { VirtualScroller } from '@/utils/performance';

const virtualScroller = new VirtualScroller(
  items,
  itemHeight,
  containerHeight
);

// 滚动时更新可见项
const handleScroll = (scrollTop: number) => {
  virtualScroller.onScroll(scrollTop);
  const visibleItems = virtualScroller.getVisibleItems();
  // 渲染可见项
};
```

### 2. 图表优化

使用批量渲染和数据采样：

```typescript
import { ChartOptimizer } from '@/utils/performance';

const chartOptimizer = ChartOptimizer.getInstance();

// 批量渲染
chartOptimizer.batchRender(() => {
  chart.setOption(option);
});

// 数据采样
const sampledData = ChartOptimizer.sampleData(rawData, 1000);
```

### 3. 缓存管理

实现智能缓存策略：

```typescript
import { CacheManager } from '@/utils/performance';

const cache = new CacheManager<string, any>(100, 5 * 60 * 1000);

// 缓存数据
cache.set('trace:123', traceData);

// 获取缓存
const cached = cache.get('trace:123');
```

### 4. 防抖和节流

优化用户输入和事件处理：

```typescript
import { debounce, throttle } from '@/utils/performance';

// 防抖搜索
const debouncedSearch = debounce(handleSearch, 300);

// 节流滚动
const throttledScroll = throttle(handleScroll, 16);
```

## 测试策略

### 1. 单元测试

**测试覆盖范围:**
- Store 状态管理
- 工具函数
- 计算属性
- 事件处理

**测试示例:**
```typescript
describe('Trace Store', () => {
  it('should fetch trace list successfully', async () => {
    const store = useTraceStore();
    const mockResponse = { traces: [], total: 0 };
    
    vi.mocked(traceApi.listTraces).mockResolvedValue(mockResponse);
    
    const result = await store.fetchTraceList();
    expect(result).toEqual(mockResponse);
  });
});
```

### 2. 组件测试

**测试覆盖范围:**
- 组件渲染
- Props 传递
- 事件触发
- 用户交互

**测试示例:**
```typescript
describe('TimeRangePicker', () => {
  it('should emit change event when preset is selected', async () => {
    const wrapper = mount(TimeRangePicker);
    const presetButton = wrapper.find('button:contains("最近24小时")');
    
    await presetButton.trigger('click');
    
    expect(wrapper.emitted('change')).toBeTruthy();
  });
});
```

### 3. 集成测试

**测试覆盖范围:**
- 页面流程
- API 集成
- 路由导航
- 状态同步

## 开发规范

### 1. 代码风格

- 使用 TypeScript 严格模式
- 遵循 Vue 3 组合式 API 最佳实践
- 组件命名使用 PascalCase
- 文件命名使用 kebab-case
- 使用 ESLint + Prettier 保持代码一致性

### 2. 组件设计原则

- 单一职责原则
- 可复用性
- 可测试性
- 响应式设计
- 无障碍访问

### 3. 性能考虑

- 合理使用计算属性和监听器
- 避免不必要的重渲染
- 使用 v-memo 优化列表渲染
- 实现虚拟滚动处理大数据
- 图表数据采样和批量渲染

### 4. 错误处理

- 统一的错误边界处理
- API 错误状态管理
- 用户友好的错误提示
- 降级处理策略

## 部署和构建

### 1. 开发环境

```bash
# 安装依赖
npm install

# 启动开发服务器
npm run dev

# 运行测试
npm run test

# 代码检查
npm run lint
```

### 2. 生产构建

```bash
# 构建生产版本
npm run build

# 预览构建结果
npm run preview

# 类型检查
npm run type-check
```

### 3. 环境配置

```typescript
// .env.development
VITE_API_BASE_URL=http://localhost:8080
VITE_APP_TITLE=链路追踪系统 (开发)

// .env.production
VITE_API_BASE_URL=https://api.example.com
VITE_APP_TITLE=链路追踪系统
```

## 常见问题

### 1. 大数据量渲染卡顿

**解决方案:**
- 使用虚拟滚动
- 实现分页加载
- 数据采样和聚合
- Web Workers 处理

### 2. 图表性能问题

**解决方案:**
- 批量渲染
- 数据采样
- 按需加载
- 内存管理

### 3. 状态管理复杂

**解决方案:**
- 模块化 Store
- 计算属性优化
- 异步操作处理
- 状态持久化

## 扩展功能

### 1. 实时数据更新

- WebSocket 连接
- 服务端推送
- 增量更新
- 状态同步

### 2. 高级搜索

- 全文搜索
- 模糊匹配
- 搜索建议
- 搜索历史

### 3. 数据导出

- CSV 导出
- JSON 导出
- PDF 报告
- 图表导出

### 4. 移动端适配

- 响应式设计
- 触摸手势
- 移动端优化
- PWA 支持

## 贡献指南

### 1. 开发流程

1. Fork 项目
2. 创建功能分支
3. 编写代码和测试
4. 提交 Pull Request
5. 代码审查
6. 合并到主分支

### 2. 代码审查要点

- 功能完整性
- 代码质量
- 测试覆盖
- 性能影响
- 安全性考虑

### 3. 文档更新

- 更新开发指南
- 添加 API 文档
- 更新组件说明
- 维护变更日志

## 联系方式

- 项目维护者: [维护者姓名]
- 邮箱: [邮箱地址]
- 项目仓库: [仓库地址]
- 问题反馈: [Issues 地址]

---

*最后更新时间: 2024年12月*
