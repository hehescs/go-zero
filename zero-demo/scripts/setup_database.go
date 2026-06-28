package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	// 连接到 MySQL 服务器（不指定数据库）
	db, err := sql.Open("mysql", "root:123456@tcp(localhost:3306)/")
	if err != nil {
		log.Fatalf("连接 MySQL 失败: %v", err)
	}
	defer db.Close()

	// 测试连接
	if err := db.Ping(); err != nil {
		log.Fatalf("MySQL 连接测试失败: %v", err)
	}
	fmt.Println("✅ MySQL 连接成功")

	// 1. 创建 product_db 数据库
	fmt.Println("\n📝 Step 1: 创建 product_db 数据库...")
	_, err = db.Exec(`CREATE DATABASE IF NOT EXISTS product_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci`)
	if err != nil {
		log.Printf("⚠️ 创建 product_db 失败: %v", err)
	} else {
		fmt.Println("✅ product_db 数据库已创建")
	}

	// 2. 创建 products 表
	fmt.Println("\n📝 Step 2: 创建 products 表...")
	productDB, err := sql.Open("mysql", "root:123456@tcp(localhost:3306)/product_db")
	if err != nil {
		log.Fatalf("连接 product_db 失败: %v", err)
	}
	defer productDB.Close()

	createTableSQL := `
CREATE TABLE IF NOT EXISTS products (
    id BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT '商品ID',
    name VARCHAR(100) NOT NULL COMMENT '商品名称',
    price DECIMAL(10,2) NOT NULL COMMENT '原价',
    stock INT DEFAULT 0 COMMENT '库存',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品表'`

	_, err = productDB.Exec(createTableSQL)
	if err != nil {
		log.Printf("⚠️ 创建 products 表失败: %v", err)
	} else {
		fmt.Println("✅ products 表已创建")
	}

	// 3. 插入测试数据
	fmt.Println("\n📝 Step 3: 插入测试数据...")
	testData := []struct {
		name  string
		price float64
		stock int
	}{
		{"iPhone 15", 999.99, 100},
		{"MacBook Pro", 1299.99, 50},
		{"iPad Air", 599.99, 200},
	}

	for _, item := range testData {
		_, err = productDB.Exec(
			"INSERT INTO products (name, price, stock) VALUES (?, ?, ?)",
			item.name, item.price, item.stock,
		)
		if err != nil {
			log.Printf("⚠️ 插入 %s 失败: %v", item.name, err)
		} else {
			fmt.Printf("✅ 已插入: %s (价格: %.2f, 库存: %d)\n", item.name, item.price, item.stock)
		}
	}

	// 4. 验证 products 表数据
	fmt.Println("\n📝 Step 4: 验证 products 表数据...")
	rows, err := productDB.Query("SELECT id, name, price, stock FROM products")
	if err != nil {
		log.Printf("⚠️ 查询 products 失败: %v", err)
	} else {
		defer rows.Close()
		fmt.Println("\n商品列表：")
		fmt.Println("ID | 名称 | 价格 | 库存")
		fmt.Println("---|------|------|------")
		for rows.Next() {
			var id int64
			var name string
			var price float64
			var stock int
			if err := rows.Scan(&id, &name, &price, &stock); err != nil {
				log.Printf("读取数据失败: %v", err)
			} else {
				fmt.Printf("%d | %s | %.2f | %d\n", id, name, price, stock)
			}
		}
	}

	// 5. 修改 users 表添加 member_level 字段
	fmt.Println("\n📝 Step 5: 修改 users 表添加 member_level 字段...")
	userDB, err := sql.Open("mysql", "root:123456@tcp(localhost:3306)/user_db")
	if err != nil {
		log.Fatalf("连接 user_db 失败: %v", err)
	}
	defer userDB.Close()

	// 检查字段是否已存在
	var columnExists bool
	rows2, err := userDB.Query("SHOW COLUMNS FROM users LIKE 'member_level'")
	if err != nil {
		log.Printf("⚠️ 查询字段失败: %v", err)
	} else {
		columnExists = rows2.Next()
		rows2.Close()
	}

	if columnExists {
		fmt.Println("✅ member_level 字段已存在")
	} else {
		_, err = userDB.Exec(`ALTER TABLE users ADD COLUMN member_level TINYINT DEFAULT 0 COMMENT '会员等级: 0=普通, 1=银牌, 2=金牌'`)
		if err != nil {
			log.Printf("⚠️ 添加 member_level 字段失败: %v", err)
		} else {
			fmt.Println("✅ member_level 字段已添加")
		}
	}

	// 6. 根据注册时间设置会员等级
	fmt.Println("\n📝 Step 6: 根据注册时间设置会员等级...")
	_, err = userDB.Exec(`UPDATE users SET member_level = 2 WHERE created_at < DATE_SUB(NOW(), INTERVAL 90 DAY)`)
	if err != nil {
		log.Printf("⚠️ 设置金牌会员失败: %v", err)
	} else {
		fmt.Println("✅ 已设置金牌会员（注册 > 90天）")
	}

	_, err = userDB.Exec(`UPDATE users SET member_level = 1 WHERE created_at < DATE_SUB(NOW(), INTERVAL 30 DAY) AND created_at >= DATE_SUB(NOW(), INTERVAL 90 DAY) AND member_level = 0`)
	if err != nil {
		log.Printf("⚠️ 设置银牌会员失败: %v", err)
	} else {
		fmt.Println("✅ 已设置银牌会员（注册 30-90天）")
	}

	// 7. 验证 users 表
	fmt.Println("\n📝 Step 7: 验证 users 表...")
	rows3, err := userDB.Query("SELECT id, username, email, created_at, member_level FROM users LIMIT 5")
	if err != nil {
		log.Printf("⚠️ 查询 users 失败: %v", err)
	} else {
		defer rows3.Close()
		fmt.Println("\n用户列表（前5条）：")
		fmt.Println("ID | 用户名 | 邮箱 | 注册时间 | 会员等级")
		fmt.Println("---|--------|------|----------|----------")
		for rows3.Next() {
			var id int64
			var username, email, createdAt string
			var memberLevel int
			if err := rows3.Scan(&id, &username, &email, &createdAt, &memberLevel); err != nil {
				log.Printf("读取数据失败: %v", err)
			} else {
				levelName := "普通"
				if memberLevel == 1 {
					levelName = "银牌"
				} else if memberLevel == 2 {
					levelName = "金牌"
				}
				fmt.Printf("%d | %s | %s | %s | %s(%d)\n", id, username, email, createdAt, levelName, memberLevel)
			}
		}
	}

	fmt.Println("\n🎉 数据库设置完成！")
}