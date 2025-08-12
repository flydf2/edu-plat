# user-service ListUsers 支持 ids 参数功能更新

## 功能概述
为 `ListUsers` 接口添加支持通过 `ids` 参数获取指定多个用户信息的功能。

## 修改文件
- `/System/Volumes/Data/webcode/service-edt-plat/services/user-service/internal/handler/user_handler.go`
- `/System/Volumes/Data/webcode/service-edt-plat/services/user-service/internal/service/user_service.go`
- `/System/Volumes/Data/webcode/service-edt-plat/services/user-service/internal/repository/user_repository.go`

## 修改详情

### 1. user_handler.go
- 添加 `ids` 参数的获取和解析逻辑
- 将解析后的 `ids` 数组传递给 service 层

```go
// ListUsers 用户列表
func (h *UserHandler) ListUsers(c *gin.Context) {
    page, _ := strconv.Atoi(c.Query("page"))
    pageSize, _ := strconv.Atoi(c.Query("pageSize"))
    role := c.Query("role")
    status := c.Query("status")
    idsStr := c.Query("ids")

    // 解析ids参数
    var ids []int64
    if idsStr != "" {
        idStrs := strings.Split(idsStr, ",")
        for _, idStr := range idStrs {
            id, err := strconv.ParseInt(idStr, 10, 64)
            if err == nil {
                ids = append(ids, id)
            }
        }
    }

    // 默认值
    if page <= 0 {
        page = 1
    }
    if pageSize <= 0 {
        pageSize = 10
    }

    users, total, err := h.userService.ListUsers(c.Request.Context(), page, pageSize, role, status, ids)
    // ... 后续代码保持不变
}
```

### 2. user_service.go
- 更新 `UserService` 接口中 `ListUsers` 方法的定义，添加 `ids` 参数
- 更新方法实现，将 `ids` 参数传递给 repository 层

```go
// UserService 用户服务接口
type UserService interface {
    // ... 其他方法保持不变
    // 用户列表
    // 支持通过ids参数获取指定用户信息
    ListUsers(ctx context.Context, page, pageSize int, role, status string, ids []int64) ([]*model.User, int64, error)
    // ... 其他方法保持不变
}

// ListUsers 用户列表
func (s *userService) ListUsers(ctx context.Context, page, pageSize int, role, status string, ids []int64) ([]*model.User, int64, error) {
    return s.userRepo.List(ctx, page, pageSize, role, status, ids)
}
```

### 3. user_repository.go
- 更新 `UserRepository` 接口中 `List` 方法的定义，添加 `ids` 参数
- 更新方法实现，添加对 `ids` 参数的处理逻辑

```go
// UserRepository 用户仓库接口
type UserRepository interface {
    // ... 其他方法保持不变
    // 用户列表
    // 支持通过ids参数获取指定用户信息
    List(ctx context.Context, page, pageSize int, role, status string, ids []int64) ([]*model.User, int64, error)
    // ... 其他方法保持不变
}

// List 用户列表
func (r *userRepository) List(ctx context.Context, page, pageSize int, role, status string, ids []int64) ([]*model.User, int64, error) {
    var users []*model.User
    query := r.db.WithContext(ctx)

    if role != "" {
        query = query.Where("role = ?", role)
    }
    if status != "" {
        query = query.Where("status = ?", status)
    }
    if len(ids) > 0 {
        query = query.Where("id IN (?)", ids)
    }

    var total int64
    err := query.Model(&model.User{}).Count(&total).Error
    if err != nil {
        return nil, 0, err
    }

    err = query.Offset((page - 1) * pageSize).Limit(pageSize).Find(&users).Error
    if err != nil {
        return nil, 0, err
    }

    return users, total, nil
}
```

## 使用方法
调用 `/api/v1/users` 接口时，可以通过 `ids` 参数指定多个用户ID，ID之间用逗号分隔。

示例：
```
GET /api/v1/users?ids=1,2,3
```

此功能可以与分页参数 (`page`、`pageSize`) 和过滤参数 (`role`、`status`) 一起使用。当指定 `ids` 参数时，查询结果将仅包含指定ID的用户，同时仍然遵循分页和其他过滤条件。

## 注意事项
1. `ids` 参数接受逗号分隔的用户ID字符串，例如 `ids=1,2,3`
2. 如果 `ids` 参数中包含无效的ID格式，系统将忽略这些无效ID
3. 当 `ids` 参数不为空时，查询结果将仅包含指定ID的用户
4. 此功能不影响接口的原有行为，不指定 `ids` 参数时，接口行为与之前一致