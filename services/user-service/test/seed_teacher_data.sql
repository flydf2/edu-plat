-- 教师测试数据插入脚本
-- 使用前请先确保相关表已创建

-- 插入用户基础信息（教师）
INSERT INTO users (id, username, email, password_hash, user_type, created_at, updated_at) VALUES
(1001, 'teacher_zhang', 'teacher@example.com', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'teacher', NOW(), NOW());

-- 插入教师详细信息
INSERT INTO teacher_profiles (
    user_id, real_name, avatar_url, email, phone, location, introduction,
    education, major, university, experience_years, hourly_rate, subjects,
    education_details, certificates, awards, teaching_history, skills,
    languages, research_interests, publications, linkedin, website,
    wechat, certificate_urls, teaching_philosophy, teaching_style,
    created_at, updated_at
) VALUES (
    1001, '张三', 'https://picsum.photos/120/120?random=1', 'teacher@example.com', '13800138000',
    '北京，中国', '10年教学经验，专注于编程和数学教育，致力于培养学生的逻辑思维和创新能力。',
    '硕士', '计算机科学与技术', '北京大学', 10, 200, '["编程","数学","数据科学","人工智能"]',
    '[{"degree":"硕士","school":"北京大学","major":"计算机科学与技术","graduationYear":"2018","gpa":"3.8/4.0","honors":["优秀毕业生","国家奖学金","ACM竞赛金牌"]},{"degree":"学士","school":"清华大学","major":"软件工程","graduationYear":"2016","gpa":"3.9/4.0","honors":["校级三好学生","数学建模竞赛一等奖"]}]',
    '[{"name":"教师资格证","issuer":"教育部","issueDate":"2019-03-15","expiryDate":null,"credentialId":"T2019001234"},{"name":"PMP项目管理认证","issuer":"PMI","issueDate":"2020-06-20","expiryDate":"2023-06-20","credentialId":"PMP1234567"},{"name":"AWS认证解决方案架构师","issuer":"Amazon Web Services","issueDate":"2021-09-10","expiryDate":"2024-09-10","credentialId":"AWS-ASA-2021-12345"}]',
    '[{"name":"优秀教师奖","issuer":"某教育机构","year":"2022","description":"表彰在教学质量和学生满意度方面的卓越表现"},{"name":"最佳课程设计奖","issuer":"在线教育峰会","year":"2021","description":"《Python数据分析》课程被评为年度最佳在线课程"},{"name":"技术创新奖","issuer":"科技公司","year":"2019","description":"在AI教育应用方面的突出贡献"}]',
    '[{"position":"高级讲师","institution":"某知名在线教育平台","duration":"2019年至今","description":"负责编程和数学课程的设计与教学，累计培养学生超过1000人","achievements":["课程满意度达95%","学生就业率提升30%","开发5门精品课程"]},{"position":"软件工程师/兼职讲师","institution":"某科技公司","duration":"2016-2019年","description":"负责核心产品开发，同时为内部员工提供技术培训","achievements":["技术分享50+场","培训新员工200+人","获得技术专家认证"]}]',
    '["算法设计","数据结构","机器学习","Web开发","移动应用开发"]',
    '["中文（母语）","英语（流利）","日语（基础）"]',
    '["人工智能教育应用","在线教育技术","学习行为分析","个性化学习系统"]',
    '["《现代编程教学方法论》2023年教育科学出版社","《AI驱动的个性化学习系统研究》2022年计算机教育期刊","《在线编程教育最佳实践》2021年教育技术前沿"]',
    'https://linkedin.com/in/zhangsan-teacher', 'https://teachers-zhangsan.com',
    'teacher_wechat', '[]', '每个学生都有独特的学习路径，教师的责任是发现并引导他们找到最适合自己的学习方式',
    '互动式教学，注重实践，通过项目驱动学习',
    NOW(), NOW()
);

-- 插入教育背景详情
INSERT INTO education_details (
    teacher_id, degree, school, major, graduation_year, gpa, honors, created_at
) VALUES
(1001, '硕士', '北京大学', '计算机科学与技术', '2018', '3.8/4.0', '优秀毕业生,国家奖学金,ACM竞赛金牌', NOW()),
(1001, '学士', '清华大学', '软件工程', '2016', '3.9/4.0', '校级三好学生,数学建模竞赛一等奖', NOW());

-- 插入证书信息
INSERT INTO certificates (
    teacher_id, name, issuer, issue_date, expiry_date, credential_id, created_at
) VALUES
(1001, '教师资格证', '教育部', '2019-03-15', NULL, 'T2019001234', NOW()),
(1001, 'PMP项目管理认证', 'PMI', '2020-06-20', '2023-06-20', 'PMP1234567', NOW()),
(1001, 'AWS认证解决方案架构师', 'Amazon Web Services', '2021-09-10', '2024-09-10', 'AWS-ASA-2021-12345', NOW());

-- 插入奖项信息
INSERT INTO awards (
    teacher_id, name, issuer, year, description, created_at
) VALUES
(1001, '优秀教师奖', '某教育机构', '2022', '表彰在教学质量和学生满意度方面的卓越表现', NOW()),
(1001, '最佳课程设计奖', '在线教育峰会', '2021', '《Python数据分析》课程被评为年度最佳在线课程', NOW()),
(1001, '技术创新奖', '科技公司', '2019', '在AI教育应用方面的突出贡献', NOW());

-- 插入教学经历
INSERT INTO teaching_experiences (
    teacher_id, position, institution, duration, description, achievements, created_at
) VALUES
(1001, '高级讲师', '某知名在线教育平台', '2019年至今', '负责编程和数学课程的设计与教学，累计培养学生超过1000人', '课程满意度达95%,学生就业率提升30%,开发5门精品课程', NOW()),
(1001, '软件工程师/兼职讲师', '某科技公司', '2016-2019年', '负责核心产品开发，同时为内部员工提供技术培训', '技术分享50+场,培训新员工200+人,获得技术专家认证', NOW());

-- 插入课程统计数据
INSERT INTO teacher_course_stats (
    teacher_id, course_name, students, completion_rate, rating, created_at, updated_at
) VALUES
(1001, 'JavaScript基础', 30, 85, 4.7, NOW(), NOW()),
(1001, 'React实战', 25, 78, 4.9, NOW(), NOW()),
(1001, '算法与数据结构', 40, 65, 4.6, NOW(), NOW()),
(1001, 'Python入门', 25, 90, 4.8, NOW(), NOW());

-- 验证插入的数据
SELECT '教师信息插入完成' as message;
SELECT * FROM teacher_profiles WHERE user_id = 1001;
SELECT * FROM education_details WHERE teacher_id = 1001;
SELECT * FROM certificates WHERE teacher_id = 1001;
SELECT * FROM awards WHERE teacher_id = 1001;
SELECT * FROM teaching_experiences WHERE teacher_id = 1001;
SELECT * FROM teacher_course_stats WHERE teacher_id = 1001;