# 登录重定向问题修复记录

## 更新日期
2023年XX月XX日

## 问题概述
登录成功后重定向时出现错误：`Uncaught (in promise) Error: Redirected from "/student/dashboard" to "{ "query": { "redirect": "/student/dashboard" } }" via a navigation guard.`

## 问题原因
1. 当URL中包含重定向参数时，系统尝试直接使用该参数进行重定向
2. 但有时重定向参数本身是一个JSON字符串，而不是直接的URL路径
3. 这导致系统尝试跳转到一个无效的URL，格式类似于`{ "query": { "redirect": "/student/dashboard" } }`

## 解决方案
更新Login.vue文件中的重定向逻辑，添加对嵌套redirect参数的处理：
1. 获取当前路由对象
2. 检查redirect参数是否存在且为有效字符串
3. 如果参数是JSON对象格式，尝试解析它并提取内部的redirect路径
4. 使用提取出的有效路径进行重定向
5. 如果解析失败，保持原参数不变

## 代码修改
```typescript
// 修复前
const redirectPath = router.currentRoute.value.query.redirect as string
if (redirectPath) {
  router.push(redirectPath)
}

// 修复后
const route = router.currentRoute.value
let redirectPath = route.query.redirect as string | undefined

// 确保redirectPath是字符串且不为空
if (redirectPath && typeof redirectPath === 'string' && redirectPath.trim()) {
  // 尝试解析可能的嵌套redirect参数
  try {
    // 检查是否是JSON对象格式
    if (redirectPath.startsWith('{') && redirectPath.endsWith('}')) {
      const parsed = JSON.parse(redirectPath)
      if (typeof parsed === 'object' && parsed.query && parsed.query.redirect) {
        // 如果是对象且包含query.redirect，则使用它
        redirectPath = parsed.query.redirect as string
      }
    }
  } catch (e) {
    // 如果解析失败，保持原样
  }
  
  router.push(redirectPath)
}
```

## 影响文件
1. <mcfile name="Login.vue" path="/System/Volumes/Data/webcode/service-edt-plat/frontend/src/views/auth/Login.vue"></mcfile>（已更新）
2. <mcfile name="global_login_redirect_fix.md" path="/System/Volumes/Data/webcode/service-edt-plat/frontend/docs/global_login_redirect_fix.md"></mcfile>（本文件）

## 测试建议
1. 测试正常登录流程，确保成功登录后能正确重定向到用户仪表板
2. 测试带有redirect参数的登录URL，确保系统能正确处理
3. 测试带有嵌套JSON格式redirect参数的登录URL，确保系统能正确解析并重定向
4. 测试无效或格式错误的redirect参数，确保系统能优雅降级处理