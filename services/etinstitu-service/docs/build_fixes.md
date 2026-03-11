# 构建错误修复记录

## 2024年修复记录

### 类型不匹配错误修复

**问题描述：**
在构建项目时出现以下类型不匹配错误：
```
invalid operation: total + params.PageSize (mismatched types int64 and int)
```

**错误位置：**
- `internal/handler/course_handler.go:156`
- `internal/handler/institution_handler.go:153`  
- `internal/handler/lesson_handler.go:155`
- `internal/handler/lesson_handler.go:220`

**问题原因：**
在分页计算中，`total` 变量是 `int64` 类型（从数据库查询返回），而 `params.PageSize` 是 `int` 类型，无法直接进行算术运算。

**修复方案：**
将 `params.PageSize` 转换为 `int64` 类型进行计算：
```go
// 修复前
"pages": (total + params.PageSize - 1) / params.PageSize

// 修复后  
"pages": (total + int64(params.PageSize) - 1) / int64(params.PageSize)
```

**修复文件：**
1. `internal/handler/course_handler.go` - 第156行
2. `internal/handler/institution_handler.go` - 第153行
3. `internal/handler/lesson_handler.go` - 第155行和第220行

**修复状态：** ✅ 已完成
**构建状态：** ✅ 构建成功

**备注：**
- 选择将 `PageSize` 转换为 `int64` 而不是将 `total` 转换为 `int`，因为 `int64` 可以安全地表示更大的数值
- 这种类型转换是安全的，因为 `int` 类型的值可以安全地转换为 `int64`
