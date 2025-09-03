# Trace Service 前端系统

一个基于Vue3的链路追踪数据展示前端系统，用于展示trace-service的链路追踪数据，支持统计分析和链路查询功能。

## 功能特性

### 🎯 统计分析功能
- **维度**: service_name（服务名称）
- **时间**: 按天统计
- **指标**: 
  - PV（页面浏览量/请求量）
  - UV（独立用户数/服务调用次数）
  - 响应时间分布
  - 成功率/错误率

### 🔍 链路查询功能
- 支持按traceId查询完整链路信息
- 展示span树形结构
- 显示每个span的详细信息

### 🎨 可视化展示
- 不同响应时间用不同颜色标识
- 不同service_name用不同颜色区分
- 图表展示统计数据
- 链路图展示调用关系

## 技术栈

- **前端框架**: Vue 3 + TypeScript
- **构建工具**: Vite
- **UI组件库**: Element Plus
- **图表库**: ECharts
- **状态管理**: Pinia
- **路由管理**: Vue Router
- **样式**: SCSS
- **HTTP客户端**: Axios

## 项目结构

```
frontend-trace/
├── docs/                    # 文档目录
│   ├── api-documentation.md # API文档
│   ├── data-objects.md      # 数据对象类型定义
│   └── development-plan.md  # 开发计划
├── src/
│   ├── components/          # 通用组件
│   │   └── common/         # 基础组件
│   ├── views/              # 页面组件
│   │   ├── Dashboard.vue   # 统计仪表板
│   │   ├── TraceList.vue   # 链路列表
│   │   ├── TraceDetail.vue # 链路详情
│   │   └── ServiceTopology.vue # 服务拓扑
│   ├── api/                # API接口
│   │   ├── http.ts         # HTTP客户端配置
│   │   ├── trace.ts        # 链路相关API
│   │   └── analytics.ts    # 统计分析API
│   ├── stores/             # 状态管理
│   │   ├── trace.ts        # 链路相关状态
│   │   └── analytics.ts    # 统计分析状态
│   ├── utils/              # 工具函数
│   │   ├── time.ts         # 时间处理
│   │   ├── color.ts        # 颜色管理
│   │   └── format.ts       # 数据格式化
│   ├── types/              # 类型定义
│   ├── router/             # 路由配置
│   ├── assets/             # 静态资源
│   ├── styles/             # 全局样式
│   ├── App.vue             # 主应用组件
│   └── main.ts             # 应用入口
├── package.json
├── vite.config.ts
├── tsconfig.json
└── index.html
```

## 快速开始

### 环境要求

- Node.js >= 18.0.0
- npm >= 8.0.0

### 安装依赖

```bash
cd frontend-trace
npm install
```

### 环境配置

复制环境变量文件：

```bash
cp env.example .env
```

修改 `.env` 文件中的配置：

```env
VITE_APP_TITLE=Trace Service 前端系统
VITE_API_BASE_URL=http://localhost:8097
VITE_TRACE_SERVICE_URL=http://localhost:8097
```

### 启动开发服务器

```bash
npm run dev
```

访问 http://localhost:3000

### 构建生产版本

```bash
npm run build
```

### 预览生产版本

```bash
npm run preview
```

## 开发指南

### 代码规范

- 使用TypeScript进行类型检查
- 使用ESLint进行代码质量检查
- 使用Prettier进行代码格式化

### 组件开发

- 使用Vue 3 Composition API
- 组件命名使用PascalCase
- 文件命名使用kebab-case

### 状态管理

- 使用Pinia进行状态管理
- 按功能模块划分store
- 使用组合式API风格

### API调用

- 统一的HTTP客户端配置
- 请求拦截器和响应处理
- 错误处理和重试机制

## 部署说明

### 构建配置

项目使用Vite进行构建，支持：

- 代码分割和懒加载
- 静态资源优化
- 环境变量配置
- 代理配置

### 部署流程

1. 构建项目：`npm run build`
2. 上传dist目录到Web服务器
3. 配置Nginx或其他Web服务器
4. 配置API代理

### Nginx配置示例

```nginx
server {
    listen 80;
    server_name your-domain.com;
    root /path/to/dist;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }

    location /api {
        proxy_pass http://localhost:8097;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

## 功能模块

### 1. 统计仪表板 (Dashboard)

- 时间范围选择
- 概览统计卡片
- PV/UV趋势图
- 服务分布图
- 响应时间分布图
- 成功率趋势图
- 服务统计表格

### 2. 链路列表 (TraceList)

- 链路列表展示
- 搜索和筛选
- 分页功能
- 排序功能

### 3. 链路详情 (TraceDetail)

- 链路基本信息
- Span树形结构
- 时间轴展示
- 性能指标

### 4. 服务拓扑 (ServiceTopology)

- 服务依赖关系图
- 调用链路可视化
- 性能指标展示

## API接口

### 基础信息

- **服务地址**: `http://localhost:8097`
- **API版本**: `v1`
- **认证方式**: JWT Bearer Token

### 主要接口

- `GET /api/v1/traces` - 查询链路列表
- `GET /api/v1/traces/{traceId}` - 获取链路详情
- `GET /api/v1/analytics/statistics` - 获取统计信息
- `GET /api/v1/analytics/services` - 获取服务统计
- `GET /api/v1/analytics/topology` - 获取服务拓扑

详细API文档请参考 `docs/api-documentation.md`

## 开发计划

### 第一阶段：项目初始化 (1-2天)
- [x] 创建Vue3 + TypeScript项目
- [x] 配置开发环境
- [x] 安装依赖包
- [x] 配置路由和状态管理
- [x] 创建基础布局组件

### 第二阶段：核心功能开发 (5-7天)
- [x] API接口层
- [x] 统计分析页面
- [x] 链路查询功能

### 第三阶段：可视化优化 (3-4天)
- [ ] 颜色系统
- [ ] 图表优化
- [ ] 链路图优化

### 第四阶段：测试和优化 (2-3天)
- [ ] 单元测试
- [ ] 集成测试
- [ ] 性能优化
- [ ] 用户体验优化

## 贡献指南

1. Fork项目
2. 创建功能分支
3. 提交代码
4. 创建Pull Request

## 许可证

MIT License

## 联系方式

如有问题或建议，请提交Issue或联系开发团队。
