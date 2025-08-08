# Auth Service API 更新记录

## 更新日期
2023-10-15

## 更新概述
本次更新主要是对前端API接口定义进行了调整，使其与后端API文档保持一致。主要修改了认证相关的API接口定义，包括登录参数、验证码参数和返回值类型等。

## 具体更新内容

### 1. 接口参数调整
- 更新了 `LoginParams` 接口，将 `captcha` 和 `captchaToken` 改为 `captcha_id` 和 `captcha_code`
- 更新了 `CaptchaResult` 接口，将 `token` 改为 `captcha_id`，将 `image` 改为 `image_base64`

### 2. 接口返回值调整
- 更新了 `LoginResult` 接口，移除了 `expires_in` 字段
- 添加了 `VerifyCaptchaResult` 接口，包含 `valid` 字段，用于表示验证码验证结果

### 3. API URL调整
- 更新了 `getCaptcha` 方法的URL，从 `/auth/captcha` 改为 `/api/v1/auth/captcha`
- 更新了 `login` 方法的URL，从 `/auth/login` 改为 `/api/v1/auth/login`

### 4. 返回类型调整
- 为 `verifyCaptcha` 方法添加了返回类型 `VerifyCaptchaResult`
- 更新了 `login` 方法的返回类型，从 `LoginResult` 改为 `{ data: LoginResult }`
- 更新了 `getCaptcha` 方法的返回类型，保持 `{ data: CaptchaResult }` 但调整了内部结构

## 影响范围
- 登录功能
- 验证码获取和验证功能
- 相关的类型定义

## 实施建议
- 确保前端表单验证逻辑与新的参数名称保持一致
- 更新相关组件中对这些API的调用
- 确保与后端服务的URL路径匹配