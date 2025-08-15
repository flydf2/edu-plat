# 用户服务 - 教师信息更新请求参数验证说明

本文档详细描述了`UpdateTeacherRequest`结构体中各字段的验证规则及验证失败时的错误提示信息。

## 基础信息字段

| 字段名 | JSON键 | 验证规则 | 说明 | 验证失败提示 |
|-------|-------|---------|------|------------|
| RealName | real_name | omitempty,max=50 | 教师真实姓名 | 长度不能超过50个字符 |
| AvatarURL | avatar_url | omitempty,max=500 | 头像URL | 长度不能超过500个字符 |
| Email | email | omitempty,email,max=100 | 邮箱地址 | 格式不正确或长度不能超过100个字符 |
| Phone | phone | omitempty,max=20 | 电话号码 | 长度不能超过20个字符 |
| Education | education | omitempty,max=100 | 教育背景 | 长度不能超过100个字符 |
| Major | major | omitempty,max=50 | 专业 | 长度不能超过50个字符 |
| University | university | omitempty,max=100 | 毕业院校 | 长度不能超过100个字符 |
| ExperienceYears | experience_years | omitempty,min=0 | 工作经验年数 | 值不能小于0 |
| Subjects | subjects | omitempty | 教授科目 | 无特定验证规则 |
| CertificateURLs | certificate_urls | omitempty | 证书URL列表 | 无特定验证规则 |
| Introduction | introduction | omitempty,max=500 | 个人介绍 | 长度不能超过500个字符 |
| HourlyRate | hourly_rate | omitempty,min=0 | 小时费率 | 值不能小于0 |
| Location | location | omitempty,max=100 | 所在地 | 长度不能超过100个字符 |

## 丰富信息字段

| 字段名 | JSON键 | 验证规则 | 说明 | 验证失败提示 |
|-------|-------|---------|------|------------|
| EducationDetails | education_details | omitempty | 教育经历详情 | 无特定验证规则 |
| Certificates | certificates | omitempty | 证书详情 | 无特定验证规则 |
| Awards | awards | omitempty | 获奖情况 | 无特定验证规则 |
| TeachingHistory | teaching_history | omitempty | 教学经历 | 无特定验证规则 |
| Skills | skills | omitempty | 技能 | 无特定验证规则 |
| Languages | languages | omitempty | 语言能力 | 无特定验证规则 |
| ResearchInterests | research_interests | omitempty | 研究兴趣 | 无特定验证规则 |
| Publications | publications | omitempty |  publications | 无特定验证规则 |
| LinkedIn | linkedin | omitempty,max=200 | LinkedIn链接 | 长度不能超过200个字符 |
| Website | website | omitempty,max=200 | 个人网站 | 长度不能超过200个字符 |
| WeChat | wechat | omitempty,max=50 | 微信 | 长度不能超过50个字符 |
| TeachingPhilosophy | teaching_philosophy | omitempty,max=1000 | 教学理念 | 长度不能超过1000个字符 |
| TeachingStyle | teaching_style | omitempty,max=500 | 教学风格 | 长度不能超过500个字符 |

## 错误响应格式

当参数验证失败时，API将返回如下格式的响应：

```json
{
  "Code": 400,
  "Message": "参数验证失败",
  "Data": null,
  "Errors": {
    "Field1": "错误信息1",
    "Field2": "错误信息2",
    ...
  },
  "Timestamp": "2023-10-10T10:10:10Z"
}
```

## 示例

若请求中`Email`格式不正确且`RealName`长度超过50个字符，响应将类似于：

```json
{
  "Code": 400,
  "Message": "参数验证失败",
  "Data": null,
  "Errors": {
    "Email": "Email格式不正确",
    "RealName": "RealName长度不能超过50个字符"
  },
  "Timestamp": "2023-10-10T10:10:10Z"
}
```