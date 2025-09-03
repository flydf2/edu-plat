# 修复认证模块用户资料接口问题

## 问题概述
之前在`/src/api/auth.ts`文件中添加的`/api/v1/auth/profile`接口不存在，不符合项目接口规范。

## 解决方案
1. 删除`/src/api/auth.ts`中自定义的`getUserProfile`接口
2. 导入并使用`/src/api/user.ts`中的`userAPI.getUserProfile`接口
3. 修改`/src/store/modules/auth.ts`中的`fetchUserInfo`方法，使其调用正确的接口

## 修改详情

### 1. 修改`/src/api/auth.ts`
- 删除了以下代码块：
```typescript
// 获取用户个人资料
getUserProfile: () => {
  return authRequest<UserInfo>({
    url: '/api/v1/auth/profile',
    method: 'get'
  })
}
```
- 添加了`userAPI`导入：
```typescript
import { userAPI } from './user'
```

### 2. 修改`/src/store/modules/auth.ts`
- 将`fetchUserInfo`方法中的接口调用从`authAPI.getUserProfile()`改为`userAPI.getUserProfile()`
- 更新了响应数据处理逻辑，从`response.data.data`改为`response.data`

## 原因分析
根据`/docs/api`目录中的接口文档，用户资料接口应该是`/api/v1/users/profile`，属于用户服务而非认证服务。之前错误地在认证服务中定义了该接口。

## 影响范围
- 认证模块现在使用正确的用户服务接口获取用户资料
- 数据获取逻辑更加规范，符合项目接口设计
- 提高了代码的可维护性和一致性

## 接口文档参考
- 认证服务文档：`/docs/api/auth-service-api-documentation.md`
- 用户服务文档：`/docs/api/user-service-api-documentation.md`