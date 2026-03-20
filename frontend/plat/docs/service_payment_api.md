# Payment 模块 API 接口整理

## 1. 概览

本文档整理了 Payment 模块（支付付款管理）所需的 API 接口，包括接口名称、URL、方法、参数和返回值等信息。

## 2. 接口列表

### 2.1 获取交易统计数据

**接口名称**：获取交易统计数据
**URL**：`/api/v1/transactions/stats`
**方法**：GET
**参数**：
| 参数名 | 类型 | 描述 | 是否必填 |
| --- | --- | --- | --- |
| role | string | 角色（可选，teacher/student） | 否 |
| period | string | 时间段（可选，week/month/year） | 否 |

**返回值**：
```typescript
interface TransactionStats {
  total_transactions: number;     // 总交易数
  completed_transactions: number;  // 已完成交易数
  cancelled_transactions: number;  // 已取消交易数
  total_income: number;            // 总收入
  success_rate: number;            // 成功率
  average_rating: number;          // 平均评分
}
```

**用途**：用于 Payment 页面的概览部分，显示总收入、总交易数、已完成交易数和交易成功率。

### 2.2 获取交易记录列表

**接口名称**：获取教师交易列表
**URL**：`/api/v1/transactions/teacher`
**方法**：GET
**参数**：
| 参数名 | 类型 | 描述 | 是否必填 |
| --- | --- | --- | --- |
| page | number | 当前页码 | 是 |
| pageSize | number | 每页数量 | 是 |
| keyword | string | 搜索关键词（交易ID/用户） | 否 |
| status | string | 交易状态 | 否 |
| startDate | string | 开始日期 | 否 |
| endDate | string | 结束日期 | 否 |
| sort | string | 排序字段 | 否 |
| order | string | 排序方向（asc/desc） | 否 |

**返回值**：
```typescript
{
  list: Transaction[];  // 交易列表
  total: number;        // 总记录数
}
```

**用途**：用于 Payment 页面的交易记录表格，支持分页、搜索和筛选。

### 2.3 获取交易详情

**接口名称**：获取交易详情
**URL**：`/api/v1/transactions/{id}`
**方法**：GET
**参数**：
| 参数名 | 类型 | 描述 | 是否必填 |
| --- | --- | --- | --- |
| id | number | 交易ID | 是 |

**返回值**：
```typescript
interface Transaction {
  id: number;                   // 交易ID
  task_id: number;              // 任务ID
  teacher_id: number;           // 教师ID
  student_id: number;           // 学生ID
  status: TransactionStatus;    // 交易状态
  interview_required: boolean;  // 是否需要面试
  interview_id?: number;        // 面试ID
  schedule: TransactionSchedule; // 交易日程
  price: TransactionPrice;      // 交易价格
  verification_code?: string;   // 验证码
  checkin_records: CheckinRecord[]; // 签到记录
  created_at: string;           // 创建时间
  updated_at: string;           // 更新时间
  task: Task;                   // 任务信息
  teacher: UserInfo;            // 教师信息
  student: UserInfo;            // 学生信息
}
```

**用途**：用于 Payment 页面的交易详情对话框，显示交易的详细信息和签到记录。

## 3. 数据结构

### 3.1 交易状态（TransactionStatus）

```typescript
enum TransactionStatus {
  CONFIRMED = 'confirmed',           // 已确认
  INTERVIEW_PENDING = 'interview_pending', // 面试待确认
  INTERVIEW_COMPLETED = 'interview_completed', // 面试已完成
  IN_PROGRESS = 'in_progress',       // 进行中
  COMPLETED = 'completed',           // 已完成
  CANCELLED = 'cancelled'            // 已取消
}
```

### 3.2 支付状态（PaymentStatus）

```typescript
enum PaymentStatus {
  PENDING = 'pending',    // 待支付
  PAID = 'paid',          // 已支付
  REFUNDED = 'refunded'   // 已退款
}
```

### 3.3 签到状态（CheckinStatus）

```typescript
enum CheckinStatus {
  SUCCESS = 'success',    // 成功
  FAILED = 'failed'       // 失败
}
```

### 3.4 交易价格（TransactionPrice）

```typescript
interface TransactionPrice {
  amount: number;            // 金额
  payment_status: PaymentStatus; // 支付状态
}
```

### 3.5 交易位置（TransactionLocation）

```typescript
interface TransactionLocation {
  address: string;      // 地址
  latitude: number;     // 纬度
  longitude: number;    // 经度
}
```

### 3.6 交易日程（TransactionSchedule）

```typescript
interface TransactionSchedule {
  start_time: string;                // 开始时间
  end_time: string;                  // 结束时间
  location: TransactionLocation;     // 位置
}
```

### 3.7 签到记录（CheckinRecord）

```typescript
interface CheckinRecord {
  id: number;              // 签到ID
  transaction_id: number;  // 交易ID
  user_id: number;         // 用户ID
  user_type: Role;         // 用户类型（teacher/student）
  checkin_time: string;    // 签到时间
  location: { latitude: number, longitude: number }; // 签到位置
  status: CheckinStatus;   // 签到状态
}
```

## 4. 调用示例

### 4.1 获取交易统计数据

```typescript
const res = await transactionAPI.getTransactionStats({});
totalIncome.value = res.data.total_income;
totalTransactions.value = res.data.total_transactions;
completedTransactions.value = res.data.completed_transactions;
successRate.value = Math.round(res.data.success_rate * 100);
```

### 4.2 获取交易记录列表

```typescript
const params = {
  page: transactionPage.value.current,
  pageSize: transactionPage.value.size,
  status: transactionStatus.value as TransactionStatus | undefined,
  keyword: searchKeyword.value,
  startDate: dateRange.value[0],
  endDate: dateRange.value[1]
};

const res = await transactionAPI.getTeacherTransactions(params);
transactionsData.value = res.data.list;
transactionTotal.value = res.data.total;
```

### 4.3 获取交易详情

```typescript
const res = await transactionAPI.getTransactionDetail(id);
transactionDetail.value = res.data;
```

## 5. 注意事项

1. 所有 API 调用都需要在登录状态下进行，需要携带有效的认证令牌。
2. 分页参数 `page` 和 `pageSize` 是必填的，用于控制返回数据的数量。
3. 搜索关键词 `keyword` 可以搜索交易ID或用户名称。
4. 日期范围参数 `startDate` 和 `endDate` 用于筛选特定时间段的交易。
5. 交易详情接口会返回完整的交易信息，包括关联的任务、教师、学生和签到记录等。
