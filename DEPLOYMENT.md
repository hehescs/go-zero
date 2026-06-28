# Docker Compose 部署指南

## 快速开始

### 1. 构建和启动服务
```bash
# 构建所有服务镜像
make build

# 启动所有服务
make up
```

### 2. 查看服务状态
```bash
make status
```

### 3. 测试 API
```bash
make test
```

---

## 可用命令

### 服务管理
```bash
make build       # 构建所有镜像
make up          # 启动所有服务
make down        # 停止所有服务
make restart     # 重启所有服务
make status      # 查看服务状态
make logs        # 查看所有日志
```

### 查看特定服务日志
```bash
make logs-user            # user.rpc 日志
make logs-product-rpc     # product.rpc 日志
make logs-product-api     # product.api 日志
make logs-mysql           # MySQL 日志
make logs-etcd            # Etcd 日志
```

### 测试和调试
```bash
make test         # 测试 API 接口
make mysql-cli    # 进入 MySQL 命令行
make etcd-cli     # 进入 Etcd 命令行
make etcd-services # 查看已注册的服务
make monitor      # 监控资源使用
```

### 清理
```bash
make clean-containers  # 清理容器和镜像（保留数据）
make clean             # 完全清理（包括数据）
```

---

## 服务架构

```
┌─────────────────┐
│  product.api    │ HTTP API (8080)
│   Port: 8080    │
└────────┬────────┘
         │ gRPC
         ↓
┌─────────────────┐
│  product.rpc    │ gRPC Service (9081)
│   Port: 9081    │
└────────┬────────┘
         │ gRPC
         ↓
┌─────────────────┐
│   user.rpc      │ gRPC Service (8081)
│   Port: 8081    │
└─────────────────┘

支持服务：
├── MySQL (3306)        # 数据库
├── Etcd (2379)         # 服务发现
```

---

## 测试数据

### 商品数据（product_db.products）
- iPhone 15 (999.99)
- MacBook Pro (1299.99)
- iPad Air (599.99)
- Apple Watch (399.99)
- AirPods Pro (249.99)

### 用户数据（user_db.users）
- alice (普通会员，刚注册)
- bob (银牌会员，注册45天)
- charlie (金牌会员，注册120天，享10%折扣)
- david (普通会员)
- emma (银牌会员，注册60天，享5%折扣)

---

## API 测试示例

### 创建商品
```bash
curl -X POST http://localhost:8080/api/product/create \
  -H "Content-Type: application/json" \
  -d '{"name":"Galaxy S24","price":899.99,"stock":80}'
```

### 查询商品（普通会员）
```bash
curl -X POST http://localhost:8080/api/product/info \
  -H "Content-Type: application/json" \
  -d '{"productId":1,"userId":1}'
# 响应：finalPrice = 999.99（无折扣）
```

### 查询商品（银牌会员）
```bash
curl -X POST http://localhost:8080/api/product/info \
  -H "Content-Type: application/json" \
  -d '{"productId":1,"userId":2}'
# 响应：finalPrice = 999.99 * 0.95 = 950.00
```

### 查询商品（金牌会员）
```bash
curl -X POST http://localhost:8080/api/product/info \
  -H "Content-Type: application/json" \
  -d '{"productId":1,"userId":3}'
# 响应：finalPrice = 999.99 * 0.90 = 900.00
```

---

## 开发模式（本地运行）

如果不想使用 Docker，可以本地运行：

### 1. 启动依赖服务（MySQL + Etcd）
```bash
docker-compose up -d mysql etcd
```

### 2. 本地运行微服务
```bash
# user.rpc
make dev-user-rpc

# product.rpc
make dev-product-rpc

# product.api
make dev-product-api
```

---

## 常见问题

### Q: 服务启动失败？
检查依赖服务是否健康：
```bash
docker-compose ps
```

### Q: MySQL 初始化失败？
手动初始化：
```bash
make mysql-init
```

### Q: 服务发现失败？
检查 Etcd：
```bash
make etcd-services
```

### Q: API 调用失败？
检查日志：
```bash
make logs-product-api
make logs-product-rpc
make logs-user-rpc
```

---

## 环境变量说明

服务支持以下环境变量（Docker Compose 自动配置）：

- `MYSQL_HOST` - MySQL 主机地址（默认：mysql）
- `ETCD_HOST` - Etcd 主机地址（默认：etcd）
- `USER_RPC_HOST` - user.rpc 主机地址（默认：user-rpc）
- `PRODUCT_RPC_HOST` - product.rpc 主机地址（默认：product-rpc）

---

## 技术栈

- **go-zero v1.10.2** - 微服务框架
- **gRPC** - RPC 通信
- **Etcd v3.5.31** - 服务发现
- **MySQL 8.0** - 数据存储
- **Docker Compose** - 容器编排

---

## 下一步

1. ✅ 已实现完整的微服务架构
2. ✅ 已配置 Docker Compose 部署
3. ✅ 已创建 Makefile 简化操作
4. ⏭️ 可以扩展更多服务（如订单服务、支付服务）

---

**部署完成！** 使用 `make up` 启动服务，`make test` 测试 API。