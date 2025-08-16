# task-service 模型重命名记录

## 问题描述
在 `task-service` 项目中，发现存在多个数据结构重名问题：
1. `task.go` 中的 `Location` 嵌入结构与 `location.go` 中的 `Location` 模型重名
2. `task.go` 中的 `Transaction` 模型与 `transaction.go` 中的 `Transaction` 模型重名
3. `task.go` 中的 `CheckinRecord` 模型与 `checkin_record.go` 中的 `CheckinRecord` 模型重名

这些重名问题可能导致代码混淆和潜在的编译错误，需要进行重命名以明确区分不同用途的数据结构。

## 解决方案
对 `task.go` 文件中的重名结构进行重命名，具体如下：

### 1. Location 嵌入结构重命名
- 旧名称：`Location`
- 新名称：`TaskLocation`
- 用途：仅作为 `Task` 模型的嵌入结构，表示任务的地理位置信息

### 2. Transaction 模型重命名
- 旧名称：`Transaction`
- 新名称：`TaskTransaction`
- 用途：仅作为 `Task` 模型相关的交易信息嵌入结构

### 3. CheckinRecord 模型重命名
- 旧名称：`CheckinRecord`
- 新名称：`TaskCheckinRecord`
- 用途：仅作为 `Task` 模型相关的签到记录嵌入结构

## 修改详情
### 修改的文件
- `/System/Volumes/Data/webcode/service-edt-plat/services/task-service/internal/model/task.go`

### 具体变更
1. 重命名 `Location` 结构体为 `TaskLocation`，并更新 `Task` 结构体中的引用
2. 重命名 `Transaction` 结构体为 `TaskTransaction`
3. 重命名 `CheckinRecord` 结构体为 `TaskCheckinRecord`，并更新其内部的 `Location` 引用
4. 更新所有重命名结构体的 `TableName` 方法

## 影响范围
- 本次修改仅影响 `task.go` 文件内部的数据结构命名
- 独立的模型文件（`location.go`, `transaction.go`, `checkin_record.go` 等）未作修改
- 需要确保项目中其他引用这些结构的地方也进行相应更新

## 后续建议
1. 检查项目中是否有其他地方引用了 `task.go` 中重命名的结构体，并进行相应更新
2. 在未来的开发中，避免在不同文件中使用相同的结构体名称
3. 对于嵌入结构，建议添加明确的前缀（如 `Task`）以表明其所属和用途
4. 考虑使用更清晰的命名规范，如为数据表模型添加 `Model` 后缀，为嵌入结构添加 `Embed` 后缀

## 修改记录
- 2023-XX-XX: 完成模型重命名修改