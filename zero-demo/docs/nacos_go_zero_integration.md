# go-zero Nacos 服务发现完整解决方案

## 问题诊断

当前错误：
```
dial tcp: lookup tcp///user.rpc: unknown port
```

**根本原因：** go-zero 的 Nacos 服务发现配置方式可能不正确。

---

## go-zero Nacos 服务发现的正确配置方式

### 方式 1：使用 Etcd（官方推荐）

go-zero 默认使用 Etcd 作为服务发现，配置更简单：

**RPC 配置：**
```yaml
Name: user.rpc
ListenOn: 0.0.0.0:8081

Etcd:
  Hosts:
    - localhost:2379
  Key: user.rpc
```

**API 配置：**
```yaml
UserRpcConf:
  Etcd:
    Hosts:
      - localhost:2379
    Key: user.rpc
```

---

### 方式 2：使用 Consul（go-zero 支持）

**RPC 配置：**
```yaml
Name: user.rpc
ListenOn: 0.0.0.0:8081

Consul:
  Host: localhost
  Port: 8500
  Key: user.rpc
```

**API 配置：**
```yaml
UserRpcConf:
  Consul:
    Host: localhost
    Port: 8500
    Key: user.rpc
```

---

### 方式 3：使用 Nacos（需要额外配置）

go-zero 对 Nacos 的支持需要特殊配置：

**RPC 配置（服务注册）：**
```yaml
Name: user.rpc
ListenOn: 0.0.0.0:8081

# go-zero 的 Nacos 配置（继承自 RpcServerConf）
Nacos:
  Host: localhost
  Port: 8848
  Namespace: public
  Group: DEFAULT_GROUP
  User: nacos
  Password: nacos

Mysql:
  DataSource: root:123456@tcp(localhost:3306)/user_db?charset=utf8mb4&parseTime=true
```

**API 配置（服务发现）：**

方式 A：使用 Target（需要正确格式）
```yaml
UserRpcConf:
  Target: nacos://user.rpc?namespace=public&group=DEFAULT_GROUP&address=localhost:8848&username=nacos&password=nacos
```

方式 B：使用 Endpoints（直连，不使用服务发现）
```yaml
UserRpcConf:
  Endpoints:
    - 127.0.0.1:8081
```

---

## 当前项目的解决方案

### 建议 1：简化架构（快速方案）

如果只是学习或演示项目，建议使用直连模式：

**修改 API 配置：**
```yaml
UserRpcConf:
  Endpoints:
    - 127.0.0.1:8081
```

**优点：**
- 简单可靠
- 无需依赖 Nacos
- 立即可用

**缺点：**
- 无法动态发现服务地址
- 无法多实例负载均衡

---

### 建议 2：完整改造（生产方案）

创建完整的服务发现演示：

**步骤 1：启动 Etcd（替代 Nacos）**
```bash
docker run -d --name etcd \
  -p 2379:2379 \
  -p 2380:2380 \
  bitnami/etcd:latest
```

**步骤 2：修改配置使用 Etcd**
```yaml
# RPC
Etcd:
  Hosts:
    - localhost:2379
  Key: user.rpc

# API
UserRpcConf:
  Etcd:
    Hosts:
      - localhost:2379
    Key: user.rpc
```

**步骤 3：启动多个 RPC 实例演示负载均衡**

---

### 建议 3：研究 go-zero Nacos 实现

检查 go-zero 是否真正支持 Nacos 服务发现：

1. 查看 go-zero 版本（是否支持 Nacos）
2. 检查 Nacos SDK 配置是否正确
3. 可能需要使用 go-zero 的其他配置方式

---

## 快速测试方案（直连模式）

为了快速演示，先用直连模式：

```yaml
# API 配置修改为直连
UserRpcConf:
  Endpoints:
    - 127.0.0.1:8081
```

重启 API 服务后测试接口：
```bash
curl -X POST http://localhost:8888/api/user/register \
  -H "Content-Type: application/json" \
  -d '{"username":"test","password":"123","email":"test@test.com"}'
```

如果接口正常工作，说明服务本身没问题，只是 Nacos 配置有问题。

---

## 总结

**当前状态：**
- ✅ RPC 服务正常启动
- ✅ API 服务正常启动
- ✅ MySQL 数据库正常工作
- ❌ Nacos 服务发现配置有问题

**下一步：**
1. 先使用直连模式完成项目演示
2. 然后研究 go-zero 的正确 Nacos 配置方式
3. 或者切换到 Etcd（go-zero 默认支持）

**建议：** 如果想真正使用 Nacos 服务发现，需要深入研究 go-zero 对 Nacos 的支持实现，或者切换到 Etcd。