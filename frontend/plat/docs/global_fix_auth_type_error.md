# 修复认证模块类型错误

## 问题概述
本文档记录了两个认证相关的类型错误修复：
1. 在 `/src/store/modules/auth.ts` 文件中，`fetchUserInfo` 方法存在类型错误
2. 在 `/src/api/auth.ts` 文件中，导入 `UserInfo` 类型时出现错误：`src/api/user.ts' doesn't provide an export named: 'UserInfo'`

## 问题一：Store 模块类型错误
错误信息显示：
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

## 问题二：API 模块导入错误
错误信息显示：
> `src/api/user.ts' doesn't provide an export named: 'UserInfo'`

### 问题分析
1. `UserInfo` 接口在 `src/api/user.ts` 第 53 行正确定义和导出
2. `auth.ts` 第 4 行使用 `import type { UserInfo } from '@/api/user'` 导入
3. 错误可能由以下原因导致：
   - TypeScript 模块解析问题
   - 缓存问题
   - 导入路径大小写敏感问题

### 解决方案
1. 确认 `user.ts` 中正确导出 `UserInfo` 接口：
```typescript
// src/api/user.ts
export interface UserInfo {
  id: number
  username: string
  email: string
  phone?: string
  role: string
  real_name?: string
  avatar_url?: string
  gender?: number
  birth_date?: string
  status: string
  created_at: string
}
```

2. 更新 `auth.ts` 中的导入语句，使用相对路径：
```typescript
// 从
import type { UserInfo } from '@/api/user'
// 改为
import type { UserInfo } from './user'
```

3. 清除 Vite 缓存：
```bash
rm -rf node_modules/.vite
```

4. 重启开发服务器：
```bash
npm run dev
```

## 影响范围
- 登录流程
- 用户信息获取
- 认证状态管理
- API 类型定义

这些修复确保了类型的正确性，使应用能够正常编译和运行。