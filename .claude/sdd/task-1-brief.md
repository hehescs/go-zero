# Task 1 Brief: 数据库准备 - 创建 product_db 和 products 表

## 任务目标
创建 product_db 数据库和 products 表，插入测试数据

## 详细步骤

### Step 1: 连接 MySQL 并创建数据库

执行 SQL：
```sql
CREATE DATABASE IF NOT EXISTS product_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

命令：
```bash
mysql -uroot -p123456 -e "CREATE DATABASE IF NOT EXISTS product_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
```

### Step 2: 创建 products 表

执行 SQL：
```sql
USE product_db;
CREATE TABLE IF NOT EXISTS products (
    id BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT '商品ID',
    name VARCHAR(100) NOT NULL COMMENT '商品名称',
    price DECIMAL(10,2) NOT NULL COMMENT '原价',
    stock INT DEFAULT 0 COMMENT '库存',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品表';
```

命令：
```bash
mysql -uroot -p123456 product_db -e "CREATE TABLE IF NOT EXISTS products (
    id BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT '商品ID',
    name VARCHAR(100) NOT NULL COMMENT '商品名称',
    price DECIMAL(10,2) NOT NULL COMMENT '原价',
    stock INT DEFAULT 0 COMMENT '库存',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品表';"
```

### Step 3: 验证表结构

查询表结构：
```bash
mysql -uroot -p123456 product_db -e "DESC products;"
```

预期输出：应看到所有字段定义。

### Step 4: 插入测试数据

插入示例商品：
```bash
mysql -uroot -p123456 product_db -e "INSERT INTO products (name, price, stock) VALUES ('iPhone 15', 999.99, 100);
INSERT INTO products (name, price, stock) VALUES ('MacBook Pro', 1299.99, 50);
INSERT INTO products (name, price, stock) VALUES ('iPad Air', 599.99, 200);"
```

### Step 5: 验证测试数据

查询数据：
```bash
mysql -uroot -p123456 product_db -e "SELECT * FROM products;"
```

预期输出：应看到 3 条商品记录。

## 验收标准
- product_db 数据库已创建
- products 表结构正确（包含 id, name, price, stock, created_at, updated_at）
- 已插入 3 条测试数据

## 注意事项
- MySQL 连接：root:123456@tcp(localhost:3306)
- 使用 utf8mb4 字符集
- 表引擎使用 InnoDB