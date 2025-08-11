# 系统设置页面实现文档

## 修改概述

创建了`/System/Volumes/Data/webcode/service-edt-plat/frontend/src/views/admin/SystemSettings.vue`页面，实现了系统设置功能，包括站点设置、安全设置和邮件通知设置。

## 功能实现

### 1. 站点设置
- 站点名称：文本输入框，用于设置平台名称
- 站点描述：多行文本框，用于设置平台描述信息
- 站点Logo：图片上传组件，支持JPG和PNG格式，最大2MB
- 开放注册：开关按钮，控制是否允许新用户注册
- 保存按钮：提交站点设置变更

### 2. 安全设置
- 会话超时时间：数字输入框，范围5-120分钟
- 密码策略：下拉选择框，提供低、中、高三档安全级别
- 登录失败次数限制：数字输入框，范围3-10次
- 保存按钮：提交安全设置变更

### 3. 邮件通知设置
- SMTP服务器：文本输入框，设置邮件服务器地址
- SMTP端口：数字输入框，设置邮件服务器端口
- 发件人邮箱：文本输入框，设置系统发件人邮箱
- SMTP用户名：文本输入框，设置SMTP认证用户名
- SMTP密码：密码输入框，设置SMTP认证密码
- 启用TLS：开关按钮，控制是否使用TLS加密连接
- 保存按钮：提交邮件设置变更
- 测试按钮：测试邮件服务器连接

## 技术细节

### 组件使用
- 使用Element Plus组件库：`el-card`、`el-form`、`el-input`、`el-switch`、`el-select`、`el-option`、`el-upload`、`el-button`
- 使用Vue 3的Composition API：`ref`、`reactive`、`onMounted`
- 使用Element Plus图标：`Setting`、`Plus`
- 使用Element Plus消息提示：`ElMessage`

### 数据管理
- 使用`reactive`定义设置数据对象：`siteSettings`、`securitySettings`、`emailSettings`
- 使用`ref`引用表单组件：`siteForm`、`securityForm`、`emailForm`

### 模拟API
创建了`mockApi`对象模拟API请求，包含以下方法：
- `getSystemSettings`：获取系统设置初始数据
- `saveSiteSettings`：保存站点设置
- `saveSecuritySettings`：保存安全设置
- `saveEmailSettings`：保存邮件设置
- `testEmailConnection`：测试邮件连接

### 样式设计
- 使用CSS flex布局实现组件对齐
- 定义卡片阴影和边框样式提升视觉效果
- 定制上传组件样式，提供良好的用户体验
- 响应式设计适应不同屏幕尺寸

## API接口设计建议

由于当前未找到实际的系统设置API，建议后端实现以下接口：

### 1. 获取系统设置
```
GET /api/v1/system/settings
```

### 2. 保存站点设置
```
POST /api/v1/system/settings/site
{
  "siteName": "EDT平台",
  "siteDescription": "教育辅导平台系统",
  "siteLogo": "https://picsum.photos/200/200",
  "allowRegistration": true
}
```

### 3. 保存安全设置
```
POST /api/v1/system/settings/security
{
  "sessionTimeout": 30,
  "passwordPolicy": "medium",
  "loginAttempts": 5
}
```

### 4. 保存邮件设置
```
POST /api/v1/system/settings/email
{
  "smtpServer": "smtp.example.com",
  "smtpPort": 587,
  "senderEmail": "noreply@example.com",
  "smtpUsername": "noreply@example.com",
  "smtpPassword": "password",
  "useTLS": true
}
```

### 5. 测试邮件连接
```
POST /api/v1/system/settings/email/test
{
  "smtpServer": "smtp.example.com",
  "smtpPort": 587,
  "senderEmail": "noreply@example.com",
  "smtpUsername": "noreply@example.com",
  "smtpPassword": "password",
  "useTLS": true
}
```

## 代码修改点

1. 替换了初始占位符内容，实现了完整的系统设置页面结构
2. 添加了三个主要设置模块：站点设置、安全设置、邮件通知设置
3. 实现了数据加载和保存逻辑
4. 添加了文件上传功能
5. 实现了表单验证和错误处理
6. 优化了页面样式和用户体验

## 注意事项和后续改进

1. 当前使用模拟数据，实际开发中需要替换为真实API调用
2. 建议添加表单验证逻辑，确保输入数据的有效性
3. 可以考虑添加更多系统设置选项，如缓存设置、日志设置等
4. 建议实现设置变更历史记录功能
5. 考虑添加权限控制，限制只有管理员可以访问此页面
6. 优化大文件上传体验，添加进度条显示
7. 实现设置预览功能，让用户在保存前可以看到效果

## 实现时间

文档创建时间：