-- MySQL 初始化脚本
-- 自动创建所有数据库和表

-- 创建 user_db 数据库
CREATE DATABASE IF NOT EXISTS user_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 使用 user_db
USE user_db;

-- 创建 users 表（如果不存在）
CREATE TABLE IF NOT EXISTS users (
    id BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT '用户ID',
    username VARCHAR(50) NOT NULL UNIQUE COMMENT '用户名',
    password VARCHAR(100) NOT NULL COMMENT '密码',
    email VARCHAR(100) NOT NULL COMMENT '邮箱',
    member_level TINYINT DEFAULT 0 COMMENT '会员等级: 0=普通, 1=银牌, 2=金牌',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    INDEX idx_username (username),
    INDEX idx_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

-- 创建 product_db 数据库
CREATE DATABASE IF NOT EXISTS product_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 使用 product_db
USE product_db;

-- 创建 products 表
CREATE TABLE IF NOT EXISTS products (
    id BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT '商品ID',
    name VARCHAR(100) NOT NULL COMMENT '商品名称',
    price DECIMAL(10,2) NOT NULL COMMENT '原价',
    stock INT DEFAULT 0 COMMENT '库存',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品表';

-- 插入测试数据（product_db）
INSERT INTO products (name, price, stock) VALUES
('iPhone 15', 999.99, 100),
('MacBook Pro', 1299.99, 50),
('iPad Air', 599.99, 200),
('Apple Watch', 399.99, 150),
('AirPods Pro', 249.99, 300);

-- 插入测试数据（user_db）
-- 注册时间不同，展示会员等级功能
INSERT INTO users (username, password, email, member_level, created_at) VALUES
('alice', 'password123', 'alice@test.com', 0, NOW()),
('bob', 'password123', 'bob@test.com', 1, DATE_SUB(NOW(), INTERVAL 45 DAY)),
('charlie', 'password123', 'charlie@test.com', 2, DATE_SUB(NOW(), INTERVAL 120 DAY)),
('david', 'password123', 'david@test.com', 0, NOW()),
('emma', 'password123', 'emma@test.com', 1, DATE_SUB(NOW(), INTERVAL 60 DAY));