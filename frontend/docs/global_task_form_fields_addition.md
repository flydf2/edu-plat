# 任务创建表单字段补充开发

## 功能概述

为任务创建表单添加了缺失的字段，确保表单数据完整性和与后端API的一致性。新增字段包括学生年级、授课频率、地理位置坐标等。

## 新增字段详情

### 1. 学生年级字段 (Grade)

#### 字段位置
- **步骤**：第一步 - 学科与内容
- **标签**：学生年级
- **类型**：下拉选择框

#### 选项值
- 小学一年级到六年级 (grade1-grade6)
- 初中一年级到三年级 (grade7-grade9)
- 高中一年级到三年级 (grade10-grade12)
- 大学及以上 (university)
- 成人教育 (adult)

#### 验证规则
```typescript
grade: [{ required: true, message: '请选择学生年级', trigger: 'change' }]
```

### 2. 授课频率字段 (Frequency)

#### 字段位置
- **步骤**：第二步 - 时间安排
- **标签**：授课频率
- **类型**：下拉选择框

#### 选项值
- 每周一次 (weekly)
- 每周两次 (twice_weekly)
- 每周三次 (thrice_weekly)
- 每天 (daily)
- 每月一次 (monthly)
- 一次性 (once)

#### 验证规则
```typescript
frequency: [{ required: true, message: '请选择授课频率', trigger: 'change' }]
```

### 3. 地理位置坐标字段

#### 字段位置
- **步骤**：第三步 - 服务范围
- **标签**：地理位置
- **类型**：数字输入框 + 获取位置按钮

#### 字段组成
- **纬度 (Latitude)**：精度6位小数，范围-90到90
- **经度 (Longitude)**：精度6位小数，范围-180到180
- **获取当前位置按钮**：自动获取用户当前位置坐标

#### 验证规则
```typescript
latitude: [
  { required: true, message: '请输入纬度', trigger: 'blur' },
  { type: 'number', min: -90, max: 90, message: '纬度范围在-90到90之间', trigger: 'blur' }
],
longitude: [
  { required: true, message: '请输入经度', trigger: 'blur' },
  { type: 'number', min: -180, max: 180, message: '经度范围在-180到180之间', trigger: 'blur' }
]
```

#### 功能特性
- 支持手动输入坐标
- 一键获取当前位置
- 实时坐标验证
- 美观的坐标输入界面

### 4. 学生数量字段 (StudentCount)

#### 字段位置
- **步骤**：第二步 - 时间安排
- **标签**：学生数量
- **类型**：数字输入框

#### 配置
- **最小值**：1
- **最大值**：10
- **单位**：人
- **默认值**：1

#### 验证规则
```typescript
student_count: [
  { required: true, message: '请输入学生数量', trigger: 'blur' },
  { type: 'number', min: 1, max: 10, message: '学生数量在1-10人之间', trigger: 'blur' }
]
```

## 技术实现

### 1. 表单数据结构更新

```typescript
const taskForm = reactive({
  // ... 原有字段
  grade: '', // 新增学生年级字段
  frequency: '', // 新增授课频率字段
  latitude: 39.9042, // 默认纬度（北京坐标）
  longitude: 116.4074, // 默认经度（北京坐标）
  student_count: 1, // 新增学生数量字段
  // ... 其他字段
});
```

### 2. 地理位置获取功能

```typescript
// 获取当前地理位置
const getCurrentLocation = async () => {
  locationLoading.value = true;
  try {
    const position = await new Promise((resolve, reject) => {
      navigator.geolocation.getCurrentPosition(resolve, reject, {
        timeout: 5000,
        maximumAge: 0
      });
    });
    taskForm.latitude = position.coords.latitude;
    taskForm.longitude = position.coords.longitude;
    ElMessage.success('已获取当前位置坐标');
  } catch (error) {
    ElMessage.error('获取当前位置失败，请手动输入或检查浏览器权限');
    console.error('Error getting current location:', error);
  } finally {
    locationLoading.value = false;
  }
};
```

### 3. 样式设计

```scss
.location-coordinates {
  display: flex;
  align-items: center;
  gap: 10px;
}

.coordinate-input {
  width: 150px;
}

.coordinate-separator {
  font-size: 20px;
  color: #606266;
}

.coordinate-tip {
  margin-top: 10px;
  color: #909399;
  font-size: 12px;
}
```

## 数据映射关系

### 前端到后端字段映射

| 前端字段 | 后端字段 | 说明 |
|---------|---------|------|
| `grade` | `Grade` | 学生年级 |
| `frequency` | `Schedule.Frequency` | 授课频率 |
| `latitude` | `Location.Latitude` | 纬度坐标 |
| `longitude` | `Location.Longitude` | 经度坐标 |
| `service_radius` | `Location.Radius` | 服务半径 |
| `student_count` | `StudentCount` | 学生数量 |

### 默认值设置

- **Latitude**: 39.9042（北京坐标）
- **Longitude**: 116.4074（北京坐标）
- **Frequency**: 'weekly'（每周）
- **StudentCount**: 1（1人）
- **Grade**: 空（用户选择）

## 自动填写模板更新

所有自动填写模板都已更新，包含新增字段：

### 基础测试数据
- **年级**: 小学五年级 (grade5)
- **频率**: 每周 (weekly)
- **坐标**: 北京坐标
- **学生数量**: 1人

### 高级测试数据
- **年级**: 大学及以上 (university)
- **频率**: 一次性 (once)
- **坐标**: 上海坐标
- **学生数量**: 1人

### 小班教学数据
- **年级**: 小学六年级 (grade6)
- **频率**: 每周 (weekly)
- **坐标**: 深圳坐标
- **学生数量**: 5人

## 用户体验优化

### 1. 智能默认值
- 地理位置默认使用北京坐标
- 授课频率默认每周
- 学生数量默认1人

### 2. 便捷操作
- 一键获取当前位置
- 坐标输入支持高精度
- 清晰的字段提示和验证

### 3. 响应式设计
- 坐标输入框自适应宽度
- 按钮状态实时反馈
- 错误提示友好明确

## 验证和测试

### 1. 字段验证
- 所有新增字段都有完整的验证规则
- 验证规则符合业务逻辑和数据类型要求
- 错误提示信息清晰明确

### 2. 数据完整性
- 提交数据包含所有必需字段
- 字段映射关系正确
- 默认值设置合理

### 3. 功能测试
- 表单填写和验证
- 自动填写功能
- 地理位置获取
- 数据预览功能

## 修改文件

- `src/views/task/CreateTask.vue`

## 修改内容

1. **新增字段**：添加grade、frequency、latitude、longitude、student_count
2. **表单布局**：在相应步骤中添加新字段
3. **验证规则**：为新字段添加完整的验证
4. **数据初始化**：设置合理的默认值
5. **自动填写**：更新所有模板包含新字段
6. **地理位置**：实现获取当前位置功能
7. **样式优化**：美化新增字段的显示效果

## 影响范围

- 任务创建页面
- 任务编辑页面
- 表单验证逻辑
- 数据提交结构
- 自动填写功能
- 用户体验

## 测试建议

1. 测试所有新增字段的输入和验证
2. 验证地理位置获取功能
3. 测试自动填写模板的完整性
4. 确认数据提交的字段映射
5. 验证表单重置功能

## 修改时间

2024年12月30日

## 注意事项

- 新增字段都有合理的默认值
- 地理位置功能需要浏览器权限
- 坐标精度设置符合实际需求
- 所有字段都有完整的验证规则
- 向后兼容，不影响现有功能
