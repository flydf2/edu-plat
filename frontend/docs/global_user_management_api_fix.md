# 用户管理API修复记录

## 修复概述
本文档记录了对`/src/api/user.ts`和`/src/views/admin/UserManagement.vue`文件中存在的诊断错误的修复内容。

## 修复内容

### 1. `/src/api/user.ts` 文件修复
- **重复代码块移除**：移除了`getUserList`方法中重复的`ids`参数过滤逻辑
- **不完整方法修复**：完善了`addToFavorite`方法的实现，添加了缺失的闭合括号和分号

### 2. `/src/views/admin/UserManagement.vue` 文件修复
- **不存在方法调用修复**：
  - 将`toggleUserStatus`方法中对`userAPI.updateUser`的调用替换为根据用户角色选择`updateTeacherInfo`或`updateStudentInfo`的逻辑
  - 移除了`resetTeacherVerification`方法中不必要的注释
  - 创建了`updateUserStatusById`辅助函数，用于根据用户角色更新用户状态
  - 更新了`batchDisableUsers`和`batchEnableUsers`方法，使用`updateUserStatusById`辅助函数代替对`userAPI.updateUser`的调用

## 修复代码示例

### `user.ts` 修复
```typescript
// 修复前
  getUserList: (params: { ... }) => {
    // 过滤掉undefined的ids
    if (params.ids) {
      params.ids = params.ids.filter(id => id !== undefined);
      // 如果ids数组为空，则删除该参数
      if (params.ids.length === 0) {
        delete params.ids;
      }
    }
      params.ids = params.ids.filter(id => id !== undefined);
      // 如果ids数组为空，则删除该参数
      if (params.ids.length === 0) {
        delete params.ids;
      }
    }

// 修复后
  getUserList: (params: { ... }) => {
    // 过滤掉undefined的ids
    if (params.ids) {
      params.ids = params.ids.filter(id => id !== undefined);
      // 如果ids数组为空，则删除该参数
      if (params.ids.length === 0) {
        delete params.ids;
      }
    }

// 修复前
  addToFavorite: (courseId: number) => {
    return userRequest<null>({
      url: `/api/v1/courses/${courseId}/favorite`,
      method: 'post'

// 修复后
  addToFavorite: (courseId: number) => {
    return userRequest<null>({
      url: `/api/v1/courses/${courseId}/favorite`,
      method: 'post'
    });
  }
```

### `UserManagement.vue` 修复
```typescript
// 修复前
await userAPI.updateUser(user.id, { status: newStatus })

// 修复后
if (user.role === 'teacher') {
  await userAPI.updateTeacherInfo(user.id, { status: newStatus })
} else if (user.role === 'student') {
  await userAPI.updateStudentInfo(user.id, { status: newStatus })
} else {
  throw new Error('Unsupported user role for status update')
}

// 新增的辅助函数
const updateUserStatusById = async (userId: number, newStatus: string, userRole: string) => {
  if (userRole === 'teacher') {
    await userAPI.updateTeacherInfo(userId, { status: newStatus })
  } else if (userRole === 'student') {
    await userAPI.updateStudentInfo(userId, { status: newStatus })
  } else {
    throw new Error('Unsupported user role for status update')
  }
}
```

## 修复影响
- 修复了语法错误和类型错误，使代码可以正常编译
- 替换了对不存在方法的调用，使用正确的API方法
- 提高了代码的可维护性，通过创建辅助函数减少了重复代码
- 增强了错误处理，对不支持的用户角色抛出明确的错误

## 验证方法
1. 运行项目检查是否有编译错误
2. 测试用户管理页面的启用/禁用、重置认证和批量操作功能
3. 确认所有操作都能正常调用API并更新用户状态

## 后续建议
- 考虑在`userAPI`中添加批量更新用户状态的方法，以提高批量操作的效率
- 为不支持的用户角色添加更友好的错误提示
- 添加单元测试以确保修复的代码正常工作