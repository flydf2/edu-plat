# 增强的教师信息解析功能

## 概述

我们已经大幅增强了spider-service的内容解析功能，现在可以提取更多详细的教师相关信息。

## 新增字段

### 基本信息
- **教员编号** - 教师的唯一标识号
- **来自省份** - 教师的籍贯省份
- **出生年月** - 教师的出生年份
- **学历** - 教师的最高学历
- **住址** - 教师的居住地址
- **最近登陆时间** - 教师最后登录平台的时间
- **认证情况** - 教师的认证状态和等级
- **注册时间** - 教师在平台注册的时间

### 家教信息
- **自我描述/特长展示** - 教师的自我介绍和特长
- **可授课区域** - 教师可以授课的地理区域
- **可辅导方式** - 教师提供的辅导方式（上门、学生上门、网络等）
- **详细描述** - 更详细的授课描述
- **所获证书** - 教师获得的各种证书和荣誉
- **家教简历** - 教师的家教经历和成功案例
- **可教授科目** - 教师可以教授的学科和年级

### 教学能力
- **教学经验** - 教师从事教学工作的年限
- **职称** - 教师的专业职称（高级、中级、特级等）
- **教学成果** - 教师获得的教学奖项和荣誉
- **学术论文** - 教师发表的学术论文数量
- **教学方法** - 教师独特的教学方法
- **成功案例** - 教师的教学成功案例
- **网络教学支持** - 是否支持网络教学

## 使用方法

### 1. 运行增强的爬虫
```bash
cd services/spider-service
go run eduease_spider.go
```

### 2. 测试解析功能
```bash
chmod +x test_parse_enhanced.sh
./test_parse_enhanced.sh
```

### 3. 查看数据库结果
```sql
-- 查看所有字段
SELECT * FROM teachers ORDER BY created_at DESC LIMIT 5;

-- 查看特定信息
SELECT name, teacher_id, province, education, title, teaching_experience 
FROM teachers 
WHERE title IS NOT NULL;
```

## 数据库表结构

数据库表已自动更新，包含所有新字段：

```sql
CREATE TABLE teachers (
    id INT AUTO_INCREMENT PRIMARY KEY,
    platform_id VARCHAR(50) UNIQUE NOT NULL,
    platform VARCHAR(50) NOT NULL,
    url TEXT NOT NULL,
    name VARCHAR(100),
    gender VARCHAR(10),
    university VARCHAR(200),
    major VARCHAR(200),
    subjects TEXT,
    salary VARCHAR(100),
    location VARCHAR(200),
    -- 新增字段
    teacher_id VARCHAR(50),
    province VARCHAR(100),
    birth_year VARCHAR(50),
    education VARCHAR(100),
    address VARCHAR(200),
    last_login_time VARCHAR(100),
    certification VARCHAR(200),
    register_time VARCHAR(100),
    self_description TEXT,
    teaching_areas TEXT,
    teaching_methods TEXT,
    detailed_desc TEXT,
    certificates TEXT,
    teaching_resume TEXT,
    teaching_subjects TEXT,
    teaching_experience VARCHAR(50),
    title VARCHAR(100),
    achievements TEXT,
    academic_papers VARCHAR(100),
    teaching_method VARCHAR(200),
    success_cases TEXT,
    network_teaching VARCHAR(100),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_platform_id (platform_id),
    INDEX idx_created_at (created_at)
);
```

## 解析策略

### 1. 多模式匹配
每个字段都使用多种正则表达式模式进行匹配，提高提取成功率。

### 2. HTML结构分析
针对易教网的HTML结构特点，使用表格标签和内容标签进行精确提取。

### 3. 内容清理
自动清理HTML标签，提取纯文本内容。

### 4. 智能截断
对于长文本内容，智能截断并添加省略号。

## 示例输出

```
🔍 解析结果: 姓名=邱教员 性别=男 院校=北京师范大学 专业=高中物理 编号=26341 省份=山东 学历=本科毕业 授课区域=海淀,朝阳,东城,西城,崇文,宣武 辅导方式=本人上门,学生上门,网上辅导 职称=高级职称 教学经验=19年 网络教学=支持网络教学
```

## 注意事项

1. **编码处理**: 自动处理GB2312到UTF8的编码转换
2. **错误处理**: 包含重试机制和错误日志
3. **性能优化**: 使用随机延迟避免被反爬虫机制识别
4. **数据完整性**: 检查重复数据，避免重复插入

## 未来改进

- [ ] 添加更多平台的解析支持
- [ ] 实现增量更新机制
- [ ] 添加数据质量评估
- [ ] 支持更多数据导出格式
- [ ] 添加Web界面管理
