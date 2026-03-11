# 数据质量检查功能说明

## 概述

本爬虫程序实现了智能数据质量检查功能，确保只有数据完整性达到要求的教师信息才会被保存到数据库中。

## 数据质量检查标准

### 1. 关键字段检查
以下5个关键字段中，至少要有3个有值：
- 姓名 (Name)
- 教员编号 (TeacherID)
- 院校 (University)
- 专业 (Major)
- 科目 (Subjects)

### 2. 整体完整性检查
所有32个字段中，至少要有60%的字段有值。

## 字段列表

### 基础信息字段
1. PlatformID - 平台ID
2. URL - 详情页URL
3. Name - 姓名
4. Gender - 性别
5. University - 院校
6. Major - 专业
7. Subjects - 科目
8. Salary - 薪资
9. Location - 地点

### 扩展信息字段
10. TeacherID - 教员编号
11. Province - 来自省份
12. BirthYear - 出生年月
13. Education - 学历
14. Address - 住址
15. LastLoginTime - 最近登陆时间
16. Certification - 认证情况
17. RegisterTime - 注册时间
18. SelfDescription - 自我描述
19. TeachingAreas - 可授课区域
20. TeachingMethods - 可辅导方式
21. DetailedDesc - 详细描述
22. Certificates - 所获证书
23. TeachingResume - 家教简历
24. TeachingSubjects - 可教授科目
25. TeachingExperience - 教学经验
26. Title - 职称
27. Achievements - 教学成果
28. AcademicPapers - 学术论文
29. TeachingMethod - 教学方法
30. SuccessCases - 成功案例
31. NetworkTeaching - 网络教学支持
32. CreatedAt - 创建时间

## 数据质量检查流程

1. **解析阶段**: 使用多种策略（DOM解析 + 关键字匹配）提取所有字段
2. **质量评估**: 计算关键字段和整体字段的完整性
3. **过滤决策**: 只有通过质量检查的教师信息才会被保存
4. **数据保存**: 将高质量数据保存到MySQL数据库

## 使用方法

### 运行爬虫
```bash
# 编译程序
go build eduease_spider.go

# 运行爬虫
./eduease_spider
```

### 测试数据质量检查
```bash
# 运行测试脚本
./test_data_quality.sh
```

## 配置选项

可以在 `LoadConfig()` 函数中调整以下参数：
- `MaxPages`: 最大爬取页数（默认200页）
- `DelayBetweenPages`: 页面间延迟（默认5秒）
- `DelayBetweenTeachers`: 教师间延迟（默认3秒）
- `MaxRetries`: 最大重试次数（默认3次）

## 数据质量检查的优势

1. **提高数据质量**: 只保存完整度高的教师信息
2. **减少无效数据**: 过滤掉信息不完整的记录
3. **智能解析**: 结合DOM解析和关键字匹配两种策略
4. **灵活配置**: 可以根据需要调整质量检查标准
5. **实时反馈**: 显示每个教师的数据质量状态

## 监控和调试

程序运行时会显示：
- 每个教师的数据质量状态
- 被跳过的教师原因（数据质量不足）
- 成功保存的教师数量
- 整体爬取统计信息

## 数据库结构

程序会自动检查并添加缺失的列，确保数据库表结构与代码匹配。所有文本字段都使用 `utf8mb4_unicode_ci` 编码，支持中文字符。

## 注意事项

1. 确保MySQL服务正在运行
2. 检查数据库连接参数（用户名、密码、数据库名）
3. 网络连接稳定，避免爬取中断
4. 遵守网站的robots.txt规则
5. 合理设置延迟时间，避免对目标网站造成压力
