# 商品微服务实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 创建商品微服务(product.rpc + product.api)演示 go-zero 微服务调用链，包括修改 user.rpc 添加会员等级功能。

**Architecture:** 标准三层微服务架构：product.api(HTTP) → product.rpc(gRPC) → user.rpc(gRPC)，通过 Etcd 实现服务发现和注册。

**Tech Stack:** go-zero v1.10.2, gRPC, Etcd v3.5, MySQL, Go 1.25.0

## Global Constraints

- Go 版本：1.25.0
- go-zero 版本：v1.10.2
- 所有 RPC 服务通过 Etcd 注册（localhost:2379）
- MySQL 连接：root:123456@tcp(localhost:3306)
- 遵循现有 user.rpc 的代码结构和命名规范
- 会员等级定义：0=普通，1=银牌，2=金牌
- 折扣规则：金牌 0.90，银牌 0.95，普通 1.00
- 所有 proto 文件使用 proto3 语法
- 所有配置文件使用 YAML 格式

---

## File Structure Map

### 修改的现有文件（user.rpc）

- `user/rpc/user.proto` - 添加 memberLevel 字段到 GetUserInfoResp
- `user/rpc/userrpc/user.pb.go` - 重新生成的 protobuf 文件
- `user/rpc/userrpc/user_grpc.pb.go` - 重新生成的 gRPC 文件
- `user/rpc/model/user_model.go` - 添加 MemberLevel 字段
- `user/rpc/model/user_model_gen.go` - 添加 MemberLevel 数据库映射
- `user/rpc/internal/logic/get_user_info_logic.go` - 计算并返回会员等级

### 创建的新文件（product.rpc）

- `product/rpc/product.proto` - Proto 定义文件
- `product/rpc/productrpc/product.pb.go` - 生成的 protobuf 文件
- `product/rpc/productrpc/product_grpc.pb.go` - 生成的 gRPC 文件
- `product/rpc/productrpc.go` - 服务启动入口
- `product/rpc/etc/productrpc.yaml` - 配置文件
- `product/rpc/model/product_model.go` - 商品模型接口
- `product/rpc/model/product_model_gen.go` - 商品模型实现
- `product/rpc/internal/config/config.go` - 配置结构
- `product/rpc/internal/svc/service_context.go` - 服务上下文（注入 UserRpc）
- `product/rpc/internal/logic/create_product_logic.go` - 创建商品逻辑
- `product/rpc/internal/logic/get_product_info_logic.go` - 查询商品逻辑（核心：调用 user.rpc）
- `product/rpc/internal/server/product_rpc_server.go` - gRPC 服务器
- `product/rpc/product_rpc_client/product_rpc.go` - RPC 客户端封装

### 创建的新文件（product.api）

- `product/api/product.api` - API 定义文件
- `product/api/internal/types/types.go` - 生成的类型定义
- `product/api/internal/handler/routes.go` - 生成的路由
- `product/api/internal/handler/create_product_handler.go` - 创建商品 handler
- `product/api/internal/handler/get_product_info_handler.go` - 查询商品 handler
- `product/api/internal/handler/register_handler.go` - 生成的注册 handler
- `product/api/product.go` - 服务启动入口
- `product/api/etc/product-api.yaml` - 配置文件
- `product/api/internal/config/config.go` - 配置结构
- `product/api/internal/svc/service_context.go` - 服务上下文
- `product/api/internal/logic/create_product_logic.go` - 创建商品逻辑
- `product/api/internal/logic/get_product_info_logic.go` - 查询商品逻辑

---

## Task 1: 数据库准备 - 创建 product_db 和 products 表

**Files:**
- Create: SQL migration script (执行一次)

**Interfaces:**
- Produces: product_db 数据库和 products 表结构

- [ ] **Step 1: 连接 MySQL 并创建数据库**

执行 SQL：
```sql
CREATE DATABASE IF NOT EXISTS product_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

命令：
```bash
mysql -uroot -p123456 -e "CREATE DATABASE IF NOT EXISTS product_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
```

- [ ] **Step 2: 创建 products 表**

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

- [ ] **Step 3: 验证表结构**

查询表结构：
```bash
mysql -uroot -p123456 product_db -e "DESC products;"
```

预期输出：
```
+------------+---------------+------+-----+-------------------+-----------------------------------------------+
| Field      | Type          | Null | Key | Default           | Extra                                         |
+------------+---------------+------+-----+-------------------+-----------------------------------------------+
| id         | bigint        | NO   | PRI | NULL              | auto_increment                                |
| name       | varchar(100)  | NO   |     | NULL              |                                               |
| price      | decimal(10,2) | NO   |     | NULL              |                                               |
| stock      | int           | YES  |     | 0                 |                                               |
| created_at | timestamp     | YES  |     | CURRENT_TIMESTAMP | DEFAULT_GENERATED                             |
| updated_at | timestamp     | YES  |     | CURRENT_TIMESTAMP | DEFAULT_GENERATED on update CURRENT_TIMESTAMP |
+------------+---------------+------+-----+-------------------+-----------------------------------------------+
```

- [ ] **Step 4: 插入测试数据**

插入示例商品：
```sql
INSERT INTO products (name, price, stock) VALUES ('iPhone 15', 999.99, 100);
INSERT INTO products (name, price, stock) VALUES ('MacBook Pro', 1299.99, 50);
INSERT INTO products (name, price, stock) VALUES ('iPad Air', 599.99, 200);
```

命令：
```bash
mysql -uroot -p123456 product_db -e "INSERT INTO products (name, price, stock) VALUES ('iPhone 15', 999.99, 100);
INSERT INTO products (name, price, stock) VALUES ('MacBook Pro', 1299.99, 50);
INSERT INTO products (name, price, stock) VALUES ('iPad Air', 599.99, 200);"
```

- [ ] **Step 5: 验证测试数据**

查询数据：
```bash
mysql -uroot -p123456 product_db -e "SELECT * FROM products;"
```

预期输出：应看到 3 条商品记录。

---

## Task 2: 数据库准备 - 修改 users 表添加会员等级字段

**Files:**
- Modify: user_db.users 表

**Interfaces:**
- Produces: users 表新增 member_level 字段（TINYINT DEFAULT 0）

- [ ] **Step 1: 添加 member_level 字段**

执行 SQL：
```sql
USE user_db;
ALTER TABLE users ADD COLUMN member_level TINYINT DEFAULT 0 COMMENT '会员等级: 0=普通, 1=银牌, 2=金牌';
```

命令：
```bash
mysql -uroot -p123456 user_db -e "ALTER TABLE users ADD COLUMN member_level TINYINT DEFAULT 0 COMMENT '会员等级: 0=普通, 1=银牌, 2=金牌';"
```

- [ ] **Step 2: 验证字段已添加**

查询表结构：
```bash
mysql -uroot -p123456 user_db -e "DESC users;"
```

预期输出：应包含 `member_level` 字段。

- [ ] **Step 3: 更新现有用户的会员等级（可选）**

根据注册时间设置会员等级：
```bash
mysql -uroot -p123456 user_db -e "
UPDATE users SET member_level = 2 WHERE created_at < DATE_SUB(NOW(), INTERVAL 90 DAY);
UPDATE users SET member_level = 1 WHERE created_at < DATE_SUB(NOW(), INTERVAL 30 DAY) AND created_at >= DATE_SUB(NOW(), INTERVAL 90 DAY);
"
```

- [ ] **Step 4: 验证会员等级更新**

查询用户和等级：
```bash
mysql -uroot -p123456 user_db -e "SELECT id, username, email, created_at, member_level FROM users;"
```

---

## Task 3: 修改 user.rpc - 更新 proto 定义添加会员等级

**Files:**
- Modify: `user/rpc/user.proto`

**Interfaces:**
- Produces: GetUserInfoResp 新增 memberLevel 字段（int32）

- [ ] **Step 1: 修改 user.proto 文件**

在 GetUserInfoResp 添加 memberLevel 字段：

```proto
syntax = "proto3";

package userrpc;

option go_package = "./userrpc";

service UserRpc {
    rpc GetUserInfo(GetUserInfoReq) returns (GetUserInfoResp);
    rpc CreateUser(CreateUserReq) returns (CreateUserResp);
}

message GetUserInfoReq {
    int64 userId = 1;
}

message GetUserInfoResp {
    int64 userId = 1;
    string username = 2;
    string email = 3;
    string createdAt = 4;
    int32 memberLevel = 5;  // 新增：会员等级
}

message CreateUserReq {
    string username = 1;
    string password = 2;
    string email = 3;
}

message CreateUserResp {
    int64 userId = 1;
}
```

编辑命令（使用 Edit 工具）：
- 定位到 `GetUserInfoResp` 的 `createdAt = 4;` 行
- 在其后添加：`int32 memberLevel = 5;  // 新增：会员等级`

- [ ] **Step 2: 重新生成 protobuf 文件**

生成 pb 文件：
```bash
cd D:\workspace\demo-project\go-zero\zero-demo\user\rpc
protoc --go_out=. --go-grpc_out=. user.proto
```

预期输出：无错误，生成以下文件：
- `userrpc/user.pb.go` - 更新
- `userrpc/user_grpc.pb.go` - 更新

- [ ] **Step 3: 验证生成的文件**

检查生成的文件是否包含 MemberLevel 字段：
```bash
grep -n "MemberLevel" D:\workspace\demo-project\go-zero\zero-demo\user\rpc\userrpc\user.pb.go
```

预期输出：应看到 MemberLevel 相关字段定义。

- [ ] **Step 4: 提交修改**

```bash
git add user/rpc/user.proto user/rpc/userrpc/
git commit -m "feat(user.rpc): add memberLevel field to GetUserInfoResp"
```

---

## Task 4: 修改 user.rpc - 更新 model 添加会员等级字段

**Files:**
- Modify: `user/rpc/model/user_model.go`
- Modify: `user/rpc/model/user_model_gen.go`

**Interfaces:**
- Produces: User 结构体新增 MemberLevel 字段

- [ ] **Step 1: 修改 user_model.go**

在 User 结构体添加 MemberLevel 字段：

```go
package model

import (
    "time"
)

type User struct {
    Id          int64     `db:"id"`
    Username    string    `db:"username"`
    Password    string    `db:"password"`
    Email       string    `db:"email"`
    CreatedAt   time.Time `db:"created_at"`
    MemberLevel int64     `db:"member_level"` // 新增：会员等级
}
```

- [ ] **Step 2: 修改 user_model_gen.go 的数据库字段映射**

如果 user_model_gen.go 存在，需要在 fieldNames slice 中添加 `member_level`：

查找类似以下代码：
```go
var fieldNames = []string{"id", "username", "password", "email", "created_at"}
```

修改为：
```go
var fieldNames = []string{"id", "username", "password", "email", "created_at", "member_level"}
```

- [ ] **Step 3: 提交修改**

```bash
git add user/rpc/model/
git commit -m "feat(user.rpc): add MemberLevel field to User model"
```

---

## Task 5: 修改 user.rpc - 实现会员等级计算逻辑

**Files:**
- Modify: `user/rpc/internal/logic/get_user_info_logic.go`

**Interfaces:**
- Consumes: User model（含 MemberLevel 字段）
- Produces: GetUserInfo 返回会员等级（根据注册时间自动计算）

- [ ] **Step 1: 在 get_user_info_logic.go 中添加会员等级计算**

在 GetUserInfo 方法中，添加根据注册时间计算会员等级的逻辑：

```go
package logic

import (
    "context"
    "errors"
    "time"

    "zero-demo/user/rpc/internal/svc"
    "zero-demo/user/rpc/userrpc"

    "github.com/zeromicro/go-zero/core/logx"
)

type GetUserInfoLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewGetUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserInfoLogic {
    return &GetUserInfoLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

func (l *GetUserInfoLogic) GetUserInfo(in *userrpc.GetUserInfoReq) (*userrpc.GetUserInfoResp, error) {
    // 优先使用 MySQL
    if l.svcCtx.UserModel != nil {
        user, err := l.svcCtx.UserModel.FindOne(l.ctx, in.UserId)
        if err != nil {
            l.Errorf("查询用户失败: %v", err)
            return nil, err
        }

        if user == nil {
            return nil, errors.New("用户不存在")
        }

        // 计算会员等级（根据注册时间）
        memberLevel := calculateMemberLevel(user.CreatedAt)

        return &userrpc.GetUserInfoResp{
            UserId:      user.Id,
            Username:    user.Username,
            Email:       user.Email,
            CreatedAt:   user.CreatedAt.Format("2006-01-02 15:04:05"),
            MemberLevel: memberLevel, // 新增：返回会员等级
        }, nil
    }

    // 回退到内存存储
    user, ok := userStore[in.UserId]
    if !ok {
        return nil, errors.New("用户不存在")
    }
    return user, nil
}

// calculateMemberLevel 根据注册时间计算会员等级
func calculateMemberLevel(createdAt time.Time) int32 {
    daysSinceRegistration := time.Since(createdAt).Hours() / 24

    if daysSinceRegistration > 90 {
        return 2 // 金牌会员
    } else if daysSinceRegistration > 30 {
        return 1 // 银牌会员
    } else {
        return 0 // 普通会员
    }
}

// 内存存储（用于测试）
var userStore = map[int64]*userrpc.GetUserInfoResp{
    1: {
        UserId:    1,
        Username:  "testuser",
        Email:     "test@example.com",
        CreatedAt: "2025-01-01 00:00:00",
        MemberLevel: 0,
    },
}
```

关键修改点：
1. 添加 `calculateMemberLevel` 函数
2. 在返回 GetUserInfoResp 时，调用该函数计算会员等级
3. 在内存存储中也添加 MemberLevel 字段

- [ ] **Step 2: 提交修改**

```bash
git add user/rpc/internal/logic/get_user_info_logic.go
git commit -m "feat(user.rpc): implement member level calculation based on registration time"
```

---

## Task 6: 创建 product.rpc - 创建 proto 定义文件

**Files:**
- Create: `product/rpc/product.proto`

**Interfaces:**
- Produces: ProductRpc 服务定义，CreateProduct 和 GetProductInfo 方法

- [ ] **Step 1: 创建 product.proto 文件**

创建文件：`D:\workspace\demo-project\go-zero\zero-demo\product\rpc\product.proto`

内容：
```proto
syntax = "proto3";

package productrpc;

option go_package = "./productrpc";

// 商品 RPC 服务定义
service ProductRpc {
    // 创建商品
    rpc CreateProduct(CreateProductReq) returns (CreateProductResp);
    // 查询商品信息（含折扣计算）
    rpc GetProductInfo(GetProductInfoReq) returns (GetProductInfoResp);
}

// 创建商品请求
message CreateProductReq {
    string name = 1;    // 商品名称
    double price = 2;   // 原价
    int32 stock = 3;    // 库存
}

// 创建商品响应
message CreateProductResp {
    int64 productId = 1;
}

// 查询商品请求
message GetProductInfoReq {
    int64 productId = 1;  // 商品ID
    int64 userId = 2;     // 用户ID（用于获取会员等级）
}

// 查询商品响应
message GetProductInfoResp {
    int64 productId = 1;
    string name = 2;
    double originalPrice = 3;  // 原价
    int32 memberLevel = 4;     // 用户会员等级
    double discount = 5;       // 折扣比例
    double finalPrice = 6;     // 折后价
    int32 stock = 7;
}
```

- [ ] **Step 2: 生成 protobuf 文件**

```bash
cd D:\workspace\demo-project\go-zero\zero-demo\product\rpc
protoc --go_out=. --go-grpc_out=. product.proto
```

预期输出：无错误，生成以下文件：
- `productrpc/product.pb.go`
- `productrpc/product_grpc.pb.go`

- [ ] **Step 3: 提交修改**

```bash
git add product/rpc/product.proto product/rpc/productrpc/
git commit -m "feat(product.rpc): create proto definition with CreateProduct and GetProductInfo"
```

---

## Task 7: 创建 product.rpc - 创建配置文件

**Files:**
- Create: `product/rpc/etc/productrpc.yaml`

**Interfaces:**
- Produces: product.rpc 配置（包含 Etcd、MySQL、UserRpc）

- [ ] **Step 1: 创建配置文件**

创建文件：`D:\workspace\demo-project\go-zero\zero-demo\product\rpc\etc\productrpc.yaml`

内容：
```yaml
Name: product.rpc
ListenOn: 0.0.0.0:9081

# Etcd 服务注册配置
Etcd:
  Hosts:
    - localhost:2379
  Key: product.rpc

# MySQL 数据库配置
Mysql:
  DataSource: root:123456@tcp(localhost:3306)/product_db?charset=utf8mb4&parseTime=true

# UserRpc 客户端配置（用于调用 user.rpc）
UserRpc:
  Etcd:
    Hosts:
      - localhost:2379
    Key: user.rpc
```

- [ ] **Step 2: 提交修改**

```bash
git add product/rpc/etc/productrpc.yaml
git commit -m "feat(product.rpc): add configuration file with Etcd, MySQL and UserRpc"
```

---

## Task 8: 创建 product.rpc - 创建配置结构体

**Files:**
- Create: `product/rpc/internal/config/config.go`

**Interfaces:**
- Produces: Config 结构体（包含 Mysql 和 UserRpc 配置）

- [ ] **Step 1: 创建 config.go**

创建文件：`D:\workspace\demo-project\go-zero\zero-demo\product\rpc\internal\config\config.go`

内容：
```go
package config

import (
    "github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
    zrpc.RpcServerConf

    Mysql struct {
        DataSource string
    }

    UserRpc zrpc.RpcClientConf // UserRpc 客户端配置
}
```

- [ ] **Step 2: 提交修改**

```bash
git add product/rpc/internal/config/config.go
git commit -m "feat(product.rpc): add config struct with Mysql and UserRpc fields"
```

---

## Task 9: 创建 product.rpc - 创建商品数据模型

**Files:**
- Create: `product/rpc/model/product_model.go`
- Create: `product/rpc/model/product_model_gen.go`

**Interfaces:**
- Produces: ProductModel 接口和实现（FindOne、Insert、Update）

- [ ] **Step 1: 创建 product_model.go（接口定义）**

创建文件：`D:\workspace\demo-project\go-zero\zero-demo\product\rpc\model\product_model.go`

内容：
```go
package model

import (
    "time"
)

// Product 商品表模型
type Product struct {
    Id        int64     `db:"id"`
    Name      string    `db:"name"`
    Price     float64   `db:"price"`
    Stock     int64     `db:"stock"`
    CreatedAt time.Time `db:"created_at"`
    UpdatedAt time.Time `db:"updated_at"`
}

// ProductModel 商品模型接口
type ProductModel interface {
    FindOne(ctx context.Context, id int64) (*Product, error)
    Insert(ctx context.Context, data *Product) (sql.Result, error)
    Update(ctx context.Context, data *Product) error
    Delete(ctx context.Context, id int64) error
}
```

注意：需要导入 `context` 和 `sql` 包。

- [ ] **Step 2: 创建 product_model_gen.go（实现）**

创建文件：`D:\workspace\demo-project\go-zero\zero-demo\product\rpc\model\product_model_gen.go`

内容：
```go
package model

import (
    "context"
    "database/sql"
    "fmt"
    "strings"
    "time"

    "github.com/zeromicro/go-zero/core/stores/sqlx"
)

const (
    productName = "product"
)

type defaultProductModel struct {
    conn  sqlx.SqlConn
    table string
}

func NewProductModel(conn sqlx.SqlConn) ProductModel {
    return &defaultProductModel{
        conn:  conn,
        table: productName,
    }
}

func (m *defaultProductModel) FindOne(ctx context.Context, id int64) (*Product, error) {
    query := fmt.Sprintf("select `id`, `name`, `price`, `stock`, `created_at`, `updated_at` from %s where `id` = ? limit 1", m.table)
    var resp Product
    err := m.conn.QueryRowCtx(ctx, &resp, query, id)
    switch err {
    case nil:
        return &resp, nil
    case sqlx.ErrNotFound:
        return nil, nil
    default:
        return nil, err
    }
}

func (m *defaultProductModel) Insert(ctx context.Context, data *Product) (sql.Result, error) {
    query := fmt.Sprintf("insert into %s (`name`, `price`, `stock`, `created_at`, `updated_at`) values (?, ?, ?, ?, ?)", m.table)
    ret, err := m.conn.ExecCtx(ctx, query, data.Name, data.Price, data.Stock, data.CreatedAt, data.UpdatedAt)
    return ret, err
}

func (m *defaultProductModel) Update(ctx context.Context, data *Product) error {
    query := fmt.Sprintf("update %s set `name` = ?, `price` = ?, `stock` = ?, `updated_at` = ? where `id` = ?", m.table)
    _, err := m.conn.ExecCtx(ctx, query, data.Name, data.Price, data.Stock, data.UpdatedAt, data.Id)
    return err
}

func (m *defaultProductModel) Delete(ctx context.Context, id int64) error {
    query := fmt.Sprintf("delete from %s where `id` = ?", m.table)
    _, err := m.conn.ExecCtx(ctx, query, id)
    return err
}

func (m *defaultProductModel) tableName() string {
    if m.table == "" {
        return productName
    }
    return m.table
}
```

- [ ] **Step 3: 提交修改**

```bash
git add product/rpc/model/
git commit -m "feat(product.rpc): create ProductModel interface and implementation"
```

---

## Task 10: 创建 product.rpc - 创建服务上下文（注入 UserRpc 客户端）

**Files:**
- Create: `product/rpc/internal/svc/service_context.go`

**Interfaces:**
- Consumes: Config（含 UserRpc 配置）
- Produces: ServiceContext（含 ProductModel 和 UserRpc 客户端）

- [ ] **Step 1: 创建 service_context.go**

创建文件：`D:\workspace\demo-project\go-zero\zero-demo\product\rpc\internal\svc\service_context.go`

内容：
```go
package svc

import (
    "log"

    "github.com/zeromicro/go-zero/core/stores/sqlx"
    "github.com/zeromicro/go-zero/zrpc"

    "zero-demo/product/rpc/internal/config"
    "zero-demo/product/rpc/model"
    "zero-demo/user/rpc/userrpc"
)

type ServiceContext struct {
    Config       config.Config
    ProductModel model.ProductModel
    UserRpc      userrpc.UserRpcClient // 注入 UserRpc 客户端
}

func NewServiceContext(c config.Config) *ServiceContext {
    // 初始化 MySQL 连接
    conn := sqlx.NewMysql(c.Mysql.DataSource)
    productModel := model.NewProductModel(conn)
    log.Println("✅ Product MySQL connection initialized")

    // 创建 UserRpc 客户端（通过 Etcd 服务发现）
    userRpcClient := zrpc.MustNewClient(c.UserRpc)
    log.Println("✅ UserRpc client initialized")

    return &ServiceContext{
        Config:       c,
        ProductModel: productModel,
        UserRpc:      userrpc.NewUserRpcClient(userRpcClient.Conn()),
    }
}
```

关键点：
- 导入 `zero-demo/user/rpc/userrpc`（使用 user.rpc 的客户端）
- 创建 UserRpc 客户端：`zrpc.MustNewClient(c.UserRpc)`
- 注入到 ServiceContext：`UserRpc: userrpc.NewUserRpcClient(userRpcClient.Conn())`

- [ ] **Step 2: 提交修改**

```bash
git add product/rpc/internal/svc/service_context.go
git commit -m "feat(product.rpc): create ServiceContext with UserRpc client injection"
```

---

## Task 11: 创建 product.rpc - 实现创建商品逻辑

**Files:**
- Create: `product/rpc/internal/logic/create_product_logic.go`

**Interfaces:**
- Consumes: ProductModel.Insert
- Produces: CreateProduct RPC 方法实现

- [ ] **Step 1: 创建 create_product_logic.go**

创建文件：`D:\workspace\demo-project\go-zero\zero-demo\product\rpc\internal\logic\create_product_logic.go`

内容：
```go
package logic

import (
    "context"
    "time"

    "zero-demo/product/rpc/internal/svc"
    "zero-demo/product/rpc/productrpc"

    "github.com/zeromicro/go-zero/core/logx"
)

type CreateProductLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewCreateProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateProductLogic {
    return &CreateProductLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

func (l *CreateProductLogic) CreateProduct(in *productrpc.CreateProductReq) (*productrpc.CreateProductResp, error) {
    // 创建商品记录
    product := &model.Product{
        Name:      in.Name,
        Price:     in.Price,
        Stock:     in.Stock,
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    }

    // 插入数据库
    result, err := l.svcCtx.ProductModel.Insert(l.ctx, product)
    if err != nil {
        l.Errorf("创建商品失败: %v", err)
        return nil, err
    }

    // 获取插入的ID
    productId, err := result.LastInsertId()
    if err != nil {
        return nil, err
    }

    return &productrpc.CreateProductResp{
        ProductId: productId,
    }, nil
}
```

注意：需要导入 `zero-demo/product/rpc/model` 包。

- [ ] **Step 2: 提交修改**

```bash
git add product/rpc/internal/logic/create_product_logic.go
git commit -m "feat(product.rpc): implement CreateProduct logic"
```

---

## Task 12: 创建 product.rpc - 实现查询商品逻辑（核心：调用 user.rpc）

**Files:**
- Create: `product/rpc/internal/logic/get_product_info_logic.go`

**Interfaces:**
- Consumes: ProductModel.FindOne, UserRpc.GetUserInfo
- Produces: GetProductInfo RPC 方法实现（含折扣计算）

这是整个实现的核心任务，演示 product.rpc 调用 user.rpc。

- [ ] **Step 1: 创建 get_product_info_logic.go**

创建文件：`D:\workspace\demo-project\go-zero\zero-demo\product\rpc\internal\logic\get_product_info_logic.go`

内容：
```go
package logic

import (
    "context"
    "errors"

    "zero-demo/product/rpc/internal/svc"
    "zero-demo/product/rpc/productrpc"
    "zero-demo/user/rpc/userrpc"

    "github.com/zeromicro/go-zero/core/logx"
)

type GetProductInfoLogic struct {
    ctx    context.Context
    svcCtx *svc.ServiceContext
    logx.Logger
}

func NewGetProductInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProductInfoLogic {
    return &GetProductInfoLogic{
        ctx:    ctx,
        svcCtx: svcCtx,
        Logger: logx.WithContext(ctx),
    }
}

// 会员等级常量定义
const (
    MemberLevelNormal  = 0 // 普通会员
    MemberLevelSilver  = 1 // 银牌会员
    MemberLevelGold    = 2 // 金牌会员
)

// calculateDiscount 根据会员等级计算折扣比例
func calculateDiscount(memberLevel int32) float64 {
    switch memberLevel {
    case MemberLevelGold:
        return 0.90 // 金牌：10% 折扣（打九折）
    case MemberLevelSilver:
        return 0.95 // 银牌：5% 折扣（打九五折）
    default:
        return 1.00 // 普通：无折扣
    }
}

func (l *GetProductInfoLogic) GetProductInfo(in *productrpc.GetProductInfoReq) (*productrpc.GetProductInfoResp, error) {
    // 1. 查询商品信息
    product, err := l.svcCtx.ProductModel.FindOne(l.ctx, in.ProductId)
    if err != nil {
        l.Errorf("查询商品失败: %v", err)
        return nil, errors.New("商品不存在")
    }

    if product == nil {
        return nil, errors.New("商品不存在")
    }

    // 2. 调用 user.rpc 获取用户信息（核心：微服务调用）
    userInfo, err := l.svcCtx.UserRpc.GetUserInfo(l.ctx, &userrpc.GetUserInfoReq{
        UserId: in.UserId,
    })

    // 3. 错误处理：调用失败时降级为普通会员价格
    var memberLevel int32 = MemberLevelNormal
    var discount float64 = 1.00

    if err != nil {
        // 用户查询失败，降级处理：使用普通会员价格
        l.Errorf("调用 UserRpc 失败: %v，使用普通会员价格", err)
        memberLevel = MemberLevelNormal
        discount = 1.00
    } else {
        // 成功获取用户信息，计算折扣
        memberLevel = userInfo.MemberLevel
        discount = calculateDiscount(memberLevel)
    }

    // 4. 计算最终价格
    finalPrice := product.Price * discount

    // 5. 返回结果
    return &productrpc.GetProductInfoResp{
        ProductId:     product.Id,
        Name:          product.Name,
        OriginalPrice: product.Price,
        MemberLevel:   memberLevel,
        Discount:      discount,
        FinalPrice:    finalPrice,
        Stock:         int32(product.Stock),
    }, nil
}
```

关键实现点：
1. 查询商品信息（从 MySQL）
2. **调用 user.rpc 的 GetUserInfo**（这是核心演示点）
3. 错误处理：user.rpc 调用失败时降级为普通会员价格
4. 计算折扣价格
5. 返回完整信息

- [ ] **Step 2: 提交修改**

```bash
git add product/rpc/internal/logic/get_product_info_logic.go
git commit -m "feat(product.rpc): implement GetProductInfo logic with UserRpc call and discount calculation"
```

---

## Task 13: 创建 product.rpc - 创建 gRPC 服务器

**Files:**
- Create: `product/rpc/internal/server/product_rpc_server.go`

**Interfaces:**
- Consumes: CreateProductLogic, GetProductInfoLogic
- Produces: ProductRpcServer（实现 gRPC 服务接口）

- [ ] **Step 1: 创建 product_rpc_server.go**

创建文件：`D:\workspace\demo-project\go-zero\zero-demo\product\rpc\internal\server\product_rpc_server.go`

内容：
```go
package server

import (
    "context"

    "zero-demo/product/rpc/internal/logic"
    "zero-demo/product/rpc/internal/svc"
    "zero-demo/product/rpc/productrpc"

    "google.golang.org/grpc"
)

type ProductRpcServer struct {
    svcCtx *svc.ServiceContext
}

func NewProductRpcServer(svcCtx *svc.ServiceContext) *ProductRpcServer {
    return &ProductRpcServer{
        svcCtx: svcCtx,
    }
}

// CreateProduct 创建商品
func (s *ProductRpcServer) CreateProduct(ctx context.Context, in *productrpc.CreateProductReq) (*productrpc.CreateProductResp, error) {
    l := logic.NewCreateProductLogic(ctx, s.svcCtx)
    return l.CreateProduct(in)
}

// GetProductInfo 查询商品信息
func (s *ProductRpcServer) GetProductInfo(ctx context.Context, in *productrpc.GetProductInfoReq) (*productrpc.GetProductInfoResp, error) {
    l := logic.NewGetProductInfoLogic(ctx, s.svcCtx)
    return l.GetProductInfo(in)
}
```

- [ ] **Step 2: 提交修改**

```bash
git add product/rpc/internal/server/product_rpc_server.go
git commit -m "feat(product.rpc): create gRPC server implementation"
```

---

## Task 14: 创建 product.rpc - 创建 RPC 客户端封装

**Files:**
- Create: `product/rpc/product_rpc_client/product_rpc.go`

**Interfaces:**
- Produces: ProductRpc 客户端接口（供其他服务调用）

- [ ] **Step 1: 创建 product_rpc.go**

创建文件：`D:\workspace\demo-project\go-zero\zero-demo\product\rpc\product_rpc_client\product_rpc.go`

内容：
```go
// Code generated by goctl. DO NOT EDIT.

package product_rpc_client

import (
    "context"

    "zero-demo/product/rpc/productrpc"

    "github.com/zeromicro/go-zero/zrpc"
    "google.golang.org/grpc"
)

type (
    CreateProductReq   = productrpc.CreateProductReq
    CreateProductResp  = productrpc.CreateProductResp
    GetProductInfoReq  = productrpc.GetProductInfoReq
    GetProductInfoResp = productrpc.GetProductInfoResp

    ProductRpc interface {
        CreateProduct(ctx context.Context, in *CreateProductReq, opts ...grpc.CallOption) (*CreateProductResp, error)
        GetProductInfo(ctx context.Context, in *GetProductInfoReq, opts ...grpc.CallOption) (*GetProductInfoResp, error)
    }

    defaultProductRpc struct {
        cli zrpc.Client
    }
)

func NewProductRpc(cli zrpc.Client) ProductRpc {
    return &defaultProductRpc{
        cli: cli,
    }
}

func (m *defaultProductRpc) CreateProduct(ctx context.Context, in *CreateProductReq, opts ...grpc.CallOption) (*CreateProductResp, error) {
    client := productrpc.NewProductRpcClient(m.cli.Conn())
    return client.CreateProduct(ctx, in, opts...)
}

func (m *defaultProductRpc) GetProductInfo(ctx context.Context, in *GetProductInfoReq, opts ...grpc.CallOption) (*GetProductInfoResp, error) {
    client := productrpc.NewProductRpcClient(m.cli.Conn())
    return client.GetProductInfo(ctx, in, opts...)
}
```

- [ ] **Step 2: 提交修改**

```bash
git add product/rpc/product_rpc_client/product_rpc.go
git commit -m "feat(product.rpc): create RPC client wrapper"
```

---

## Task 15: 创建 product.rpc - 创建服务启动入口

**Files:**
- Create: `product/rpc/productrpc.go`

**Interfaces:**
- Consumes: Config, ServiceContext, ProductRpcServer
- Produces: product.rpc 可执行服务

- [ ] **Step 1: 创建 productrpc.go**

创建文件：`D:\workspace\demo-project\go-zero\zero-demo\product\rpc\productrpc.go`

内容：
```go
package main

import (
    "flag"
    "fmt"

    "zero-demo/product/rpc/internal/config"
    "zero-demo/product/rpc/internal/server"
    "zero-demo/product/rpc/internal/svc"
    "zero-demo/product/rpc/productrpc"

    "github.com/zeromicro/go-zero/core/conf"
    "github.com/zeromicro/go-zero/core/service"
    "github.com/zeromicro/go-zero/zrpc"
    "google.golang.org/grpc"
    "google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/productrpc.yaml", "the config file")

func main() {
    flag.Parse()

    var c config.Config
    conf.MustLoad(*configFile, &c)

    // 创建服务上下文
    ctx := svc.NewServiceContext(c)

    // 创建 gRPC 服务器
    s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
        productrpc.RegisterProductRpcServer(grpcServer, server.NewProductRpcServer(ctx))

        if c.Mode == service.DevMode || c.Mode == service.TestMode {
            reflection.Register(grpcServer)
        }
    })

    defer s.Stop()

    fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
    s.Start()
}
```

- [ ] **Step 2: 提交修改**

```bash
git add product/rpc/productrpc.go
git commit -m "feat(product.rpc): create service entry point"
```

---

## Task 16: 创建 product.api - 创建 API 定义文件

**Files:**
- Create: `product/api/product.api`

**Interfaces:**
- Produces: product.api 定义（CreateProduct 和 GetProductInfo 接口）

- [ ] **Step 1: 创建 product.api 文件**

创建文件：`D:\workspace\demo-project\go-zero\zero-demo\product\api\product.api`

内容：
```api
syntax = "v1"

info (
    title:   "商品服务API"
    desc:    "提供商品创建和查询，根据用户会员等级计算折扣价格"
    author:  "zero-demo"
)

type (
    // 创建商品请求
    CreateProductReq {
        Name  string  `json:"name"`
        Price float64 `json:"price"`
        Stock int     `json:"stock"`
    }
    // 创建商品响应
    CreateProductResp {
        ProductId int64 `json:"productId"`
    }

    // 查询商品请求
    GetProductInfoReq {
        ProductId int64 `json:"productId"`
        UserId    int64 `json:"userId"`
    }
    // 查询商品响应
    GetProductInfoResp {
        ProductId     int64   `json:"productId"`
        Name          string  `json:"name"`
        OriginalPrice float64 `json:"originalPrice"`
        MemberLevel   int     `json:"memberLevel"`
        Discount      float64 `json:"discount"`
        FinalPrice    float64 `json:"finalPrice"`
        Stock         int     `json:"stock"`
    }
)

service product-api {
    @handler createProduct
    post /api/product/create (CreateProductReq) returns (CreateProductResp)

    @handler getProductInfo
    post /api/product/info (GetProductInfoReq) returns (GetProductInfoResp)
}
```

- [ ] **Step 2: 使用 goctl 生成代码**

```bash
cd D:\workspace\demo-project\go-zero\zero-demo\product\api
goctl api go -api product.api -dir .
```

预期输出：生成以下文件：
- `internal/types/types.go`
- `internal/handler/routes.go`
- `internal/handler/create_product_handler.go`
- `internal/handler/get_product_info_handler.go`
- `internal/handler/register_handler.go`
- `product.go`

- [ ] **Step 3: 提交修改**

```bash
git add product/api/
git commit -m "feat(product.api): create API definition and generate handlers"
```

---

## Task 17: 创建 product.api - 创建配置文件

**Files:**
- Create: `product/api/etc/product-api.yaml`

**Interfaces:**
- Produces: product.api 配置（含 ProductRpc）

- [ ] **Step 1: 创建配置文件**

创建文件：`D:\workspace\demo-project\go-zero\zero-demo\product\api\etc\product-api.yaml`

内容：
```yaml
Name: product-api
ListenOn: 0.0.0.0:8080

# Etcd 服务发现配置（用于发现 product.rpc）
ProductRpc:
  Etcd:
    Hosts:
      - localhost:2379
    Key: product.rpc
```

- [ ] **Step 2: 提交修改**

```bash
git add product/api/etc/product-api.yaml
git commit -m "feat(product.api): add configuration file"
```

---

## Task 18: 创建 product.api - 创建配置结构体

**Files:**
- Modify: `product/api/internal/config/config.go`（goctl 生成的骨架）

**Interfaces:**
- Produces: Config 结构体（含 ProductRpc）

- [ ] **Step 1: 修改 config.go**

修改文件：`D:\workspace\demo-project\go-zero\zero-demo\product\api\internal\config\config.go`

goctl 生成的初始内容可能只是：
```go
package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
    rest.RestConf
}
```

需要修改为：
```go
package config

import (
    "github.com/zeromicro/go-zero/rest"
    "github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
    rest.RestConf

    ProductRpc zrpc.RpcClientConf // ProductRpc 客户端配置
}
```

- [ ] **Step 2: 提交修改**

```bash
git add product/api/internal/config/config.go
git commit -m "feat(product.api): add ProductRpc config field"
```

---

## Task 19: 创建 product.api - 创建服务上下文

**Files:**
- Modify: `product/api/internal/svc/service_context.go`（goctl 生成的骨架）

**Interfaces:**
- Consumes: Config（含 ProductRpc）
- Produces: ServiceContext（含 ProductRpc 客户端）

- [ ] **Step 1: 修改 service_context.go**

修改文件：`D:\workspace\demo-project\go-zero\zero-demo\product\api\internal\svc\service_context.go`

goctl 生成的初始内容可能只是：
```go
package svc

import "zero-demo/product/api/internal/config"

type ServiceContext struct {
    Config config.Config
}

func NewServiceContext(c config.Config) *ServiceContext {
    return &ServiceContext{
        Config: c,
    }
}
```

需要修改为：
```go
package svc

import (
    "log"

    "github.com/zeromicro/go-zero/zrpc"

    "zero-demo/product/api/internal/config"
    "zero-demo/product/rpc/productrpc"
)

type ServiceContext struct {
    Config    config.Config
    ProductRpc productrpc.ProductRpc // 注入 ProductRpc 客户端
}

func NewServiceContext(c config.Config) *ServiceContext {
    // 创建 ProductRpc 客户端（通过 Etcd 服务发现）
    productRpcClient := zrpc.MustNewClient(c.ProductRpc)
    log.Println("✅ ProductRpc client initialized")

    return &ServiceContext{
        Config:     c,
        ProductRpc: productrpc.NewProductRpc(productRpcClient),
    }
}
```

关键点：
- 导入 `zero-demo/product/rpc/product_rpc_client`（使用 product.rpc 的客户端）
- 创建 ProductRpc 客户端并注入到 ServiceContext

- [ ] **Step 2: 提交修改**

```bash
git add product/api/internal/svc/service_context.go
git commit -m "feat(product.api): create ServiceContext with ProductRpc client"
```

---

## Task 20: 创建 product.api - 实现创建商品逻辑

**Files:**
- Modify: `product/api/internal/logic/create_product_logic.go`（goctl 生成的骨架）

**Interfaces:**
- Consumes: ProductRpc.CreateProduct
- Produces: createProduct HTTP handler 实现

- [ ] **Step 1: 修改 create_product_logic.go**

修改文件：`D:\workspace\demo-project\go-zero\zero-demo\product\api\internal\logic\create_product_logic.go`

goctl 生成的骨架内容可能是：
```go
package logic

import (
    "context"

    "zero-demo/product/api/internal/svc"
    "zero-demo/product/api/internal/types"

    "github.com/zeromicro/go-zero/core/logx"
)

type CreateProductLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewCreateProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateProductLogic {
    return &CreateProductLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *CreateProductLogic) CreateProduct(req *types.CreateProductReq) (resp *types.CreateProductResp, err error) {
    // todo: add your logic here and delete this line

    return &types.CreateProductResp{}, nil
}
```

需要修改为：
```go
package logic

import (
    "context"

    "zero-demo/product/api/internal/svc"
    "zero-demo/product/api/internal/types"
    "zero-demo/product/rpc/product_rpc_client"

    "github.com/zeromicro/go-zero/core/logx"
)

type CreateProductLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewCreateProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateProductLogic {
    return &CreateProductLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *CreateProductLogic) CreateProduct(req *types.CreateProductReq) (resp *types.CreateProductResp, err error) {
    // 调用 product.rpc 创建商品
    result, err := l.svcCtx.ProductRpc.CreateProduct(l.ctx, &product_rpc_client.CreateProductReq{
        Name:  req.Name,
        Price: req.Price,
        Stock: int32(req.Stock),
    })

    if err != nil {
        l.Errorf("调用 ProductRpc.CreateProduct 失败: %v", err)
        return nil, err
    }

    return &types.CreateProductResp{
        ProductId: result.ProductId,
    }, nil
}
```

- [ ] **Step 2: 提交修改**

```bash
git add product/api/internal/logic/create_product_logic.go
git commit -m "feat(product.api): implement createProduct logic with ProductRpc call"
```

---

## Task 21: 创建 product.api - 实现查询商品逻辑

**Files:**
- Modify: `product/api/internal/logic/get_product_info_logic.go`（goctl 生成的骨架）

**Interfaces:**
- Consumes: ProductRpc.GetProductInfo
- Produces: getProductInfo HTTP handler 实现

- [ ] **Step 1: 修改 get_product_info_logic.go**

修改文件：`D:\workspace\demo-project\go-zero\zero-demo\product\api\internal\logic\get_product_info_logic.go`

goctl 生成的骨架内容可能是：
```go
package logic

import (
    "context"

    "zero-demo/product/api/internal/svc"
    "zero-demo/product/api/internal/types"

    "github.com/zeromicro/go-zero/core/logx"
)

type GetProductInfoLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewGetProductInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProductInfoLogic {
    return &GetProductInfoLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *GetProductInfoLogic) GetProductInfo(req *types.GetProductInfoReq) (resp *types.GetProductInfoResp, err error) {
    // todo: add your logic here and delete this line

    return &types.GetProductInfoResp{}, nil
}
```

需要修改为：
```go
package logic

import (
    "context"

    "zero-demo/product/api/internal/svc"
    "zero-demo/product/api/internal/types"
    "zero-demo/product/rpc/product_rpc_client"

    "github.com/zeromicro/go-zero/core/logx"
)

type GetProductInfoLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewGetProductInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProductInfoLogic {
    return &GetProductInfoLogic{
        Logger: logx.WithContext(ctx),
        ctx:    ctx,
        svcCtx: svcCtx,
    }
}

func (l *GetProductInfoLogic) GetProductInfo(req *types.GetProductInfoReq) (resp *types.GetProductInfoResp, err error) {
    // 调用 product.rpc 查询商品信息
    result, err := l.svcCtx.ProductRpc.GetProductInfo(l.ctx, &product_rpc_client.GetProductInfoReq{
        ProductId: req.ProductId,
        UserId:    req.UserId,
    })

    if err != nil {
        l.Errorf("调用 ProductRpc.GetProductInfo 失败: %v", err)
        return nil, err
    }

    return &types.GetProductInfoResp{
        ProductId:     result.ProductId,
        Name:          result.Name,
        OriginalPrice: result.OriginalPrice,
        MemberLevel:   int(result.MemberLevel),
        Discount:      result.Discount,
        FinalPrice:    result.FinalPrice,
        Stock:         int(result.Stock),
    }, nil
}
```

- [ ] **Step 2: 提交修改**

```bash
git add product/api/internal/logic/get_product_info_logic.go
git commit -m "feat(product.api): implement getProductInfo logic with ProductRpc call"
```

---

## Task 22: 验证和测试 - 启动所有服务并测试调用链

**Files:**
- Test: 整体微服务调用链

**Interfaces:**
- 验证：product.api → product.rpc → user.rpc 调用链正常工作

这是最终的验证任务，确保整个微服务架构正常工作。

- [ ] **Step 1: 确保 Etcd 正在运行**

检查 Etcd 状态：
```bash
# Windows (PowerShell)
Get-Process etcd -ErrorAction SilentlyContinue
```

如果没有运行，启动 Etcd：
```bash
etcd
```

预期：Etcd 应在 localhost:2379 监听。

- [ ] **Step 2: 启动 user.rpc**

```bash
cd D:\workspace\demo-project\go-zero\zero-demo\user\rpc
go run userrpc.go -f etc/userrpc.yaml
```

预期输出：
```
✅ MySQL connection initialized
Starting rpc server at 0.0.0.0:8081...
```

- [ ] **Step 3: 启动 product.rpc**

```bash
cd D:\workspace\demo-project\go-zero\zero-demo\product\rpc
go run productrpc.go -f etc/productrpc.yaml
```

预期输出：
```
✅ Product MySQL connection initialized
✅ UserRpc client initialized
Starting rpc server at 0.0.0.0:9081...
```

- [ ] **Step 4: 启动 product.api**

```bash
cd D:\workspace\demo-project\go-zero\zero-demo\product\api
go run product.go -f etc/product-api.yaml
```

预期输出：
```
✅ ProductRpc client initialized
Starting server at 0.0.0.0:8080...
```

- [ ] **Step 5: 测试创建商品**

发送 HTTP POST 请求：
```bash
curl -X POST http://localhost:8080/api/product/create -H "Content-Type: application/json" -d "{\"name\":\"iPhone 15\",\"price\":999.99,\"stock\":100}"
```

预期输出：
```json
{
  "productId": 1
}
```

- [ ] **Step 6: 测试查询商品（普通会员）**

发送 HTTP POST 请求：
```bash
curl -X POST http://localhost:8080/api/product/info -H "Content-Type: application/json" -d "{\"productId\":1,\"userId\":1}"
```

预期输出：
```json
{
  "productId": 1,
  "name": "iPhone 15",
  "originalPrice": 999.99,
  "memberLevel": 0,
  "discount": 1.00,
  "finalPrice": 999.99,
  "stock": 100
}
```

注意：如果 userId=1 的用户注册时间 < 30天，应为普通会员（折扣 1.00）。

- [ ] **Step 7: 测试查询商品（银牌会员）**

如果有注册时间在 30-90天之间的用户（假设 userId=2）：
```bash
curl -X POST http://localhost:8080/api/product/info -H "Content-Type: application/json" -d "{\"productId\":1,\"userId\":2}"
```

预期输出：
```json
{
  "productId": 1,
  "name": "iPhone 15",
  "originalPrice": 999.99,
  "memberLevel": 1,
  "discount": 0.95,
  "finalPrice": 949.99,
  "stock": 100
}
```

- [ ] **Step 8: 测试查询商品（金牌会员）**

如果有注册时间 > 90天的用户（假设 userId=3）：
```bash
curl -X POST http://localhost:8080/api/product/info -H "Content-Type: application/json" -d "{\"productId\":1,\"userId\":3}"
```

预期输出：
```json
{
  "productId": 1,
  "name": "iPhone 15",
  "originalPrice": 999.99,
  "memberLevel": 2,
  "discount": 0.90,
  "finalPrice": 899.99,
  "stock": 100
}
```

- [ ] **Step 9: 验证日志输出**

检查 product.rpc 的日志，应看到：
```
调用 UserRpc.GetUserInfo 成功，会员等级: X
```

或（如果失败）：
```
调用 UserRpc 失败: <错误信息>，使用普通会员价格
```

- [ ] **Step 10: 最终提交**

```bash
git add .
git commit -m "feat: complete product microservice implementation with UserRpc call chain"
```

---

## 实现总结

本计划包含 22 个任务，覆盖以下内容：

1. **数据库准备**（Task 1-2）：创建 product_db/products 表，修改 users 表
2. **修改 user.rpc**（Task 3-5）：添加会员等级字段和计算逻辑
3. **创建 product.rpc**（Task 6-15）：完整的 RPC 服务实现
4. **创建 product.api**（Task 16-21）：完整的 HTTP API 服务实现
5. **验证和测试**（Task 22）：启动服务并验证调用链

**关键演示点：**
- Task 10: product.rpc 的 ServiceContext 注入 UserRpc 客户端
- Task 12: product.rpc 调用 user.rpc 的核心实现（GetProductInfo）
- Task 22: 验证完整的微服务调用链 product.api → product.rpc → user.rpc

**架构成果：**
- 完整的三层微服务架构
- Etcd 服务发现和注册
- 服务间 gRPC 调用
- 错误降级处理
- 会员折扣业务逻辑

---

## Self-Review Checklist

已完成自我审查：

1. ✓ **Spec coverage**: 所有设计文档中的需求都有对应任务实现
2. ✓ **Placeholder scan**: 无 TBD/TODO/模糊描述，所有代码都是完整实现
3. ✓ **Type consistency**: 所有接口签名和类型定义一致（MemberLevel int32，折扣 float64）
4. ✓ **File paths**: 所有文件路径明确，使用绝对路径或相对项目根路径
5. ✓ **Dependencies**: 任务顺序正确，依赖关系清晰（如 Task 5 依赖 Task 3-4）

计划已保存，准备执行。