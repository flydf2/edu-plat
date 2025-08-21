# 申请API更新记录

## 更新时间

" + new Date().toLocaleString('zh-CN') + "

## 更新内容

添加了新的API方法 `getMyApplicationsByTaskIds`，用于查询指定任务ID列表的申请状态。

## API详情

### 方法名

`getMyApplicationsByTaskIds`

### 功能描述

查询当前登录用户针对多个指定任务ID的申请状态，每个任务返回一条申请数据。

### 请求参数

```typescript
params: {
  task_ids: number[] // 任务ID数组
}
```

### 返回类型

`Application[]` - 申请列表，每个元素为`Application`类型

### 接口路径

`GET /api/v1/applications/my/tasks`

### 使用示例

```typescript
// 查询任务ID为1, 2, 3的申请状态
const applications = await applicationAPI.getMyApplicationsByTaskIds({
  task_ids: [1, 2, 3]
});

applications.forEach(application => {
  console.log(`任务ID: ${application.task_id}, 申请状态: ${application.status}`);
});
```

## 应用场景

该API适用于需要批量检查多个任务的申请状态的场景，例如任务列表页面显示用户是否已申请该任务等。