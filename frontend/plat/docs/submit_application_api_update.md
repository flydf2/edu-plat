# SubmitApplication接口更新开发记录

## 概述
本文档记录了SubmitApplication.vue组件的接口更新过程，从使用workflow.ts中的workflowAPI接口改为使用application.ts中的现有接口，并简化了申请表单字段。

## 更新内容

### 1. 接口替换

#### 1.1 原有接口
- 使用`workflowAPI.getMyApplications()`获取申请记录
- 使用`workflowAPI.submitApplication()`提交申请
- 使用`workflowAPI.cancelApplication()`取消申请
- 使用`workflowAPI.getRecommendedTasks()`获取推荐任务

#### 1.2 新接口
- 使用`applicationAPI.getMyApplications()`获取申请记录
- 使用`applicationAPI.createApplication()`提交申请
- 使用`applicationAPI.cancelApplication()`取消申请
- 使用`taskAPI.getRecommendedTasks()`获取推荐任务（真实接口）

### 2. 接口参数调整

#### 2.1 获取申请记录
```typescript
// 原有调用
const response = await workflowAPI.getMyApplications({
  page: pagination.value.currentPage,
  pageSize: pagination.value.pageSize
});

// 新调用
const response = await applicationAPI.getMyApplications({
  page: pagination.value.currentPage,
  pageSize: pagination.value.pageSize
});

// 数据获取方式调整
myApplications.value = response.data.list; // 新接口返回结构
```

#### 2.2 提交申请
```typescript
// 原有调用
const response = await workflowAPI.submitApplication(data);

// 新调用
const response = await applicationAPI.createApplication(data);

// 数据返回方式调整
emit('application-submitted', response.data); // 新接口返回结构
```

#### 2.3 取消申请
```typescript
// 原有调用
await workflowAPI.cancelApplication(applicationId, '申请人主动取消');

// 新调用
await applicationAPI.cancelApplication(applicationId, { reason: '申请人主动取消' });
```

#### 2.4 获取推荐任务
```typescript
// 原有调用
const response = await workflowAPI.getRecommendedTasks({
  teacher_id: teacherId,
  page: 1,
  pageSize: 5
});

// 新调用
const response = await taskAPI.getRecommendedTasks();
// 注意：task.ts中的getRecommendedTasks接口不需要参数
```

### 3. 表单字段简化

#### 3.1 原有表单字段
```typescript
const applicationForm = reactive({
  message: '',        // 申请理由
  experience: '',     // 相关经验
  plan: '',          // 教学方案
  price_offer: '',   // 期望价格
  contact: ''        // 联系方式
});
```

#### 3.2 简化后的表单字段
```typescript
const applicationForm = reactive({
  message: '',        // 申请理由
  price_offer: ''    // 期望价格
});
```

#### 3.3 表单验证规则调整
```typescript
// 原有验证规则
const applicationRules = {
  message: [{ required: true, message: '请填写申请理由', trigger: 'blur' }],
  experience: [{ required: true, message: '请填写相关经验', trigger: 'blur' }],
  plan: [{ required: true, message: '请填写教学方案', trigger: 'blur' }],
  price_offer: [
    { required: true, message: '请填写期望价格', trigger: 'blur' },
    { type: 'number', min: 0, message: '价格必须大于0', trigger: 'blur' }
  ],
  contact: [{ required: true, message: '请填写联系方式', trigger: 'blur' }]
};

// 简化后的验证规则
const applicationRules = {
  message: [{ required: true, message: '请填写申请理由', trigger: 'blur' }],
  price_offer: [
    { required: true, message: '请填写期望价格', trigger: 'blur' },
    { type: 'number', min: 0, message: '价格必须大于0', trigger: 'blur' }
  ]
};
```

### 4. 功能调整

#### 4.1 删除的功能
- **文件上传**: 删除了附件上传功能，因为application.ts接口不支持
- **相关经验**: 删除了相关经验字段
- **教学方案**: 删除了教学方案字段
- **联系方式**: 删除了联系方式字段

#### 4.2 保留的功能
- **申请理由**: 保留申请理由字段
- **期望价格**: 保留期望价格字段
- **申请记录管理**: 完整的申请记录查看、搜索、筛选、分页
- **申请详情**: 申请详情弹窗展示
- **操作确认**: 取消申请等操作的确认机制

#### 4.3 新增的模拟数据
```typescript
// 推荐任务暂时使用模拟数据
const mockTasks = [
  {
    id: 1,
    title: '高中数学辅导',
    description: '需要一位有经验的数学老师进行高中数学辅导',
    subject: 'math',
    grade: 'high_school',
    price: { amount: 150, unit: 'per_hour' },
    location: { address: '北京市朝阳区' },
    applications_count: 5,
    task_type: 'tutoring_request'
  },
  {
    id: 2,
    title: '初中英语口语训练',
    description: '帮助初中生提高英语口语表达能力',
    subject: 'english',
    grade: 'middle_school',
    price: { amount: 120, unit: 'per_hour' },
    location: { address: '北京市海淀区' },
    applications_count: 3,
    task_type: 'tutoring_request'
  }
];
```

#### 4.4 真实接口集成
```typescript
// 现在使用task.ts中的真实接口
const response = await taskAPI.getRecommendedTasks();
recommendedTasks.value = response.data.list;

// 接口特点：
// - 不需要任何参数
// - 返回真实的推荐任务数据
// - 数据来源于后端推荐算法
```

### 5. workflow.ts文件清理

#### 5.1 删除的内容
- 删除了所有`workflowAPI`接口实现
- 删除了不必要的接口方法
- 保留了类型定义供组件使用

#### 5.2 保留的内容
```typescript
// 保留的类型定义
export enum WorkflowStatus { ... }
export interface TaskFilterParams { ... }
export interface TaskRecommendationParams { ... }
export interface ApplicationFormData { ... }
export interface CooperationFormData { ... }
export interface WorkSchedule { ... }
export interface WorkStats { ... }
export interface FavoriteTask { ... }

// 注意：所有workflowAPI接口已删除，现在使用application.ts中的接口
// 此文件仅保留类型定义，供组件使用
```

### 6. 技术实现调整

#### 6.1 数据提交
```typescript
// 原有提交数据结构
const data = {
  task_id: props.selectedTask.id,
  message: applicationForm.message,
  experience: applicationForm.experience,
  plan: applicationForm.plan,
  price_offer: Number(applicationForm.price_offer),
  contact: applicationForm.contact,
  files: fileList.value.map(file => file.raw || file)
};

// 简化后的提交数据结构
const data = {
  task_id: props.selectedTask.id,
  message: applicationForm.message,
  price_offer: Number(applicationForm.price_offer)
};
```

#### 6.2 草稿保存
```typescript
// 原有草稿数据结构
const draft = {
  task_id: props.selectedTask.id,
  message: applicationForm.message,
  experience: applicationForm.experience,
  plan: applicationForm.plan,
  price_offer: Number(applicationForm.price_offer) || 0,
  contact: applicationForm.contact,
  files: fileList.value
};

// 简化后的草稿数据结构
const draft = {
  task_id: props.selectedTask.id,
  message: applicationForm.message,
  price_offer: Number(applicationForm.price_offer) || 0
};
```

### 7. 用户体验影响

#### 7.1 正面影响
- **简化流程**: 减少了用户填写表单的时间
- **专注核心**: 只保留最重要的申请理由和价格信息
- **快速提交**: 更快的申请提交流程

#### 7.2 需要注意的影响
- **信息减少**: 申请人无法提供详细的经验和方案
- **文件缺失**: 无法上传简历、证书等附件
- **联系不便**: 无法直接提供联系方式

### 8. 后续优化建议

#### 8.1 接口集成
- ~~集成task相关接口获取真实的推荐任务~~ ✅ 已完成
- 考虑扩展application.ts接口支持更多字段
- 实现草稿保存和加载的API接口

#### 8.2 功能增强
- 重新评估是否需要相关经验和教学方案字段
- 考虑重新添加文件上传功能
- 优化推荐任务的获取逻辑

#### 8.3 用户体验
- 根据用户反馈调整表单字段
- 优化推荐任务的展示方式
- 改进草稿保存的用户体验

## 总结

通过这次接口更新，SubmitApplication组件现在完全使用application.ts中的现有接口，主要变化包括：

1. **接口替换**: 从workflowAPI改为applicationAPI
2. **表单简化**: 只保留申请理由和期望价格两个核心字段
3. **功能精简**: 删除了文件上传、相关经验、教学方案、联系方式等功能
4. **代码清理**: 删除了workflow.ts中的所有API实现，只保留类型定义
5. **推荐任务集成**: 使用task.ts中的getRecommendedTasks真实接口替换模拟数据

这次更新简化了组件功能，使其更专注于核心的申请提交功能，同时保持了与现有API系统的兼容性。虽然功能有所减少，但提高了用户体验的简洁性和操作的便捷性。推荐任务现在使用真实的后端数据，提供更准确的个性化推荐。
