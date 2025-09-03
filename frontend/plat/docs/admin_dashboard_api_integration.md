# 管理员仪表板API集成记录

## 修改目的
将管理员仪表板页面中的硬编码测试数据替换为通过API获取的真实数据，提高数据的实时性和准确性。

## 修改内容

### 1. 导入API模块
添加了必要的API模块导入，包括用户、课程和订单相关API：
```typescript
import { userAPI } from '@/api/user'
import { courseAPI } from '@/api/course'
import { orderAPI } from '@/api/order'
```

### 2. 重构数据获取逻辑
- 创建了`fetchStatsData`函数，用于获取统计数据（用户总数、课程总数、订单总数和总交易额）
- 创建了`fetchRecentOrders`函数，用于获取最近订单数据
- 创建了`fetchChartData`函数，用于获取图表数据

### 3. 替换测试数据
- 将统计数据`stats`初始值设置为0
- 清空了`recentOrders`数组
- 创建了`activityData`和`userTypeData`引用，用于存储图表数据

### 4. 修改图表初始化
更新了图表初始化函数，使用从API获取的数据填充图表

### 5. 更新组件挂载逻辑
修改了`onMounted`钩子函数，在组件挂载时调用数据获取函数

## 使用的API接口

1. **用户API**
   - `getUserList`: 获取用户列表，用于统计用户总数
   - `getUserInfo`: 获取用户详情，用于获取学生信息
   - `getTeacherInfo`: 获取教师信息，用于获取教师详情

2. **课程API**
   - `getCourseList`: 获取课程列表，用于统计课程总数
   - `getCourseDetail`: 获取课程详情，用于获取订单中的课程信息

3. **订单API**
   - `getOrderList`: 获取订单列表，用于统计订单总数和获取最近订单

## 模拟数据说明
由于部分API功能限制（如获取上月数据），以下数据暂时使用模拟值：
- 上月用户总数 = 本月用户总数 * 0.85
- 上月课程总数 = 本月课程总数 * 0.92
- 上月订单总数 = 本月订单总数 * 0.87
- 平台活跃度趋势数据仍使用模拟数据

## 验证结果
- 统计卡片数据能够从API获取并正确显示
- 最近订单表格能够展示真实的订单数据
- 用户类型分布图表能够根据实际用户数据动态生成
- 图表数据能够正确渲染

## 待改进事项
1. 完善API接口，支持时间范围查询，以便获取准确的上月数据
2. 添加加载状态和错误处理，提高用户体验
3. 优化数据获取性能，减少不必要的API调用
4. 完善图表数据的API支持，替换模拟数据

## 修改文件
- `/System/Volumes/Data/webcode/service-edt-plat/frontend/src/views/admin/Dashboard.vue`

## 修改时间
${new Date().toLocaleString()}