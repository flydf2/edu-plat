# Auth Service API 文档

## 1. 文档简介

本文档提供了家教平台认证服务(Auth Service)的API接口说明，包括用户登录、登出、令牌刷新、令牌验证以及验证码相关的功能接口。

## 2. 基础信息

### 2.1 基础URL
- 开发环境: `http://localhost:8081`
- 生产环境: `https://api.edt-platform.com/auth-service`

### 2.2 通用响应格式

```json
{
  "code": 200,
  "message": "success",
  "data": {},
  "errors": null,
  "timestamp": "2023-07-10T10:15:30+08:00"
}
```

- `code`: HTTP状态码
- `message`: 响应信息
- `data`: 响应数据
- `errors`: 错误信息
- `timestamp`: 响应时间

## 3. 公共API（无需认证）

### 3.1 用户登录

**描述**: 用户登录获取令牌

**URL**: `/api/v1/auth/login`

**方法**: `POST`

**请求参数**:

```json
{
  "username": "string", // 用户名，必填
  "password": "string", // 密码，必填
  "captcha_id": "string", // 验证码ID，必填
  "captcha_code": "string" // 验证码，必填
}
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  },
  "errors": null,
  "timestamp": "2023-07-10T10:20:30+08:00"
}
```

### 3.2 用户登出

**描述**: 用户登出

**URL**: `/api/v1/auth/logout`

**方法**: `POST`

**请求头**:
- `Authorization`: Bearer {token}，必填

**响应示例**:

```json
{
  "code": 200,
  "message": "Successfully logged out",
  "data": null,
  "errors": null,
  "timestamp": "2023-07-10T10:25:30+08:00"
}
```

### 3.3 刷新令牌

**描述**: 刷新访问令牌

**URL**: `/api/v1/auth/refresh`

**方法**: `POST`

**请求参数**:

```json
{
  "refresh_token": "string" // 刷新令牌，必填
}
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  },
  "errors": null,
  "timestamp": "2023-07-10T10:30:30+08:00"
}
```

### 3.4 生成验证码

**描述**: 生成验证码图片（base64编码）

**URL**: `/api/v1/auth/captcha`

**方法**: `GET`

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "captcha_id": "string",
    "image_base64": "string" // base64编码的验证码图片
  },
  "errors": null,
  "timestamp": "2023-07-10T10:35:30+08:00"
}
```

### 3.5 验证验证码

**描述**: 验证验证码

**URL**: `/api/v1/auth/verify-captcha`

**方法**: `POST`

**请求参数**:

```json
{
  "captcha_id": "string", // 验证码ID，必填
  "captcha_code": "string" // 验证码，必填
}
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "valid": true
  },
  "errors": null,
  "timestamp": "2023-07-10T10:40:30+08:00"
}
```

## 4. 认证API（需要token）

> 认证方式: 在请求头中添加 `Authorization: Bearer {token}`

### 4.1 验证令牌

**描述**: 验证令牌有效性并获取用户信息

**URL**: `/api/v1/auth/validate`

**方法**: `GET`

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "user_id": 1,
    "username": "student1"
  },
  "errors": null,
  "timestamp": "2023-07-10T10:45:30+08:00"
}
```