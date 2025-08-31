# 任务创建表单提交修复记录

## 修复时间
2024年12月30日

## 修复内容
修复了 `CreateTask.vue` 文件中表单提交时部分字段缺失的问题，确保所有表单信息都被正确提交。

## 问题描述
在表单提交时，以下字段没有被包含在提交数据中：
- `schedule_type` - 课时安排类型
- `frequency` - 授课频率
- `weekdays` - 每周授课日
- `total_hours` - 预计总课时
- `location_type` - 教学地点类型
- `materials` - 上传资料

## 修复方案
重构了 `submitForm` 函数中的 `formData` 构建逻辑，按功能分组组织数据：

### 基本信息
- title, task_type, teach_type, course_type, subject, level, grade, description, student_count

### 时间安排
- schedule_type, frequency, weekdays, duration, total_hours

### 时间范围
- available_time (包含 start_date 和 end_date)

### 位置信息
- location_type, location (包含 address, latitude, longitude, radius)

### 价格信息
- price_type, price (包含 amount 和 unit), payment_methods

### 教学信息
- objectives, teaching_methods, commitments

### 其他信息
- materials

### 兼容性字段
保留了原有的 `requirements` 和 `schedule` 字段结构，确保向后兼容。

## 修改文件
- `src/views/task/teacher/CreateTask.vue`

## 修改行数
- 第 670-720 行

## 测试建议
1. 填写完整的任务创建表单
2. 提交表单并检查网络请求
3. 验证所有字段都被正确发送到后端
4. 检查后端接收到的数据完整性

## 注意事项
- 保持了向后兼容性，不影响现有API调用
- 所有表单字段现在都会被提交
- 数据结构更加清晰和有条理
- 支付方式字段已添加去重逻辑，避免重复数据

## 后续修复
### 支付方式去重修复
**修复时间**: 2024年12月30日  
**修复内容**: 在 `payment_methods` 字段添加去重逻辑，使用 `Array.from(new Set())` 去除重复项，并使用 `filter(Boolean)` 过滤空值。  
**修复位置**: `src/views/task/teacher/CreateTask.vue` 第 700 行左右

### 教学地点单选按钮值匹配修复
**修复时间**: 2024年12月30日  
**修复内容**: 修复了教学地点单选按钮的 `label` 值与 `v-model` 绑定值不匹配的问题。将单选按钮的 `label` 改为英文值（`offline`、`online`、`both`），并在标签内显示中文文本。  
**修复位置**: `src/views/task/teacher/CreateTask.vue` 第 250-256 行  
**修复前**: `label="线下教学"` 导致值不匹配  
**修复后**: `label="offline">线下教学</el-radio>` 值匹配且显示中文

### preferred_times 字段数据结构重构
**修复时间**: 2024年12月30日  
**修复内容**: 将 `weekdays` 字段重构为 `preferred_times` 字段，支持更灵活的时间安排配置，包含日期和具体时间范围。  
**修复位置**: `src/views/task/teacher/CreateTask.vue` 多处  
**新数据结构**: 
```json
[
  {"day": "周六", "time": ["14:00", "17:00"]}, 
  {"day": "周日", "time": ["09:00", "12:00"]}
]
```

#### 主要修改内容：
1. **表单组件**: 将复选框组改为动态时间槽配置，支持添加/删除时间安排
2. **数据结构**: `weekdays: []` → `preferred_times: [{ day: "周六", time: ["14:00", "17:00"] }]`
3. **时间选择器**: 添加时间范围选择器，支持开始时间和结束时间
4. **自动填充数据**: 更新所有自动填充函数使用新的数据结构
5. **数据加载**: 添加向后兼容逻辑，支持旧格式数据自动转换
6. **样式优化**: 添加美观的时间槽显示样式，支持悬停效果

#### 功能特性：
- 支持多个时间段的配置
- 每个时间段包含日期和具体时间范围
- 动态添加/删除时间段
- 时间选择器支持范围选择
- 美观的UI界面，支持悬停效果
- 向后兼容旧数据格式

### 相关页面展示逻辑更新
**更新时间**: 2024年12月30日  
**更新内容**: 更新了所有相关页面的展示逻辑，以适应新的 `preferred_times` 数据结构。  

#### 更新的页面：
1. **`TaskDetail.vue` (教师版)**: 更新每周授课日显示逻辑，支持新数据结构
2. **`TaskDetail.vue` (通用版)**: 更新首选时间显示逻辑，支持新数据结构  
3. **`TaskMarket.vue`**: 更新日程格式化函数，兼容新旧数据格式
4. **`TaskSearchResult.vue`**: 更新日程格式化函数，兼容新旧数据格式

#### 主要更新内容：
- **数据结构兼容**: 支持新格式 `{ day: "周六", time: ["14:00", "17:00"] }` 和旧格式字符串数组
- **显示逻辑优化**: 时间信息展示更加清晰，包含日期和具体时间范围
- **向后兼容**: 确保旧数据格式仍然能正常显示
- **样式优化**: 添加了时间槽显示的样式支持

#### 新数据格式示例：
```json
"preferred_times": [
  {"day": "周六", "time": ["14:00", "17:00"]}, 
  {"day": "周日", "time": ["09:00", "12:00"]}
]
```

#### 显示效果：
- **旧格式**: "周六下午、周日上午"
- **新格式**: "周六 14:00-17:00、周日 09:00-12:00"

### 页面显示优化 - 中文显示支持
**更新时间**: 2024年12月30日  
**更新内容**: 优化了 `TaskDetail.vue` (教师版) 页面的显示效果，添加了学科和年级的中文显示支持。  

#### 主要更新：
1. **学科显示**: 添加了 `formatSubject` 函数，将英文代码转换为中文显示
   - `chinese` → `语文`
   - `math` → `数学`
   - `english` → `英语`
   - `physics` → `物理`
   - `chemistry` → `化学`
   - `biology` → `生物`
   - `history` → `历史`
   - `geography` → `地理`
   - `politics` → `政治`

2. **年级显示**: 添加了 `formatGrade` 函数，将英文代码转换为中文显示
   - `grade1` → `小学一年级`
   - `grade2` → `小学二年级`
   - `grade3` → `小学三年级`
   - `grade4` → `小学四年级`
   - `grade5` → `小学五年级`
   - `grade6` → `小学六年级`
   - `grade7` → `初中一年级`
   - `grade8` → `初中二年级`
   - `grade9` → `初中三年级`
   - `grade10` → `高中一年级`
   - `grade11` → `高中二年级`
   - `grade12` → `高中三年级`
   - `university` → `大学及以上`
   - `adult` → `成人教育`

#### 显示效果对比：
- **修改前**: 学科显示为 `math`，年级显示为 `grade10`
- **修改后**: 学科显示为 `数学`，年级显示为 `高中一年级`

#### 技术实现：
- 使用映射表（Map）实现英文到中文的转换
- 保持向后兼容性，未知值仍显示原值
- 函数类型安全，使用 TypeScript 类型约束

### 全站页面中文显示统一
**更新时间**: 2024年12月30日  
**更新内容**: 为所有任务相关页面添加了学科和年级的中文显示支持，实现全站显示的一致性。  

#### 更新的页面：
1. **`TaskDetail.vue` (通用版)**:
   - 更新了 `getGradeText` 函数，添加了完整的年级映射
   - 支持从 `grade1` 到 `grade12` 以及 `university` 和 `adult` 的完整映射

2. **`TaskMarket.vue`**:
   - 添加了 `getSubjectText` 和 `getGradeText` 函数
   - 更新了教师任务和学生任务列表的显示逻辑
   - 学科和年级现在都显示为中文

3. **`TaskSearchResult.vue`**:
   - 添加了 `getSubjectText` 和 `getGradeText` 函数
   - 更新了搜索结果页面的显示逻辑
   - 保持与其他页面的显示一致性

#### 统一的映射规则：
**学科映射**:
- `chinese` → `语文`
- `math` → `数学`
- `english` → `英语`
- `physics` → `物理`
- `chemistry` → `化学`
- `biology` → `生物`
- `history` → `历史`
- `geography` → `地理`
- `politics` → `政治`

**年级映射**:
- `grade1-6` → `小学一年级-小学六年级`
- `grade7-9` → `初中一年级-初中三年级`
- `grade10-12` → `高中一年级-高中三年级`
- `university` → `大学及以上`
- `adult` → `成人教育`
- `primary_school` → `小学`
- `middle_school` → `初中`
- `high_school` → `高中`

#### 实现效果：
- **全站一致性**: 所有页面的学科和年级显示风格统一
- **用户友好**: 中文显示提升了用户体验和可读性
- **维护性强**: 使用统一的格式化函数，便于后续维护
- **扩展性好**: 新增学科或年级时只需修改映射表
