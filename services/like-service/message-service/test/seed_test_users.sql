-- 消息服务测试用户数据插入脚本
-- 用于解决外键约束问题

USE message_service;

-- 插入基础用户数据（消息服务的users表结构较简单）
INSERT INTO users (username, nickname, avatar) VALUES
('test_user1', '测试用户1', 'https://picsum.photos/100/100?random=1'),
('test_user2', '测试用户2', 'https://picsum.photos/100/100?random=2'),
('test_user3', '测试用户3', 'https://picsum.photos/100/100?random=3'),
('admin_user', '管理员', 'https://picsum.photos/100/100?random=100');

-- 验证插入的数据
SELECT '用户数据插入完成' as message;
SELECT id, username, nickname, avatar FROM users ORDER BY id;