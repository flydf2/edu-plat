# 全局模拟API使用指南

## 概述

本项目为前端API提供了完整的模拟数据支持，包括面试、位置、交易等核心功能模块。通过环境变量控制，可以灵活切换真实API和模拟API。

## 支持的模拟API模块

### 1. 面试API (interview-mock.ts)
- **接口列表**:
  - 创建面试安排
  - 获取我的面试列表
  - 获取面试详情
  - 更新面试时间
  - 开始面试
  - 完成面试
  - 取消面试
  - 获取腾讯会议Token

### 2. 位置API (location-mock.ts)
- **接口列表**:
  - 地址解析为坐标
  - 坐标解析为地址
  ��� 计算距离
  - 验证签到位置
  - 搜索附近项目
  - 获取热门地区

### 3. 交易API (transaction-mock.ts)
- **接口列表**:
  - 创建交易
  - 获取我的交易列表
  - 获取交易详情
  - 更新交易状态
  - 签到
  - 生成验证码
  - 验证课程完成
  - 取消交易
  - 获取签到记录
  - 提交评价
  - 获取交易统计
  - 检查教师发布资格
  - 获取收入记录
  - 申请提现
  - 获取交易历史记录

## 使用方法

### 1. 启用模拟数据

#### 开发环境
在 `.env.development` 文件中设置：
```bash
VITE_USE_MOCK=true
```

#### 生产环境
在 `.env.production` 文件中设置：
```bash
VITE_USE_MOCK=false
```

### 2. 在代码中使用

#### 方式一：使用包装API（推荐）
```typescript
// 使用包装后的API，自动根据环境变量切换
import interviewAPI from '@/api/interview-mock'
import locationAPI from '@/api/location-mock'
import transactionAPI from '@/api/transaction-mock'

// 创建面试
const interview = await interviewAPI.createInterview({
  transaction_id: 1,
  scheduled_time: '2024-01-15T14:00:00Z',
  duration: 60,
  platform: 'tencent_meeting'
})

// 计算距离
const distance = await locationAPI.calculateDistance({
  origin: { lat: 39.9042, lng: 116.4074 },
  destination: { lat: 39.9142, lng: 116.4174 },
  mode: 'driving'
})

// 获取交易列表
const transactions = await transactionAPI.getMyTransactions({
  page: 1,
  pageSize: 10,
  status: 'in_progress'
})
```

#### 方式二：直接使用模拟API
```typescript
// 直接使用模拟API（调试用）
import { interviewAPIMock } from '@/api/mock'

// 强制使用模拟数据
const interview = await interviewAPIMock.createInterview(params)
```

### 3. 自定义模拟数据

#### 修改模拟数据
编辑对应模块的模拟数据文件：
- `frontend/src/api/mock/interview-mock.ts`
- `frontend/src/api/mock/location-mock.ts`
- `frontend/src/api/mock/transaction-mock.ts`

#### 添加新的模拟数据
1. 在 `frontend/src/api/mock/` 目录下创建新的模拟文件
2. 在 `frontend/src/api/mock/index.ts` 中导出
3. 创建对应的包装文件

## 模拟数据特性

### 1. 真实的数据结构
所有模拟数据都严格按照TypeScript接口定义，确保数据结构的一致性。

### 2. 模拟网络延迟
每个API调用都添加了随机延迟（300-1000ms），模拟真实网络环境。

### 3. 动态数据生成
- 随机生成ID和时间戳
- 根据参数过滤返回数据
- 支持分页查询

### 4. 错误处理
模拟了常见的错误场景：
- 资源不存在
- 参数验证失败
- 权限不足

## 调试技巧

### 1. 浏览器控制台调试
```javascript
// 在浏览器控制台直接调用模拟API
await window.api.interview.getMyInterviews({page: 1, pageSize: 10})
```

### 2. 网络面板查看
模拟API的响应会显示在浏览器的Network面板中，包含完整的响应头和时间信息。

### 3. 日志调试
在模拟API中添加console.log可以查看详细的调用信息：
```typescript
console.log('[Mock API] 调用接口:', 'createInterview', params)
```

## 文件结构

```
frontend/src/api/
├── mock/
│   ├── index.ts              # 模拟API统一导出
│   ├── interview-mock.ts     # 面试模拟数据
│   ├── location-mock.ts      # 位置模拟数据
│   └── transaction-mock.ts   # 交易模拟数据
├── interview-mock.ts         # 面试API包装
├── location-mock.ts          # 位置API包装
└── transaction-mock.ts       # 交易API包装
```

## 最佳实践

### 1. 开发阶段
- 启用模拟数据加速开发
- 使用真实接口进行最终测试
- 定期同步接口变更

### 2. 测试阶段
- 使用模拟数据进行单元测试
- 使用真实API进行集成测试
- 验证数据格式一致性

### 3. 生产环境
- 确保关闭模拟数据
- 配置正确的API地址
- 添加错误监控

## 注意事项

1. **数据一致性**：模拟数据可能与真实API存在差异，最终以真实API为准
2. **性能考虑**：模拟数据在浏览器中运行，大量数据可能影响性能
3. **安全限制**：模拟数据不包含敏感信息，避免泄露真实业务数据
4. **版本同步**：当真实API变更时，需要同步更新模拟数据

## 技术支持

如需要添加新的模拟API或修改现有功能，请联系开发团队获取支持。