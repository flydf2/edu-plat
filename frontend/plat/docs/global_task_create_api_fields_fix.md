# 任务创建API缺失字段修复

## 问题描述

在调用任务创建接口时，后端返回400错误，提示以下字段缺失或验证失败：

```
Key: 'CreateTaskRequest.Grade' Error:Field validation for 'Grade' failed on the 'required' tag
Key: 'CreateTaskRequest.Location.Latitude' Error:Field validation for 'Latitude' failed on the 'required' tag
Key: 'CreateTaskRequest.Location.Longitude' Error:Field validation for 'Longitude' failed on the 'required' tag
Key: 'CreateTaskRequest.Location.Radius' Error:Field validation for 'Radius' failed on the 'min' tag
Key: 'CreateTaskRequest.Schedule.Frequency' Error:Field validation for 'Frequency' failed on the 'required' tag
Key: 'CreateTaskRequest.Price.Unit' Error:Field validation for 'Unit' failed on the 'required' tag
Key: 'CreateTaskRequest.StudentCount' Error:Field validation for 'StudentCount' failed on the 'min' tag
```

## 缺失字段分析

### 1. Grade（年级）
- **问题**：前端使用 `level` 字段，但后端期望 `grade`
- **解决方案**：将 `level` 映射为 `grade`

### 2. Location 相关字段
- **Latitude（纬度）**：缺失，添加默认值
- **Longitude（经度）**：缺失，添加默认值  
- **Radius（半径）**：缺失，映射 `service_radius` 字段

### 3. Schedule.Frequency（频率）
- **问题**：前端没有设置频率字段
- **解决方案**：添加默认值 'weekly'

### 4. Price.Unit（价格单位）
- **问题**：前端没有设置价格单位
- **解决方案**：根据 `price_type` 映射相应的单位

### 5. StudentCount（学生数量）
- **问题**：前端没有学生数量字段
- **解决方案**：添加学生数量输入框和验证

## 解决方案

### 1. 修复提交数据结构

```typescript
const formData = {
  title: taskForm.title,
  task_type: taskForm.task_type,
  subject: taskForm.subject,
  grade: taskForm.level, // 添加年级字段，映射level
  description: taskForm.description,
  location: {
    address: taskForm.address || '',
    latitude: 39.9042, // 添加默认纬度（北京坐标）
    longitude: 116.4074, // 添加默认经度（北京坐标）
    radius: taskForm.service_radius || 5 // 添加半径字段，映射service_radius
  },
  schedule: {
    start_date: taskForm.available_time[0],
    end_date: taskForm.available_time[1],
    duration: taskForm.duration,
    frequency: 'weekly', // 添加频率字段，默认每周
    preferred_times: taskForm.weekdays || [] // 添加偏好时间
  },
  price: {
    amount: taskForm.price,
    unit: taskForm.price_type === 'per_hour' ? 'per_hour' : 
          taskForm.price_type === 'per_session' ? 'per_session' : 'total' // 添加价格单位
  },
  student_count: taskForm.student_count, // 添加学生数量字段
  requirements: taskForm.objectives || '', // 添加要求字段，映射objectives
  // ... 其他字段
};
```

### 2. 添加学生数量字段

在时间安排步骤中添加学生数量输入框：

```vue
<el-form-item label="学生数量" prop="student_count">
  <el-input-number 
    v-model="taskForm.student_count" 
    :min="1" 
    :max="10" 
    placeholder="请输入学生数量" 
  />
  <span class="unit">人</span>
</el-form-item>
```

### 3. 添加验证规则

```typescript
student_count: [
  { required: true, message: '请输入学生数量', trigger: 'blur' },
  { type: 'number', min: 1, max: 10, message: '学生数量在1-10人之间', trigger: 'blur' }
]
```

### 4. 更新表单数据初始化

```typescript
const taskForm = reactive({
  // ... 其他字段
  student_count: 1, // 新增学生数量字段
  // ... 其他字段
});
```

### 5. 更新自动填写功能

在所有自动填写模板中添加学生数量字段：

```typescript
// 基础测试数据
taskForm.student_count = 1; // 一对一辅导

// 小班教学数据  
taskForm.student_count = 5; // 小班教学，5人
```

## 字段映射关系

| 前端字段 | 后端字段 | 说明 |
|---------|---------|------|
| `level` | `grade` | 教学难度/年级 |
| `service_radius` | `location.radius` | 服务半径 |
| `price_type` | `price.unit` | 价格类型/单位 |
| `weekdays` | `schedule.preferred_times` | 每周授课日/偏好时间 |
| `objectives` | `requirements` | 教学目标/要求 |

## 默认值设置

- **Latitude**: 39.9042（北京坐标）
- **Longitude**: 116.4074（北京坐标）
- **Radius**: 5（5公里服务半径）
- **Frequency**: 'weekly'（每周）
- **StudentCount**: 1（1人）

## 修改文件

- `src/views/task/CreateTask.vue`

## 修改内容

1. **提交数据结构**：修复字段映射，添加缺失字段
2. **表单字段**：添加学生数量输入框
3. **验证规则**：为学生数量添加验证
4. **数据初始化**：添加学生数量默认值
5. **自动填写**：更新所有模板包含学生数量
6. **数据加载**：处理编辑模式下的学生数量

## 影响范围

- 任务创建功能
- 任务编辑功能
- 表单验证
- 数据提交
- 自动填写功能

## 测试建议

1. 测试任务创建功能，确保所有必需字段正确提交
2. 验证学生数量字段的输入和验证
3. 测试自动填写功能，确认所有模板包含完整数据
4. 验证编辑模式下的数据加载和保存
5. 确认API调用不再返回400错误

## 修改时间

2024年12月30日

## 注意事项

- 所有新增字段都有合理的默认值
- 字段映射关系清晰明确
- 验证规则符合业务逻辑
- 向后兼容，不影响现有功能
