# 数据库结构变更记录

## 创建日期
2024-01-15

## 变更目的
为支持教师统计功能，创建必要的数据表结构，包括教师信息、课程管理、学习记录等相关表。

## 变更内容

### 1. 新增表结构

#### 1.1 teacher_profiles (教师档案表)
```sql
CREATE TABLE teacher_profiles (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT NOT NULL,
  real_name VARCHAR(100) NOT NULL,
  avatar_url VARCHAR(500),
  education VARCHAR(50),
  major VARCHAR(100),
  university VARCHAR(200),
  experience_years INT DEFAULT 0,
  subjects JSON,
  grades JSON,
  certificate_urls JSON,
  introduction TEXT,
  hourly_rate DECIMAL(10,2) DEFAULT 0.00,
  location VARCHAR(200),
  verification_status ENUM('pending', 'verified', 'rejected') DEFAULT 'pending',
  rating DECIMAL(3,2) DEFAULT 0.00,
  total_students INT DEFAULT 0,
  total_hours INT DEFAULT 0,
  total_courses INT DEFAULT 0,
  teaching_style TEXT,
  skills JSON,
  languages JSON,
  research_interests JSON,
  publications JSON,
  linkedin VARCHAR(500),
  website VARCHAR(500),
  wechat VARCHAR(100),
  phone VARCHAR(20),
  email VARCHAR(100),
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_user_id (user_id),
  INDEX idx_verification_status (verification_status),
  INDEX idx_subjects ((CAST(subjects AS CHAR(100)))),
  INDEX idx_rating (rating),
  INDEX idx_experience_years (experience_years),
  INDEX idx_hourly_rate (hourly_rate)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
```

**字段说明：**
- `id`: 主键ID
- `user_id`: 关联用户ID
- `real_name`: 真实姓名
- `subjects`: 教学科目（JSON格式）
- `grades`: 教学年级（JSON格式）
- `hourly_rate`: 小时费率
- `verification_status`: 认证状态
- `rating`: 评分
- `total_students`: 学生总数
- `total_hours`: 授课总时长
- `total_courses`: 课程总数

#### 1.2 enrollments (课程报名表)
```sql
CREATE TABLE enrollments (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT NOT NULL,
  course_id BIGINT NOT NULL,
  teacher_id BIGINT NOT NULL,
  status ENUM('enrolled', 'completed', 'cancelled', 'refunded') DEFAULT 'enrolled',
  enrolled_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  completed_at TIMESTAMP NULL,
  progress INT DEFAULT 0,
  current_lesson_id BIGINT NULL,
  last_study_time TIMESTAMP NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_user_id (user_id),
  INDEX idx_course_id (course_id),
  INDEX idx_teacher_id (teacher_id),
  INDEX idx_status (status),
  UNIQUE KEY unique_enrollment (user_id, course_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
```

#### 1.3 chapters (课程章节表)
```sql
CREATE TABLE chapters (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  course_id BIGINT NOT NULL,
  title VARCHAR(200) NOT NULL,
  description TEXT,
  sort_order INT DEFAULT 0,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_course_id (course_id),
  INDEX idx_sort_order (sort_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
```

#### 1.4 lessons (课时表)
```sql
CREATE TABLE lessons (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  chapter_id BIGINT NOT NULL,
  title VARCHAR(200) NOT NULL,
  content TEXT,
  video_url VARCHAR(500),
  duration INT DEFAULT 0,
  sort_order INT DEFAULT 0,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_chapter_id (chapter_id),
  INDEX idx_sort_order (sort_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
```

#### 1.5 course_progress (课程进度表)
```sql
CREATE TABLE course_progress (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT NOT NULL,
  course_id BIGINT NOT NULL,
  lesson_id BIGINT NOT NULL,
  status ENUM('not_started', 'in_progress', 'completed') DEFAULT 'not_started',
  progress INT DEFAULT 0,
  study_time INT DEFAULT 0,
  completed_at TIMESTAMP NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_user_id (user_id),
  INDEX idx_course_id (course_id),
  INDEX idx_lesson_id (lesson_id),
  INDEX idx_status (status),
  UNIQUE KEY unique_progress (user_id, course_id, lesson_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
```

#### 1.6 learning_notes (学习笔记表)
```sql
CREATE TABLE learning_notes (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT NOT NULL,
  course_id BIGINT NOT NULL,
  lesson_id BIGINT NOT NULL,
  notes TEXT,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_user_id (user_id),
  INDEX idx_course_id (course_id),
  INDEX idx_lesson_id (lesson_id),
  UNIQUE KEY unique_notes (user_id, course_id, lesson_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
```

#### 1.7 study_records (学习记录表)
```sql
CREATE TABLE study_records (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT NOT NULL,
  course_id BIGINT NOT NULL,
  lesson_id BIGINT NOT NULL,
  duration INT DEFAULT 0,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_user_id (user_id),
  INDEX idx_course_id (course_id),
  INDEX idx_lesson_id (lesson_id),
  INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
```

#### 1.8 quiz_results (测验结果表)
```sql
CREATE TABLE quiz_results (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT NOT NULL,
  course_id BIGINT NOT NULL,
  lesson_id BIGINT NOT NULL,
  score INT DEFAULT 0,
  answers JSON,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_user_id (user_id),
  INDEX idx_course_id (course_id),
  INDEX idx_lesson_id (lesson_id),
  INDEX idx_score (score)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
```

#### 1.9 rating_summary (评分汇总表)
```sql
CREATE TABLE rating_summary (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  teacher_id BIGINT NOT NULL,
  average_rating DECIMAL(3,2) DEFAULT 0.00,
  total_ratings INT DEFAULT 0,
  rating_distribution JSON,
  last_updated TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_teacher_id (teacher_id),
  INDEX idx_average_rating (average_rating)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
```

#### 1.10 comments (评价表)
```sql
CREATE TABLE comments (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  teacher_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL,
  course_id BIGINT NULL,
  rating INT NOT NULL CHECK (rating >= 1 AND rating <= 5),
  comment TEXT,
  tags JSON,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_teacher_id (teacher_id),
  INDEX idx_user_id (user_id),
  INDEX idx_course_id (course_id),
  INDEX idx_rating (rating),
  INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
```

#### 1.11 score_records (成绩记录表)
```sql
CREATE TABLE score_records (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT NOT NULL,
  course_id BIGINT NOT NULL,
  lesson_id BIGINT NOT NULL,
  score DECIMAL(5,2) DEFAULT 0.00,
  max_score DECIMAL(5,2) DEFAULT 100.00,
  score_type ENUM('quiz', 'assignment', 'exam') DEFAULT 'quiz',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_user_id (user_id),
  INDEX idx_course_id (course_id),
  INDEX idx_lesson_id (lesson_id),
  INDEX idx_score (score)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
```

#### 1.12 class (课程安排表)
```sql
CREATE TABLE class (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  course_id BIGINT NOT NULL,
  teacher_id BIGINT NOT NULL,
  title VARCHAR(200) NOT NULL,
  start_time TIMESTAMP NOT NULL,
  end_time TIMESTAMP NOT NULL,
  status ENUM('scheduled', 'in_progress', 'completed', 'cancelled') DEFAULT 'scheduled',
  max_students INT DEFAULT 0,
  current_students INT DEFAULT 0,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_course_id (course_id),
  INDEX idx_teacher_id (teacher_id),
  INDEX idx_start_time (start_time),
  INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
```

### 2. 索引优化

#### 2.1 教师档案表索引
- `idx_user_id`: 用户ID索引，支持快速查找用户关联的教师信息
- `idx_verification_status`: 认证状态索引，支持按认证状态筛选
- `idx_subjects`: 学科索引，支持按学科筛选（JSON字段索引）
- `idx_rating`: 评分索引，支持按评分排序和筛选
- `idx_experience_years`: 经验年限索引，支持按经验筛选
- `idx_hourly_rate`: 小时费率索引，支持按价格筛选

#### 2.2 课程相关表索引
- `idx_course_id`: 课程ID索引，支持快速查找课程相关信息
- `idx_teacher_id`: 教师ID索引，支持按教师筛选
- `idx_user_id`: 用户ID索引，支持按用户筛选
- `idx_status`: 状态索引，支持按状态筛选

### 3. 示例数据

#### 3.1 教师档案示例数据
插入了6位示例教师，涵盖不同学科、经验和评分：
- 张老师：数学、物理，8年经验，评分4.9
- 李老师：英语，6年经验，评分4.8
- 王老师：语文、历史，5年经验，评分4.7
- 陈老师：化学、生物，7年经验，评分4.9
- 刘老师：数学，4年经验，评分4.8
- 赵老师：英语，3年经验，评分4.7

#### 3.2 课程示例数据
插入了6门示例课程，涵盖不同学科和难度级别

#### 3.3 报名和评价示例数据
插入了相应的报名记录和评价数据

### 4. 数据表关系

```
teacher_profiles (教师档案)
    ↓ (1:N)
courses (课程)
    ↓ (1:N)
chapters (章节)
    ↓ (1:N)
lessons (课时)

teacher_profiles (教师档案)
    ↓ (1:N)
enrollments (报名记录)
    ↓ (1:N)
course_progress (学习进度)

teacher_profiles (教师档案)
    ↓ (1:N)
comments (评价)
    ↓ (1:N)
rating_summary (评分汇总)

users (用户)
    ↓ (1:N)
enrollments (报名记录)
    ↓ (1:N)
study_records (学习记录)
```

### 5. 统计查询支持

#### 5.1 教师整体统计
- 教师总数、平均评分、平均价格、平均经验
- 课程总数、学生总数、授课总时长
- 学科分布、经验分布、评分分布

#### 5.2 教师个人统计
- 个人课程数、学生数、授课时长
- 收入统计、完成率、响应时间
- 最近课程、最近评价

#### 5.3 相似教师推荐
- 基于学科、经验、价格范围的智能推荐
- 支持自定义推荐数量

### 6. 注意事项

1. **JSON字段使用**: 使用JSON类型存储数组数据，支持灵活的数据结构
2. **索引优化**: 为常用查询字段创建索引，提高查询性能
3. **外键约束**: 暂未添加外键约束，需要在应用层保证数据一致性
4. **字符集**: 使用utf8mb4字符集，支持完整的Unicode字符
5. **时间戳**: 使用TIMESTAMP类型，自动管理创建和更新时间

### 7. 后续优化建议

1. **添加外键约束**: 在数据稳定后添加外键约束
2. **分区表**: 对于大数据量表考虑使用分区表
3. **读写分离**: 考虑主从复制，读写分离
4. **缓存策略**: 对于统计查询结果实施缓存策略
5. **数据归档**: 对于历史数据实施归档策略

## 更新记录

- 2024-01-15: 创建数据库结构变更记录文档
- 2024-01-15: 创建12个新表，支持教师统计功能
- 2024-01-15: 插入示例数据，验证表结构正确性
