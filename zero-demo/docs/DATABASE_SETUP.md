# 数据库设置说明

由于 MySQL 命令行工具不在系统 PATH 中，请手动执行以下 SQL 脚本。

## 方法 1: 使用 MySQL Workbench 或其他 MySQL 客户端工具

1. 连接到 MySQL 服务器（localhost:3306, 用户: root, 密码: 123456）
2. 打开并执行以下脚本：
   - `scripts/create_product_db.sql` - 创建 product_db 和 products 表
   - `scripts/add_member_level.sql` - 修改 users 表添加会员等级

## 方法 2: 使用命令行（如果 MySQL 在 PATH 中）

```powershell
# 执行 product_db 创建脚本
Get-Content zero-demo\scripts\create_product_db.sql | mysql -uroot -p123456

# 执行 member_level 添加脚本
Get-Content zero-demo\scripts\add_member_level.sql | mysql -uroot -p123456
```

## 验证

执行完成后，可以验证：

```sql
-- 查看 product_db
SHOW DATABASES LIKE 'product_db';

-- 查看 products 表结构
USE product_db;
DESC products;

-- 查看 products 数据
SELECT * FROM products;

-- 查看 users 表结构（应该有 member_level 字段）
USE user_db;
DESC users;
```

## 预期结果

### product_db.products 表
- 应有 6 个字段：id, name, price, stock, created_at, updated_at
- 应有 3 条测试数据：iPhone 15, MacBook Pro, iPad Air

### user_db.users 表
- 应新增 member_level 字段（TINYINT）
- 用户应根据注册时间自动设置会员等级