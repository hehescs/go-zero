-- Task 2: 修改 users 表添加会员等级字段

-- 使用 user_db 数据库
USE user_db;

-- 添加 member_level 字段
ALTER TABLE users ADD COLUMN member_level TINYINT DEFAULT 0 COMMENT '会员等级: 0=普通, 1=银牌, 2=金牌';

-- 根据注册时间设置会员等级（可选）
-- 注册超过 90 天的用户设为金牌会员
UPDATE users SET member_level = 2 WHERE created_at < DATE_SUB(NOW(), INTERVAL 90 DAY);

-- 注册 30-90 天的用户设为银牌会员
UPDATE users SET member_level = 1 WHERE created_at < DATE_SUB(NOW(), INTERVAL 30 DAY) AND created_at >= DATE_SUB(NOW(), INTERVAL 90 DAY);

-- 验证字段已添加
DESC users;

-- 查看用户和等级
SELECT id, username, email, created_at, member_level FROM users;