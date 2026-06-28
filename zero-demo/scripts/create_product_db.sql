-- Task 1: 创建 product_db 数据库和 products 表

-- 创建数据库
CREATE DATABASE IF NOT EXISTS product_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 使用 product_db 数据库
USE product_db;

-- 创建 products 表
CREATE TABLE IF NOT EXISTS products (
    id BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT '商品ID',
    name VARCHAR(100) NOT NULL COMMENT '商品名称',
    price DECIMAL(10,2) NOT NULL COMMENT '原价',
    stock INT DEFAULT 0 COMMENT '库存',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品表';

-- 插入测试数据
INSERT INTO products (name, price, stock) VALUES ('iPhone 15', 999.99, 100);
INSERT INTO products (name, price, stock) VALUES ('MacBook Pro', 1299.99, 50);
INSERT INTO products (name, price, stock) VALUES ('iPad Air', 599.99, 200);

-- 验证数据
SELECT * FROM products;