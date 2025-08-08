# 验证码获取失败问题修复

## 问题分析

根据提供的错误信息和代码检查，发现获取验证码失败的问题可能是由于前端响应处理逻辑与服务器返回格式不匹配导致的。

具体表现：
- 服务器实际返回了验证码数据（包含 `captcha_id` 和 `image_base64`）
- 但前端仍然显示"获取验证码失败，请重试"的错误提示

## 代码问题定位

1. 在 `src/api/auth.ts` 中，`getCaptcha` 函数定义如下：
```typescript
// 获取验证码
getCaptcha: () => {
  return request<{ data: CaptchaResult }>({
    url: '/api/v1/auth/captcha',
    method: 'get'
  })
}
```

2. 在 `src/utils/request.ts` 中，响应拦截器逻辑如下：
```typescript
service.interceptors.response.use(
  (response: AxiosResponse) => {
    const res = response.data
    
    // 统一处理响应格式
    if (res.code !== 200) {
      ElMessage.error(res.message || '请求失败')
      
      // Token过期处理
      if (res.code === 401) {
        const authStore = useAuthStore()
        authStore.logout()
        router.push('/login')
      }
      
      return Promise.reject(new Error(res.message || '请求失败'))
    }
    
    return res.data
  },
  // ...
)
```

问题根源：
- 响应拦截器期望响应数据中包含 `code: 200` 字段
- 但从用户提供的返回数据看，服务器返回的格式可能不包含 `code` 字段或 `code` 不等于 200
- 即使服务器返回了有效的验证码数据，也会被拦截器判定为失败

## 修复方案

修改 `src/api/auth.ts` 中的 `getCaptcha` 函数，使其能够直接处理原始响应数据：

```typescript
// 获取验证码
getCaptcha: () => {
  return request<CaptchaResult>({
    url: '/api/v1/auth/captcha',
    method: 'get',
    // 绕过统一响应处理
    transformResponse: [(data) => JSON.parse(data)]
  })
}
```

同时，我们需要修改响应拦截器，添加一个例外情况，允许 `/api/v1/auth/captcha` 接口不遵循 `code: 200` 的格式要求：

```typescript
service.interceptors.response.use(
  (response: AxiosResponse) => {
    const res = response.data
    
    // 对验证码接口特殊处理
    if (response.config.url === '/api/v1/auth/captcha') {
      return res
    }
    
    // 统一处理其他响应格式
    if (res.code !== 200) {
      ElMessage.error(res.message || '请求失败')
      
      if (res.code === 401) {
        const authStore = useAuthStore()
        authStore.logout()
        router.push('/login')
      }
      
      return Promise.reject(new Error(res.message || '请求失败'))
    }
    
    return res.data
  },
  // ...
)
```

## 实施步骤

1. 修改 `src/api/auth.ts` 中的 `getCaptcha` 函数
2. 修改 `src/utils/request.ts` 中的响应拦截器逻辑
3. 测试验证码获取功能

## 总结

这个问题的核心是前端响应处理逻辑与服务器返回格式不匹配。通过对特定接口添加例外处理，我们可以确保即使服务器返回的格式不符合统一标准，也能正确获取和使用验证码数据。