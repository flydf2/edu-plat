# 检查接单资格接口文档

## 1. 接口概述

该接口用于检查用户是否有资格接取指定任务，返回资格检查结果，包括是否有资格、不满足条件的原因（如有）、缺少的信息（如有）以及匹配度评分。

## 2. 接口详情

### 请求地址
GET /api/v1/tasks/{taskId}/eligibility

### 请求参数

| 参数名 | 类型 | 位置 | 是否必填 | 描述 |
|-------|------|------|----------|------|
| taskId | uint | 路径 | 是 | 任务ID |
| Authorization | string | 请求头 | 是 | JWT认证令牌 |

### 响应格式

#### 成功响应
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "is_eligible": true,
    "reasons": [],
    "missing_info": {},
    "score": 90
  }
}
```

#### 失败响应
```json
{
  "code": 错误码,
  "message": "错误信息",
  "data": {}
}
```

### 响应字段说明

| 字段名 | 类型 | 描述 |
|-------|------|------|
| is_eligible | boolean | 用户是否有资格接取任务 |
| reasons | array | 不满足资格的原因列表，为空表示满足所有条件 |
| missing_info | object | 缺少的信息字段，键为字段名，值为提示信息 |
| score | number | 任务与用户的匹配度评分，范围0-100 |

## 3. 示例

### 请求示例
```
GET /api/v1/tasks/123/eligibility
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

### 响应示例

#### 成功示例
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "is_eligible": true,
    "reasons": [],
    "missing_info": {},
    "score": 90
  }
}
```

#### 失败示例（任务状态不允许接单）
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "is_eligible": false,
    "reasons": ["任务当前不可接单"],
    "missing_info": {},
    "score": null
  }
}
```

#### 失败示例（无效的任务ID）
```json
{
  "code": 400,
  "message": "无效的任务ID",
  "error": "strconv.ParseUint: parsing 'abc': invalid syntax"
}
```

## 4. 错误响应

| 错误码 | 错误信息 | 描述 |
|-------|----------|------|
| 400 | 无效的任务ID | 请求的任务ID格式不正确 |
| 401 | 未授权 | 缺少有效的JWT认证令牌 |
| 404 | 任务不存在 | 请求的任务ID不存在 |
| 500 | 检查资格失败 | 服务器处理检查资格请求时出现错误 |

## 5. 权限要求

用户必须已登录，并且拥有有效的JWT认证令牌。

## 6. 变更记录

| 日期 | 变更内容 | 变更人 |
|------|----------|--------|
| 2023-xx-xx | 初始创建接口 | 开发人员 |