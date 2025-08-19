# 任务服务 - 申请检查逻辑更新

## 更新概述

对 `CheckEligibility` 方法进行了更新，将查询用户是否有正在进行中的任务的逻辑修改为查询用户是否有正在进行中的申请，以确保用户在已有待处理申请的情况下无法提交新的申请。

## 修改详情

### 代码修改

在 `task_service.go` 文件的 `CheckEligibility` 方法中，将查询用户进行中任务的逻辑改为查询用户进行中申请：

1. 创建 `ApplicationQuery` 对象，指定状态为 `pending`（待处理）
2. 调用 `applicationRepo.GetMyApplications` 查询用户的待处理申请
3. 如果用户有正在进行中的申请，返回不允许提交新申请的结果

具体代码修改如下：

```go
// 3. 查询当前任务用户是否有正在进行中的申请
applicationQuery := &dto.ApplicationQuery{
    Status:   "pending",
    Page:     1,
    PageSize: 1,
}

ongoingApplications, _, err := s.applicationRepo.GetMyApplications(ctx, userID, applicationQuery)
if err != nil {
    return nil, fmt.Errorf("failed to get user's ongoing applications: %w", err)
}

// 检查是否有正在进行中的申请
if len(ongoingApplications) > 0 {
    return &dto.EligibilityResult{
            IsEligible: false,
            Reasons:    []string{"您已有正在进行中的申请"},
        },
        nil
}
```

### 业务逻辑变化

更新后的 `CheckEligibility` 方法现在会执行以下检查：

1. **任务状态检查**：确保任务处于活跃状态
2. **用户进行中申请检查**：确保用户没有正在进行中的其他申请
3. **返回资格结果**：根据检查结果返回是否有资格接单

### 响应变化

当用户有正在进行中的申请时，接口将返回以下响应：

```json
{
  "code": 200,
  "message": "申请资格检查成功",
  "data": {
    "is_eligible": false,
    "reasons": ["您已有正在进行中的申请"],
    "missing_info": {},
    "score": 0
  }
}
```

## 影响范围

- 该修改仅影响任务接单资格检查功能
- 所有通过 `/api/v1/tasks/:id/eligibility` 接口进行的资格检查都会应用这个新逻辑

## 版本信息

- 修改日期：2023-10-01
- 相关文件：`services/task-service/internal/service/task_service.go`