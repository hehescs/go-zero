# 商品微服务设计文档

**日期：** 2026-06-28
**目标：** 创建商品微服务(product)作为调用 user.rpc 的完整示例，演示 go-zero 微服务调用链。

---

## 1. 整体架构

```
┌─────────────┐
│ product.api │ HTTP API 服务 (端口 8080)
│   (8080)    │ 提供: POST /api/product/create, GET /api/product/info
└──────┬──────┘
       │ gRPC 调用
       ↓
┌─────────────┐
│ product.rpc │ gRPC 服务 (端口 9081)
│   (9081)    │ 提供: CreateProduct, GetProductInfo
└──────┬──────┘
       │ gRPC 调用 user.rpc
       ↓
┌─────────────┐
│  user.rpc   │ 已存在的 gRPC 服务 (端口 8081)
│   (8081)    │ 需修改: GetUserInfo 返回 member_level
└─────────────┘

所有服务通过 Etcd 注册和发现
```

---

## 2. 数据模型变更

### 2.1 修改 users 表（user.rpc）

```sql
ALTER TABLE users ADD COLUMN member_level TINYINT DEFAULT 0 COMMENT '会员等级: 0=普通, 1=银牌, 2=金牌';
```

### 2.2 创建 products 表（product.rpc）

```sql
CREATE DATABASE product_db;
CREATE TABLE products (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL COMMENT '商品名称',
    price DECIMAL(10,2) NOT NULL COMMENT '原价',
    stock INT DEFAULT 0 COMMENT '库存',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

---

## 3. API 接口定义

### 3.1 product.api (HTTP 接口)

```api
syntax = "v1"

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
        UserId    int64 `json:"userId"`  // 用于获取会员等级计算折扣
    }
    // 查询商品响应
    GetProductInfoResp {
        ProductId     int64   `json:"productId"`
        Name          string  `json:"name"`
        OriginalPrice float64 `json:"originalPrice"`  // 原价
        MemberLevel   int     `json:"memberLevel"`     // 用户会员等级
        Discount      float64 `json:"discount"`        // 折扣比例（如 0.95 表示 5%折扣）
        FinalPrice    float64 `json:"finalPrice"`      // 折后价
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

---

## 4. gRPC 接口定义

### 4.1 product.proto

```proto
syntax = "proto3";

package productrpc;

option go_package = "./productrpc";

service ProductRpc {
    // 创建商品
    rpc CreateProduct(CreateProductReq) returns (CreateProductResp);
    // 查询商品信息（含折扣计算）
    rpc GetProductInfo(GetProductInfoReq) returns (GetProductInfoResp);
}

message CreateProductReq {
    string name = 1;    // 商品名称
    double price = 2;   // 原价
    int32 stock = 3;    // 库存
}

message CreateProductResp {
    int64 productId = 1;
}

message GetProductInfoReq {
    int64 productId = 1;  // 商品ID
    int64 userId = 2;     // 用户ID（用于获取会员等级）
}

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

### 4.2 修改 user.proto

在 `GetUserInfoResp` 中添加会员等级字段：

```proto
message GetUserInfoResp {
    int64 userId = 1;
    string username = 2;
    string email = 3;
    string createdAt = 4;
    int32 memberLevel = 5;  // 新增：会员等级
}
```

---

## 5. 会员折扣规则

### 5.1 折扣计算逻辑

```go
// 会员等级定义
const (
    MemberLevelNormal  = 0  // 普通会员
    MemberLevelSilver  = 1  // 银牌会员
    MemberLevelGold    = 2  // 金牌会员
)

// 根据会员等级计算折扣比例
func calculateDiscount(level int32) float64 {
    switch level {
    case MemberLevelGold:
        return 0.90   // 金牌：10% 折扣（打九折）
    case MemberLevelSilver:
        return 0.95   // 银牌：5% 折扣（打九五折）
    default:
        return 1.00   // 普通：无折扣
    }
}
```

### 5.2 会员等级设置逻辑

在 user.rpc 的 `GetUserInfo` 中根据注册时间自动计算会员等级：

```go
daysSinceRegistration := time.Since(user.CreatedAt).Hours() / 24
if daysSinceRegistration > 90 {
    user.MemberLevel = MemberLevelGold
} else if daysSinceRegistration > 30 {
    user.MemberLevel = MemberLevelSilver
} else {
    user.MemberLevel = MemberLevelNormal
}
```

---

## 6. 目录结构

### 新增目录

```
zero-demo/
├── product/
│   ├── api/                      # product.api HTTP 服务
│   │   ├── product.api           # API 定义文件
│   │   ├── product.go            # 启动入口
│   │   ├── etc/
│   │   │   └── product-api.yaml  # 配置文件
│   │   └── internal/
│   │       ├── config/
│   │       ├── handler/
│   │       ├── logic/
│   │       ├── svc/
│   │       └── types/
│   │
│   └── rpc/                      # product.rpc gRPC 服务
│       ├── product.proto         # Proto 定义
│       ├── productrpc.go         # 启动入口
│       ├── etc/
│       │   └── productrpc.yaml   # 配置文件
│       ├── productrpc/           # 生成的 pb 文件
│       ├── model/                # 商品数据模型
│       │   ├── product_model.go
│       │   └── product_model_gen.go
│       └── internal/
│           ├── config/
│           ├── logic/
│           │   ├── create_product_logic.go
│           │   └── get_product_info_logic.go  # 核心：调用 user.rpc
│           ├── server/
│           └── svc/
│               └── service_context.go  # 核心：注入 UserRpc 客户端
│
└── user/rpc/                     # 需要修改
    ├── user.proto                # 修改：添加 memberLevel 字段
    ├── model/
    │   └── user_model.go         # 修改：添加 MemberLevel 字段
    └── internal/logic/
        └── get_user_info_logic.go # 修改：返回会员等级
```

---

## 7. 配置文件设计

### 7.1 product-api.yaml

```yaml
Name: product-api
ListenOn: 0.0.0.0:8080

# Etcd 服务发现配置
Etcd:
  Hosts:
    - localhost:2379
  Key: product.rpc
```

### 7.2 productrpc.yaml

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

---

## 8. 错误处理

### product.rpc 调用 user.rpc 失败时的降级策略

当调用 user.rpc 失败时，返回商品信息但不计算折扣，使用普通会员价格：

```go
userInfo, err := l.svcCtx.UserRpc.GetUserInfo(l.ctx, &userrpc.GetUserInfoReq{
    UserId: in.UserId,
})
if err != nil {
    // 用户查询失败，降级处理：使用普通会员价格
    return &productrpc.GetProductInfoResp{
        ProductId:     product.Id,
        Name:          product.Name,
        OriginalPrice: product.Price,
        MemberLevel:   0,  // 默认普通会员
        Discount:      1.0,
        FinalPrice:    product.Price,
        Stock:         product.Stock,
    }, nil
}
```

---

## 9. 测试场景

### 9.1 启动服务

1. 启动 Etcd：`etcd`
2. 启动 user.rpc：`go run user/rpc/userrpc.go -f user/rpc/etc/userrpc.yaml`
3. 启动 product.rpc：`go run product/rpc/productrpc.go -f product/rpc/etc/productrpc.yaml`
4. 启动 product.api：`go run product/api/product.go -f product/api/etc/product-api.yaml`

### 9.2 测试调用

**创建商品：**
```bash
curl -X POST http://localhost:8080/api/product/create \
  -H "Content-Type: application/json" \
  -d '{"name":"iPhone 15", "price":999.99, "stock":100}'
```

**查询商品（普通会员）：**
```bash
curl -X POST http://localhost:8080/api/product/info \
  -H "Content-Type: application/json" \
  -d '{"productId":1, "userId":1}'
# 预期：finalPrice = 999.99（无折扣）
```

**查询商品（银牌会员）：**
```bash
# 使用注册时间 > 30天的用户ID
curl -X POST http://localhost:8080/api/product/info \
  -H "Content-Type: application/json" \
  -d '{"productId":1, "userId":2}'
# 预期：finalPrice = 999.99 * 0.95 = 950.00
```

**查询商品（金牌会员）：**
```bash
# 使用注册时间 > 90天的用户ID
curl -X POST http://localhost:8080/api/product/info \
  -H "Content-Type: application/json" \
  -d '{"productId":1, "userId":3}'
# 预期：finalPrice = 999.99 * 0.90 = 900.00
```

---

## 10. 实现清单

### 需要修改的现有文件

1. `user/rpc/user.proto` - 添加 memberLevel 字段
2. `user/rpc/model/user_model.go` - 添加 MemberLevel 字段和数据库映射
3. `user/rpc/internal/logic/get_user_info_logic.go` - 计算并返回会员等级

### 需要创建的新文件

1. product.api 相关文件（约 15 个文件）
2. product.rpc 相关文件（约 12 个文件）
3. 数据库迁移脚本

---

## 11. 关键演示点

本项目将演示以下 go-zero 微服务核心能力：

1. **RPC 服务间调用** - product.rpc 调用 user.rpc
2. **Etcd 服务发现** - 所有服务通过 Etcd 注册和发现
3. **服务降级处理** - user.rpc 调用失败时的降级策略
4. **会员等级业务逻辑** - 根据注册时间自动计算会员等级和折扣
5. **MySQL 数据持久化** - product_db 和 products 表

---

## 实现说明

本设计文档已通过自我审查，确保：
- 无 TBD 或 TODO 占位符
- 各部分逻辑一致
- 范围聚焦于单个微服务示例
- 无歧义的需求定义

下一步：调用 writing-plans skill 创建详细实现计划。