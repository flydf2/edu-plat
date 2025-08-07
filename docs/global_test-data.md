# 家教平台测试数据

## 用户服务测试数据

### users 表
| id | username | email | phone | password_hash | real_name | avatar_url | gender | birth_date | role | status |
|----|----------|-------|-------|---------------|-----------|------------|--------|------------|------|--------|
| 1 | student1 | student1@example.com | 13800138001 | hashed_password_1 | 张三 | https://example.com/avatar1.jpg | 1 | 2005-01-15 | student | active |
| 2 | student2 | student2@example.com | 13800138002 | hashed_password_2 | 李四 | https://example.com/avatar2.jpg | 2 | 2006-03-20 | student | active |
| 3 | teacher1 | teacher1@example.com | 13800138003 | hashed_password_3 | 王五 | https://example.com/avatar3.jpg | 1 | 1990-05-10 | teacher | active |
| 4 | teacher2 | teacher2@example.com | 13800138004 | hashed_password_4 | 赵六 | https://example.com/avatar4.jpg | 2 | 1985-07-25 | teacher | active |
| 5 | admin | admin@example.com | 13800138005 | hashed_password_5 | 管理员 | https://example.com/avatar5.jpg | 1 | 1980-10-01 | admin | active |

### teacher_profiles 表
| id | user_id | education | major | university | experience_years | subjects | certificate_urls | introduction | hourly_rate | location | verification_status | rating | total_students | total_hours |
|----|---------|-----------|-------|------------|------------------|----------|------------------|--------------|-------------|----------|---------------------|--------|----------------|-------------|
| 1 | 3 | 本科 | 数学 | 北京大学 | 5 | ["数学", "物理"] | ["https://example.com/cert1.jpg", "https://example.com/cert2.jpg"] | 5年教学经验，擅长数学和物理辅导 | 200.00 | 北京市 | approved | 4.8 | 50 | 500 |
| 2 | 4 | 硕士 | 英语 | 清华大学 | 8 | ["英语", "文学"] | ["https://example.com/cert3.jpg", "https://example.com/cert4.jpg"] | 8年英语教学经验，专业八级，口语流利 | 260.00 | 上海市 | approved | 4.9 | 80 | 800 |

### student_profiles 表
| id | user_id | grade | school | learning_subjects | learning_goals | preferred_schedule | location | parent_contact |
|----|---------|-------|--------|------------------|----------------|---------------------|----------|-----------------|
| 1 | 1 | 高一 | 北京四中 | ["数学", "物理", "化学"] | 提高理科成绩，备战高考 | ["周一19:00-21:00", "周三19:00-21:00", "周六14:00-16:00"] | 北京市 | 13800138006 |
| 2 | 2 | 初三 | 上海中学 | ["数学", "英语", "语文"] | 提高全科成绩，备战中考 | ["周二18:00-20:00", "周四18:00-20:00", "周日10:00-12:00"] | 上海市 | 13800138007 |

## 使用说明

1. 以上测试数据已插入到user_db数据库中
2. 可以使用这些账号进行登录测试：
   - 学生：student1/hashed_password_1
   - 教师：teacher1/hashed_password_3
   - 管理员：admin/hashed_password_5
3. 所有接口都应该能够返回正常数据