# 任务管理页面UI优化记录

## 优化目标
将 `TaskManagement.vue` 页面的风格与 `Orders.vue` 保持一致，提升用户体验和视觉一致性。

## 主要优化内容

### 1. 学科和年级显示优化
- **学科显示**：将英文代码转换为中文名称显示
  - `chinese` → 语文
  - `math` → 数学
  - `english` → 英语
  - `physics` → 物理
  - `chemistry` → 化学
  - `biology` → 生物
  - `history` → 历史
  - `geography` → 地理
  - `politics` → 政治

- **年级显示**：将英文代码转换为中文名称显示
  - `primary_school/primary` → 小学
  - `middle_school/junior` → 初中
  - `high_school/senior` → 高中
  - `university` → 大学

### 2. 数据结构优化
- 更新学科选择器数据结构，从简单数组改为对象数组：
  ```typescript
  // 优化前
  const subjects = ['语文', '数学', '英语', ...]
  
  // 优化后
  const subjects = [
    { label: '语文', value: 'chinese' },
    { label: '数学', value: 'math' },
    { label: '英语', value: 'english' },
    ...
  ]
  ```

### 3. 页面风格统一
- **背景色**：统一使用 `#f5f7fa` 背景色
- **卡片样式**：移除边框，添加阴影效果，圆角设计
- **统计卡片**：使用网格布局，统一卡片样式
- **颜色方案**：统一使用 `#1890ff` 作为主要强调色

### 4. 样式类优化
- 添加 `stats-grid` 类实现统计卡片的网格布局
- 优化 `stat-card` 样式，添加阴影和圆角
- 统一 `stat-number` 和 `stat-label` 的样式
- 优化筛选区域和分页区域的间距

## 技术实现

### 格式化函数
```typescript
// 格式化学科名称
const formatSubject = (subject: string) => {
  switch (subject) {
    case 'chinese': return '语文'
    case 'math': return '数学'
    // ... 其他映射
  }
}

// 格式化年级名称
const formatGrade = (grade: string) => {
  switch (grade) {
    case 'primary_school': return '小学'
    case 'middle_school': return '初中'
    // ... 其他映射
  }
}
```

### 模板更新
```vue
<!-- 学科列 -->
<el-table-column prop="subject" label="学科" min-width="100" width="100">
  <template #default="scope">
    <span>{{ formatSubject(scope.row.subject) }}</span>
  </template>
</el-table-column>

<!-- 年级列 -->
<el-table-column prop="grade" label="年级" min-width="100" width="100">
  <template #default="scope">
    <span>{{ formatGrade(scope.row.grade) }}</span>
  </template>
</el-table-column>
```

## 优化效果
1. **用户体验提升**：学科和年级显示为中文，更易理解
2. **视觉一致性**：页面风格与 `Orders.vue` 保持一致
3. **界面美观性**：统一的卡片样式和颜色方案
4. **布局优化**：统计卡片使用网格布局，更加整齐美观

## 修改文件
- `src/views/task/teacher/TaskManagement.vue`

## 修改时间
2025年1月

## 注意事项
- 保持了原有的功能逻辑不变
- 只优化了UI显示和样式
- 学科和年级的筛选功能正常工作
- 响应式布局保持兼容
