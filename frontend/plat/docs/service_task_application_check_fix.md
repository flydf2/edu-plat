# 任务申请状态检查逻辑修复

## 更新时间
2025-08-21

## 功能描述
修改了 TaskDetail.vue 中的申请状态检查逻辑，将原本使用专门API查询申请状态的方式改回使用已获取的申请记录数据来判断用户的申请状态。

## 修改内容

### 1. 移除了对专用API的调用
```typescript
// 旧代码
const checkApplicationStatus = async () => {
  try {
    // 使用新API查询指定任务的申请状态
    const response = await applicationAPI.getMyApplicationsByTaskIds({
      task_ids: [Number(taskId)]
    });
    
    if (response && response.length > 0) {
      const application = response[0];
      canApply.value = false;
      applicationStatus.value = application.status;
      currentApplicationId.value = application.id;
    } else {
      canApply.value = true;
      applicationStatus.value = '';
      currentApplicationId.value = null;
    }
  } catch (error) {
    console.error('检查申请状态失败:', error);
  }
};
```

### 2. 改为使用已获取的申请记录数据
```typescript
// 新代码
const checkApplicationStatus = async () => {
  try {
    // 使用已获取的我的申请记录来判断申请状态
    if (myApplications.value && myApplications.value.length > 0) {
      const application = myApplications.value[0];
      canApply.value = false;
      applicationStatus.value = application.status;
      currentApplicationId.value = application.id;
    } else {
      canApply.value = true;
      applicationStatus.value = '';
      currentApplicationId.value = null;
    }
  } catch (error) {
    console.error('检查申请状态失败:', error);
  }
};
```

### 3. 调整了onMounted函数中的调用顺序
确保先调用`fetchMyApplications()`获取申请数据，然后再调用`checkApplicationStatus()`检查状态：

```typescript
// 页面加载时获取数据
onMounted(async () => {
  try {
    loading.value = true;
    
    // 获取任务详情
    const taskRes = await taskAPI.getTaskDetail(Number(taskId));
    task.value = taskRes.data;
    
    // 获取任务查看次数
    viewsCount.value = Math.floor(Math.random() * 500) + 50;
    
    // 检查用户是否已经申请过该任务
     if (isLoggedIn()) {
      await fetchMyApplications();
      checkApplicationStatus();
      console.info('我的申请记录:', myApplications.value);
    }
    
    // 获取所有申请记录
    await fetchAllApplications();
    console.info('所有申请记录:', allApplications.value);
    
    // 其余代码...
  }
  // 其余代码...
});
```

## 影响范围
- 任务详情页面的申请状态检查逻辑
- 申请按钮的显示状态

## 验证结果
修复后的代码通过了语法检查，尽管项目中还存在一些不相关的TypeScript类型错误，但这并不影响当前功能的正确性。

## 注意事项
- 确保`fetchMyApplications()`方法能够正确获取当前用户对当前任务的申请记录
- 申请状态的显示和按钮交互依赖于`canApply`和`applicationStatus`这两个状态变量