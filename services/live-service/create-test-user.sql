-- 创建测试用户的SQL脚本
-- 用于测试WebSocket v2推流功能

-- 连接到数据库
USE live_service;

-- 检查用户表是否存在
SHOW TABLES LIKE '%user%';

-- 如果用户表不存在，创建用户表
CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    email VARCHAR(255),
    user_type ENUM('admin', 'teacher', 'student', 'test') DEFAULT 'test',
    status ENUM('active', 'inactive', 'banned') DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- 插入测试用户
INSERT INTO users (username, password, email, user_type, status) VALUES 
('testuser', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2uheWG/igi.', 'test@example.com', 'test', 'active')
ON DUPLICATE KEY UPDATE 
    password = VALUES(password),
    email = VALUES(email),
    user_type = VALUES(user_type),
    status = VALUES(status),
    updated_at = CURRENT_TIMESTAMP;

-- 检查房间表是否存在
SHOW TABLES LIKE '%room%';

-- 如果房间表不存在，创建房间表
CREATE TABLE IF NOT EXISTS live_service_rooms (
    id INT AUTO_INCREMENT PRIMARY KEY,
    room_id VARCHAR(100) UNIQUE NOT NULL,
    user_id INT NOT NULL,
    title VARCHAR(100) NOT NULL,
    description TEXT,
    cover_image VARCHAR(255),
    category VARCHAR(50),
    tags TEXT,
    status ENUM('created', 'live', 'ended', 'paused') DEFAULT 'created',
    stream_key VARCHAR(100) UNIQUE NOT NULL,
    stream_url VARCHAR(255),
    play_url VARCHAR(255),
    hls_play_url VARCHAR(255),
    record_url VARCHAR(255),
    viewer_count INT DEFAULT 0,
    like_count INT DEFAULT 0,
    share_count INT DEFAULT 0,
    duration INT DEFAULT 0,
    max_viewers INT DEFAULT 0,
    is_recording BOOLEAN DEFAULT FALSE,
    is_public BOOLEAN DEFAULT TRUE,
    started_at TIMESTAMP NULL,
    ended_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    FOREIGN KEY (user_id) REFERENCES users(id)
);

-- 插入测试房间
INSERT INTO live_service_rooms (
    room_id, 
    user_id, 
    title, 
    description, 
    category, 
    stream_key, 
    stream_url, 
    play_url, 
    status, 
    is_public
) VALUES 
(
    'test_room_001',
    (SELECT id FROM users WHERE username = 'testuser'),
    'WebSocket v2推流测试直播间',
    '用于测试WebSocket v2推流到OSSRS服务器的功能',
    'test',
    'test_stream_key_001',
    'rtmp://localhost:1935/live/test_stream_key_001',
    'http://localhost:8098/api/v1/live/live/test_room_001/index.m3u8',
    'created',
    TRUE
)
ON DUPLICATE KEY UPDATE 
    title = VALUES(title),
    description = VALUES(description),
    category = VALUES(category),
    stream_url = VALUES(stream_url),
    play_url = VALUES(play_url),
    updated_at = CURRENT_TIMESTAMP;

-- 显示创建的用户和房间
SELECT 'Users:' as info;
SELECT id, username, email, user_type, status, created_at FROM users;

SELECT 'Rooms:' as info;
SELECT id, room_id, user_id, title, category, stream_key, status, created_at FROM live_service_rooms;

-- 显示完整的房间信息
SELECT 
    r.id,
    r.room_id,
    r.title,
    r.description,
    r.category,
    r.stream_key,
    r.stream_url,
    r.play_url,
    r.status,
    u.username as owner,
    r.created_at
FROM live_service_rooms r
JOIN users u ON r.user_id = u.id
WHERE r.deleted_at IS NULL;
