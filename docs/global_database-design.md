# 家教平台数据库设计

## 设计原则
mysql数据库账号密码
账号：root
密码：12345678

1. **微服务独立性：** 每个微服务拥有独立的数据库，避免跨库关联
2. **数据一致性：** 通过事件驱动和补偿机制保证最终一致性  
3. **避免嵌套查询：** 遵循用户规则，不使用复杂的嵌套查询
4. **读写分离：** 针对高并发场景设计主从架构

## 1. 用户服务数据库 (user_db)

### users - 用户基础表
```sql
CREATE TABLE users (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    username VARCHAR(50) UNIQUE NOT NULL COMMENT '用户名',
    email VARCHAR(100) UNIQUE NOT NULL COMMENT '邮箱',
    phone VARCHAR(20) UNIQUE COMMENT '手机号',
    password_hash VARCHAR(255) NOT NULL COMMENT '密码哈希',
    real_name VARCHAR(50) COMMENT '真实姓名',
    avatar_url VARCHAR(255) COMMENT '头像URL',
    gender TINYINT COMMENT '性别：1男，2女',
    birth_date DATE COMMENT '出生日期',
    role ENUM('student', 'teacher', 'admin') NOT NULL DEFAULT 'student' COMMENT '角色',
    status ENUM('active', 'inactive', 'banned') NOT NULL DEFAULT 'active' COMMENT '状态',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

### teacher_profiles - 教师详情表
```sql
CREATE TABLE teacher_profiles (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT NOT NULL COMMENT '用户ID',
    education VARCHAR(100) COMMENT '学历',
    major VARCHAR(50) COMMENT '专业',
    university VARCHAR(100) COMMENT '毕业院校',
    experience_years INT COMMENT '教学经验年数',
    subjects JSON COMMENT '教学科目',
    certificate_urls JSON COMMENT '证书图片URLs',
    introduction TEXT COMMENT '个人介绍',
    hourly_rate DECIMAL(10,2) COMMENT '课时费',
    location VARCHAR(100) COMMENT '所在地区',
    verification_status ENUM('pending', 'approved', 'rejected') DEFAULT 'pending' COMMENT '认证状态',
    rating DECIMAL(3,2) DEFAULT 0 COMMENT '评分',
    total_students INT DEFAULT 0 COMMENT '累计学生数',
    total_hours INT DEFAULT 0 COMMENT '累计授课时长',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_user_id (user_id),
    INDEX idx_subjects (subjects),
    INDEX idx_location (location),
    INDEX idx_rating (rating)
);
```

### student_profiles - 学生详情表
```sql
CREATE TABLE student_profiles (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT NOT NULL COMMENT '用户ID',
    grade VARCHAR(20) COMMENT '年级',
    school VARCHAR(100) COMMENT '学校',
    learning_subjects JSON COMMENT '学习科目',
    learning_goals TEXT COMMENT '学习目标',
    preferred_schedule JSON COMMENT '偏好时间',
    location VARCHAR(100) COMMENT '所在地区',
    parent_contact VARCHAR(20) COMMENT '家长联系方式',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_user_id (user_id),
    INDEX idx_grade (grade),
    INDEX idx_location (location)
);
```

## 2. 认证服务数据库 (auth_db)

### auth_tokens - 认证令牌表
```sql
CREATE TABLE auth_tokens (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT NOT NULL COMMENT '用户ID',
    token_hash VARCHAR(255) NOT NULL COMMENT 'Token哈希',
    token_type ENUM('access', 'refresh') NOT NULL COMMENT 'Token类型',
    expires_at TIMESTAMP NOT NULL COMMENT '过期时间',
    is_active BOOLEAN DEFAULT TRUE COMMENT '是否有效',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_user_id (user_id),
    INDEX idx_token_hash (token_hash),
    INDEX idx_expires_at (expires_at)
);
```

### login_logs - 登录日志表
```sql
CREATE TABLE login_logs (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT NOT NULL COMMENT '用户ID',
    login_type ENUM('password', 'wechat', 'qq') NOT NULL COMMENT '登录方式',
    ip_address VARCHAR(45) COMMENT 'IP地址',
    user_agent TEXT COMMENT '用户代理',
    device_info JSON COMMENT '设备信息',
    location VARCHAR(100) COMMENT '登录地点',
    is_success BOOLEAN NOT NULL COMMENT '是否成功',
    failure_reason VARCHAR(255) COMMENT '失败原因',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_user_id (user_id),
    INDEX idx_created_at (created_at)
);
```

## 3. 课程服务数据库 (course_db)

### course_categories - 课程分类表
```sql
CREATE TABLE course_categories (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(50) NOT NULL COMMENT '分类名称',
    parent_id BIGINT COMMENT '父分类ID',
    sort_order INT DEFAULT 0 COMMENT '排序',
    is_active BOOLEAN DEFAULT TRUE COMMENT '是否启用',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_parent_id (parent_id)
);
```

### courses - 课程表
```sql
CREATE TABLE courses (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    teacher_id BIGINT NOT NULL COMMENT '教师ID',
    category_id BIGINT NOT NULL COMMENT '分类ID',
    title VARCHAR(200) NOT NULL COMMENT '课程标题',
    description TEXT COMMENT '课程描述',
    cover_image VARCHAR(255) COMMENT '封面图片',
    price DECIMAL(10,2) NOT NULL COMMENT '价格',
    duration INT NOT NULL COMMENT '课程时长(分钟)',
    difficulty_level ENUM('beginner', 'intermediate', 'advanced') NOT NULL COMMENT '难度等级',
    max_students INT DEFAULT 1 COMMENT '最大学生数',
    teaching_mode ENUM('online', 'offline', 'both') NOT NULL COMMENT '教学模式',
    course_type ENUM('one_on_one', 'small_group', 'large_class') NOT NULL COMMENT '课程类型',
    tags JSON COMMENT '标签',
    status ENUM('draft', 'published', 'suspended') DEFAULT 'draft' COMMENT '状态',
    view_count INT DEFAULT 0 COMMENT '浏览次数',
    enrollment_count INT DEFAULT 0 COMMENT '报名人数',
    rating DECIMAL(3,2) DEFAULT 0 COMMENT '评分',
    review_count INT DEFAULT 0 COMMENT '评价数量',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_teacher_id (teacher_id),
    INDEX idx_category_id (category_id),
    INDEX idx_status (status),
    INDEX idx_price (price),
    INDEX idx_rating (rating),
    INDEX idx_created_at (created_at)
);
```

### course_schedules - 课程安排表
```sql
CREATE TABLE course_schedules (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    course_id BIGINT NOT NULL COMMENT '课程ID',
    start_time TIMESTAMP NOT NULL COMMENT '开始时间',
    end_time TIMESTAMP NOT NULL COMMENT '结束时间',
    repeat_type ENUM('once', 'daily', 'weekly', 'monthly') DEFAULT 'once' COMMENT '重复类型',
    repeat_until DATE COMMENT '重复截止日期',
    max_students INT COMMENT '最大学生数',
    current_students INT DEFAULT 0 COMMENT '当前学生数',
    status ENUM('available', 'full', 'cancelled') DEFAULT 'available' COMMENT '状态',
    location VARCHAR(255) COMMENT '上课地点',
    online_room_url VARCHAR(255) COMMENT '在线教室链接',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_course_id (course_id),
    INDEX idx_start_time (start_time),
    INDEX idx_status (status)
);
```

## 4. 订单服务数据库 (order_db)

### orders - 订单表
```sql
CREATE TABLE orders (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    order_no VARCHAR(32) UNIQUE NOT NULL COMMENT '订单号',
    student_id BIGINT NOT NULL COMMENT '学生ID',
    teacher_id BIGINT NOT NULL COMMENT '教师ID',
    course_id BIGINT NOT NULL COMMENT '课程ID',
    schedule_id BIGINT COMMENT '课程安排ID',
    total_amount DECIMAL(10,2) NOT NULL COMMENT '总金额',
    discount_amount DECIMAL(10,2) DEFAULT 0 COMMENT '优惠金额',
    actual_amount DECIMAL(10,2) NOT NULL COMMENT '实付金额',
    lesson_count INT NOT NULL COMMENT '课时数量',
    status ENUM('pending', 'paid', 'confirmed', 'in_progress', 'completed', 'cancelled', 'refunded') DEFAULT 'pending' COMMENT '订单状态',
    payment_status ENUM('unpaid', 'paid', 'refunded') DEFAULT 'unpaid' COMMENT '支付状态',
    expired_at TIMESTAMP COMMENT '过期时间',
    paid_at TIMESTAMP NULL COMMENT '支付时间',
    confirmed_at TIMESTAMP NULL COMMENT '确认时间',
    completed_at TIMESTAMP NULL COMMENT '完成时间',
    cancelled_at TIMESTAMP NULL COMMENT '取消时间',
    cancel_reason VARCHAR(255) COMMENT '取消原因',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_order_no (order_no),
    INDEX idx_student_id (student_id),
    INDEX idx_teacher_id (teacher_id),
    INDEX idx_course_id (course_id),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at)
);
```

### lessons - 课时记录表
```sql
CREATE TABLE lessons (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    order_id BIGINT NOT NULL COMMENT '订单ID',
    lesson_no INT NOT NULL COMMENT '课时序号',
    scheduled_start_time TIMESTAMP NOT NULL COMMENT '计划开始时间',
    scheduled_end_time TIMESTAMP NOT NULL COMMENT '计划结束时间',
    actual_start_time TIMESTAMP NULL COMMENT '实际开始时间',
    actual_end_time TIMESTAMP NULL COMMENT '实际结束时间',
    duration_minutes INT COMMENT '实际时长',
    status ENUM('scheduled', 'in_progress', 'completed', 'cancelled', 'missed') DEFAULT 'scheduled' COMMENT '状态',
    teaching_content TEXT COMMENT '教学内容',
    homework TEXT COMMENT '作业',
    teacher_notes TEXT COMMENT '教师备注',
    student_notes TEXT COMMENT '学生备注',
    location VARCHAR(255) COMMENT '上课地点',
    online_room_url VARCHAR(255) COMMENT '在线教室链接',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_order_id (order_id),
    INDEX idx_status (status),
    INDEX idx_scheduled_start_time (scheduled_start_time)
);
```

### refunds - 退款表
```sql
CREATE TABLE refunds (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    order_id BIGINT NOT NULL COMMENT '订单ID',
    refund_no VARCHAR(32) UNIQUE NOT NULL COMMENT '退款单号',
    refund_amount DECIMAL(10,2) NOT NULL COMMENT '退款金额',
    reason VARCHAR(255) NOT NULL COMMENT '退款原因',
    status ENUM('pending', 'approved', 'rejected', 'processing', 'completed') DEFAULT 'pending' COMMENT '退款状态',
    applicant_id BIGINT NOT NULL COMMENT '申请人ID',
    approver_id BIGINT COMMENT '审批人ID',
    processed_at TIMESTAMP NULL COMMENT '处理时间',
    completed_at TIMESTAMP NULL COMMENT '完成时间',
    admin_notes TEXT COMMENT '管理员备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_order_id (order_id),
    INDEX idx_refund_no (refund_no),
    INDEX idx_status (status),
    INDEX idx_applicant_id (applicant_id)
);
```

## 5. 支付服务数据库 (payment_db)

### payments - 支付记录表
```sql
CREATE TABLE payments (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    payment_no VARCHAR(32) UNIQUE NOT NULL COMMENT '支付单号',
    order_id BIGINT NOT NULL COMMENT '订单ID',
    user_id BIGINT NOT NULL COMMENT '用户ID',
    amount DECIMAL(10,2) NOT NULL COMMENT '支付金额',
    payment_method ENUM('wechat', 'alipay', 'bank_card', 'balance') NOT NULL COMMENT '支付方式',
    third_party_no VARCHAR(64) COMMENT '第三方交易号',
    status ENUM('pending', 'success', 'failed', 'cancelled', 'refunded') DEFAULT 'pending' COMMENT '支付状态',
    paid_at TIMESTAMP NULL COMMENT '支付完成时间',
    callback_data JSON COMMENT '回调数据',
    failure_reason VARCHAR(255) COMMENT '失败原因',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_payment_no (payment_no),
    INDEX idx_order_id (order_id),
    INDEX idx_user_id (user_id),
    INDEX idx_third_party_no (third_party_no),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at)
);
```

## 6. 匹配服务数据库 (matching_db)

### matching_preferences - 匹配偏好表
```sql
CREATE TABLE matching_preferences (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT NOT NULL COMMENT '用户ID',
    user_type ENUM('student', 'teacher') NOT NULL COMMENT '用户类型',
    subjects JSON COMMENT '科目偏好',
    location VARCHAR(100) COMMENT '地区偏好',
    teaching_mode ENUM('online', 'offline', 'both') COMMENT '教学模式偏好',
    price_range JSON COMMENT '价格区间',
    schedule_preferences JSON COMMENT '时间偏好',
    other_requirements TEXT COMMENT '其他要求',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_user_id (user_id)
);
```

### matching_requests - 匹配请求表
```sql
CREATE TABLE matching_requests (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    requester_id BIGINT NOT NULL COMMENT '请求者ID',
    target_id BIGINT NOT NULL COMMENT '目标用户ID',
    request_type ENUM('student_to_teacher', 'teacher_to_student') NOT NULL COMMENT '请求类型',
    message TEXT COMMENT '请求消息',
    status ENUM('pending', 'accepted', 'rejected', 'expired') DEFAULT 'pending' COMMENT '状态',
    responded_at TIMESTAMP NULL COMMENT '响应时间',
    expired_at TIMESTAMP NOT NULL COMMENT '过期时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_requester_id (requester_id),
    INDEX idx_target_id (target_id),
    INDEX idx_status (status),
    INDEX idx_expired_at (expired_at)
);
```

## 7. 消息服务数据库 (message_db)

### chat_rooms - 聊天室表
```sql
CREATE TABLE chat_rooms (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    room_type ENUM('private', 'group') NOT NULL COMMENT '房间类型',
    name VARCHAR(100) COMMENT '房间名称',
    avatar VARCHAR(255) COMMENT '房间头像',
    creator_id BIGINT NOT NULL COMMENT '创建者ID',
    last_message_id BIGINT COMMENT '最后消息ID',
    last_activity_at TIMESTAMP COMMENT '最后活跃时间',
    is_active BOOLEAN DEFAULT TRUE COMMENT '是否活跃',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_creator_id (creator_id),
    INDEX idx_last_activity_at (last_activity_at)
);
```

### chat_room_members - 聊天室成员表
```sql
CREATE TABLE chat_room_members (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    room_id BIGINT NOT NULL COMMENT '房间ID',
    user_id BIGINT NOT NULL COMMENT '用户ID',
    role ENUM('member', 'admin') DEFAULT 'member' COMMENT '角色',
    joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_read_message_id BIGINT COMMENT '最后已读消息ID',
    is_active BOOLEAN DEFAULT TRUE COMMENT '是否活跃',
    UNIQUE KEY uk_room_user (room_id, user_id),
    INDEX idx_user_id (user_id)
);
```

### messages - 消息表
```sql
CREATE TABLE messages (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    room_id BIGINT NOT NULL COMMENT '房间ID',
    sender_id BIGINT NOT NULL COMMENT '发送者ID',
    message_type ENUM('text', 'image', 'file', 'voice', 'video', 'system') NOT NULL COMMENT '消息类型',
    content TEXT COMMENT '消息内容',
    file_url VARCHAR(255) COMMENT '文件URL',
    file_size BIGINT COMMENT '文件大小',
    reply_to_message_id BIGINT COMMENT '回复的消息ID',
    is_deleted BOOLEAN DEFAULT FALSE COMMENT '是否删除',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_room_id (room_id),
    INDEX idx_sender_id (sender_id),
    INDEX idx_created_at (created_at)
);
```

## 8. 评价服务数据库 (review_db)

### reviews - 评价表
```sql
CREATE TABLE reviews (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    reviewer_id BIGINT NOT NULL COMMENT '评价者ID',
    reviewee_id BIGINT NOT NULL COMMENT '被评价者ID',
    target_type ENUM('teacher', 'course') NOT NULL COMMENT '评价目标类型',
    target_id BIGINT NOT NULL COMMENT '目标ID',
    order_id BIGINT COMMENT '关联订单ID',
    rating INT NOT NULL COMMENT '评分(1-5)',
    content TEXT COMMENT '评价内容',
    tags JSON COMMENT '评价标签',
    images JSON COMMENT '评价图片',
    is_anonymous BOOLEAN DEFAULT FALSE COMMENT '是否匿名',
    status ENUM('published', 'hidden', 'reported') DEFAULT 'published' COMMENT '状态',
    helpful_count INT DEFAULT 0 COMMENT '有用数',
    report_count INT DEFAULT 0 COMMENT '举报数',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_reviewer_id (reviewer_id),
    INDEX idx_reviewee_id (reviewee_id),
    INDEX idx_target (target_type, target_id),
    INDEX idx_order_id (order_id),
    INDEX idx_rating (rating),
    INDEX idx_created_at (created_at)
);
```

## 9. 直播服务数据库 (live_db)

### live_rooms - 直播间表
```sql
CREATE TABLE live_rooms (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    room_no VARCHAR(32) UNIQUE NOT NULL COMMENT '房间号',
    teacher_id BIGINT NOT NULL COMMENT '教师ID',
    course_id BIGINT COMMENT '关联课程ID',
    title VARCHAR(200) NOT NULL COMMENT '直播标题',
    description TEXT COMMENT '直播描述',
    cover_image VARCHAR(255) COMMENT '封面图',
    max_viewers INT DEFAULT 100 COMMENT '最大观看人数',
    current_viewers INT DEFAULT 0 COMMENT '当前观看人数',
    status ENUM('scheduled', 'live', 'ended', 'cancelled') DEFAULT 'scheduled' COMMENT '状态',
    stream_url VARCHAR(255) COMMENT '推流地址',
    play_url VARCHAR(255) COMMENT '播放地址',
    record_url VARCHAR(255) COMMENT '录像地址',
    scheduled_start_time TIMESTAMP COMMENT '计划开始时间',
    actual_start_time TIMESTAMP NULL COMMENT '实际开始时间',
    end_time TIMESTAMP NULL COMMENT '结束时间',
    duration_minutes INT COMMENT '直播时长',
    total_views INT DEFAULT 0 COMMENT '总观看次数',
    peak_viewers INT DEFAULT 0 COMMENT '峰值观看人数',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_room_no (room_no),
    INDEX idx_teacher_id (teacher_id),
    INDEX idx_course_id (course_id),
    INDEX idx_status (status),
    INDEX idx_scheduled_start_time (scheduled_start_time)
);
```

## 索引策略

1. **主键索引：** 所有表都使用自增主键
2. **外键索引：** 为关联字段创建索引，如user_id、course_id等
3. **查询索引：** 为常用查询条件创建索引，如状态、时间等
4. **复合索引：** 为多字段查询创建复合索引
5. **唯一索引：** 为业务唯一字段创建唯一索引

## 分库分表策略

### 分库策略
- 按业务领域分库，每个微服务独立数据库
- 用户量大的表考虑按用户ID哈希分库

### 分表策略
- 历史数据表按时间分表（如按月）
- 日志类表按日期分表
- 大数据量表按ID范围分表

## 缓存策略

### Redis缓存设计
```
用户信息缓存：user:{user_id}
课程信息缓存：course:{course_id}
教师信息缓存：teacher:{teacher_id}
热门课程缓存：hot_courses
搜索结果缓存：search:{hash}
```

### 缓存过期时间
- 用户基础信息：30分钟
- 课程信息：1小时
- 搜索结果：15分钟
- 热门数据：5分钟

## 数据同步策略

### 事件驱动同步
- 用户信息变更事件
- 订单状态变更事件
- 课程信息变更事件
- 支付状态变更事件

### 补偿机制
- 定时任务检查数据一致性
- 失败重试机制
- 人工干预机制

这个数据库设计完全遵循了微服务架构的原则，每个服务都有独立的数据库，避免了跨服务的复杂查询，并且符合你提出的不使用嵌套查询的要求。 