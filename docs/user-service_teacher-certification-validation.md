# 教师认证请求参数验证失败说明

以下是当 `/System/Volumes/Data/webcode/service-edt-plat/services/user-service/internal/dto/request/teacher_request.go` 文件中 `TeacherCertificationRequest` 结构体参数验证失败时，各字段的详细说明：

## 基础信息字段

### RealName
- **字段名**: RealName
- **JSON键**: real_name
- **验证规则**: required, max=50
- **验证失败提示**: 
  - 当字段为空时: "真实姓名不能为空"
  - 当字段长度超过50字符时: "真实姓名长度不能超过50个字符"

### AvatarURL
- **字段名**: AvatarURL
- **JSON键**: avatar_url
- **验证规则**: omitempty, max=500
- **验证失败提示**: 
  - 当字段长度超过500字符时: "头像URL长度不能超过500个字符"

### Email
- **字段名**: Email
- **JSON键**: email
- **验证规则**: required, email, max=100
- **验证失败提示**: 
  - 当字段为空时: "电子邮箱不能为空"
  - 当字段不是有效邮箱格式时: "请输入有效的电子邮箱地址"
  - 当字段长度超过100字符时: "电子邮箱长度不能超过100个字符"

### Phone
- **字段名**: Phone
- **JSON键**: phone
- **验证规则**: omitempty, max=20
- **验证失败提示**: 
  - 当字段长度超过20字符时: "电话号码长度不能超过20个字符"

### Education
- **字段名**: Education
- **JSON键**: education
- **验证规则**: required, max=100
- **验证失败提示**: 
  - 当字段为空时: "教育程度不能为空"
  - 当字段长度超过100字符时: "教育程度长度不能超过100个字符"

### Major
- **字段名**: Major
- **JSON键**: major
- **验证规则**: required, max=50
- **验证失败提示**: 
  - 当字段为空时: "专业不能为空"
  - 当字段长度超过50字符时: "专业长度不能超过50个字符"

### University
- **字段名**: University
- **JSON键**: university
- **验证规则**: required, max=100
- **验证失败提示**: 
  - 当字段为空时: "毕业院校不能为空"
  - 当字段长度超过100字符时: "毕业院校长度不能超过100个字符"

### ExperienceYears
- **字段名**: ExperienceYears
- **JSON键**: experience_years
- **验证规则**: required, min=0
- **验证失败提示**: 
  - 当字段为空时: "教学经验年限不能为空"
  - 当字段值小于0时: "教学经验年限不能为负数"

### Subjects
- **字段名**: Subjects
- **JSON键**: subjects
- **验证规则**: required, min=1
- **验证失败提示**: 
  - 当字段为空时: "教授科目不能为空"
  - 当字段元素数量小于1时: "至少需要选择一个教授科目"

### CertificateURLs
- **字段名**: CertificateURLs
- **JSON键**: certificate_urls
- **验证规则**: omitempty
- **验证失败提示**: 无特定验证规则，可为空

### Introduction
- **字段名**: Introduction
- **JSON键**: introduction
- **验证规则**: required, max=500
- **验证失败提示**: 
  - 当字段为空时: "个人介绍不能为空"
  - 当字段长度超过500字符时: "个人介绍长度不能超过500个字符"

### HourlyRate
- **字段名**: HourlyRate
- **JSON键**: hourly_rate
- **验证规则**: required, min=0
- **验证失败提示**: 
  - 当字段为空时: "小时费率不能为空"
  - 当字段值小于0时: "小时费率不能为负数"

### Location
- **字段名**: Location
- **JSON键**: location
- **验证规则**: omitempty, max=100
- **验证失败提示**: 
  - 当字段长度超过100字符时: "所在地长度不能超过100个字符"

## 丰富信息字段

### EducationDetails
- **字段名**: EducationDetails
- **JSON键**: education_details
- **验证规则**: omitempty
- **验证失败提示**: 无特定验证规则，可为空；若提供，需确保每个EducationDetail对象结构正确

### Certificates
- **字段名**: Certificates
- **JSON键**: certificates
- **验证规则**: omitempty
- **验证失败提示**: 无特定验证规则，可为空；若提供，需确保每个Certificate对象结构正确

### Awards
- **字段名**: Awards
- **JSON键**: awards
- **验证规则**: omitempty
- **验证失败提示**: 无特定验证规则，可为空；若提供，需确保每个Award对象结构正确

### TeachingHistory
- **字段名**: TeachingHistory
- **JSON键**: teaching_history
- **验证规则**: omitempty
- **验证失败提示**: 无特定验证规则，可为空；若提供，需确保每个TeachingExperience对象结构正确

### Skills
- **字段名**: Skills
- **JSON键**: skills
- **验证规则**: omitempty
- **验证失败提示**: 无特定验证规则，可为空

### Languages
- **字段名**: Languages
- **JSON键**: languages
- **验证规则**: omitempty
- **验证失败提示**: 无特定验证规则，可为空

### ResearchInterests
- **字段名**: ResearchInterests
- **JSON键**: research_interests
- **验证规则**: omitempty
- **验证失败提示**: 无特定验证规则，可为空

### Publications
- **字段名**: Publications
- **JSON键**: publications
- **验证规则**: omitempty
- **验证失败提示**: 无特定验证规则，可为空

### LinkedIn
- **字段名**: LinkedIn
- **JSON键**: linkedin
- **验证规则**: omitempty, max=200
- **验证失败提示**: 
  - 当字段长度超过200字符时: "LinkedIn链接长度不能超过200个字符"

### Website
- **字段名**: Website
- **JSON键**: website
- **验证规则**: omitempty, max=200
- **验证失败提示**: 
  - 当字段长度超过200字符时: "个人网站链接长度不能超过200个字符"

### WeChat
- **字段名**: WeChat
- **JSON键**: wechat
- **验证规则**: omitempty, max=50
- **验证失败提示**: 
  - 当字段长度超过50字符时: "微信账号长度不能超过50个字符"

### TeachingPhilosophy
- **字段名**: TeachingPhilosophy
- **JSON键**: teaching_philosophy
- **验证规则**: omitempty, max=1000
- **验证失败提示**: 
  - 当字段长度超过1000字符时: "教学理念长度不能超过1000个字符"

### TeachingStyle
- **字段名**: TeachingStyle
- **JSON键**: teaching_style
- **验证规则**: omitempty, max=500
- **验证失败提示**: 
  - 当字段长度超过500字符时: "教学风格长度不能超过500个字符"