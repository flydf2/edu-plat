# localStorage.getItem('auth') 获取不到值问题修复

## 更新日期
2024-12-28

## 问题描述
在路由守卫中使用 `localStorage.getItem('auth')` 获取不到值，导致用户登录状态无法正确保持，影响路由权限验证。

## 问题分析
1. **Pinia持久化插件正常工作**：`pinia-plugin-persistedstate` v3.2.0配置正确
2. **Router读取逻辑错误**：直接解析localStorage数据时缺少错误处理
3. **permissions字段未持久化**：auth store中permissions字段未包含在持久化路径中

## 解决方案

### 1. 修复Router中的localStorage读取逻辑

```typescript
// 修改前（src/router/index.ts 第141-144行）
const userInfo = JSON.parse(localStorage.getItem('auth') || 'null')
const isAuthenticated = userInfo?.isAuthenticated || false
const userRole = userInfo?.user?.role || ''

// 修改后
const authData = localStorage.getItem('auth')
let isAuthenticated = false
let userRole = ''

if (authData) {
  try {
    const parsedAuth = JSON.parse(authData)
    isAuthenticated = parsedAuth?.isAuthenticated || false
    userRole = parsedAuth?.user?.role || ''
  } catch (error) {
    console.error('解析localStorage中的auth数据失败:', error)
    // 清除损坏的数据
    localStorage.removeItem('auth')
  }
}
```

### 2. 完善Auth Store持久化配置

```typescript
// src/store/modules/auth.ts
persist: {
  key: 'auth',
  storage: localStorage,
  paths: ['token', 'refreshToken', 'user', 'isAuthenticated', 'permissions'], // 添加permissions
  serializer: {
    serialize: (value) => JSON.stringify(value),
    deserialize: (value) => JSON.parse(value)
  }
}
```

## 技术要点

1. **错误处理**：添加JSON.parse错误处理，防止损坏数据导致应用崩溃
2. **数据清理**：当localStorage数据格式错误时自动清除
3. **完整持久化**：确保所有需要的状态字段都被持久化
4. **类型安全**：使用可选链操作符确保属性访问安全

## 测试验证

1. **登录测试**：
   - 用户登录后检查localStorage中是否存在'auth'键
   - 验证数据结构是否正确

2. **刷新测试**：
   - 刷新页面后验证登录状态是否保持
   - 检查路由权限是否正常工作

3. **错误处理测试**：
   - 手动修改localStorage中的auth数据为无效JSON
   - 验证应用是否能正常处理并清除错误数据

## 影响文件
- `src/router/index.ts` - 路由守卫逻辑
- `src/store/modules/auth.ts` - 认证状态持久化配置

## 相关问题
- [[memory:5520246]] 项目微服务使用Go语言实现
- 此修复确保前端认证状态与后端API调用保持一致

## 注意事项
1. 此修复保持了与现有pinia持久化插件的兼容性
2. 不影响其他已有的认证相关功能
3. 提高了应用的容错性和稳定性
