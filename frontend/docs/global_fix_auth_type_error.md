# 修复认证模块类型错误

## 问题概述
在 `/src/store/modules/auth.ts` 文件中，`fetchUserInfo` 方法存在类型错误。错误信息显示：
> 类型“{ data: UserInfo; }”缺少类型“UserInfo”的以下属性: id, username, email, phone 及其他 4 项。

## 问题原因
这个错误是由于我们没有正确处理 `getUserProfile` 接口的响应数据结构导致的。接口返回的数据结构是 `{ data: UserInfo }`，但我们尝试直接将 `response.data` 赋值给 `UserInfo` 类型的变量。

## 解决方案
需要从 `response.data.data` 中获取用户信息，而不是直接使用 `response.data`。

## 修改详情
修改 `/src/store/modules/auth.ts` 文件中的 `fetchUserInfo` 方法：

```typescript
// 获取用户信息
async fetchUserInfo() {
  try {
    const response = await authAPI.getUserProfile()
    // 正确处理响应数据结构，从response.data.data中获取用户信息
    const userInfo: UserInfo = response.data.data
    this.user = userInfo
    console.info('成功获取用户信息:', userInfo)
    return userInfo
  } catch (error) {
    console.error('获取用户信息失败:', error)
    this.clearAuth()
    throw error
  }
}
```

## 影响范围
- 登录流程
- 用户信息获取
- 认证状态管理

这个修复确保了类型的正确性，使应用能够正常编译和运行。