# Nacos Docker 完整配置指南

## 问题诊断

当前 Nacos 容器端口映射：
- 容器内部 8080 → 宿主机 8848（只映射了 Console 端口）
- 容器内部 8848（服务注册端口）→ ❌ 没有映射

**问题：** go-zero 的 RPC 服务无法连接到容器内部的 8848 端口，导致服务注册失败。

## 正确的 Nacos Docker 启动命令

### 方式 1：完整端口映射（推荐）

```bash
# 停止并删除旧容器
docker stop nacos-server
docker rm nacos-server

# 启动新的 Nacos 容器（完整端口映射）
docker run -d \
  --name nacos-server \
  --restart=always \
  -e MODE=standalone \
  -e NACOS_AUTH_ENABLE=false \
  -p 8848:8848 \
  -p 9848:9848 \
  -p 9849:9849 \
  -p 8080:8080 \
  nacos/nacos-server:v2.2.0
```

**端口说明：**
- **8848**: 服务注册/发现 HTTP 端口
- **9848**: 客户端 gRPC 请求端口
- **9849**: 服务端 gRPC 请求端口
- **8080**: Nacos Console（可选）

### 方式 2：仅映射核心端口（最小配置）

```bash
docker run -d \
  --name nacos-server \
  --restart=always \
  -e MODE=standalone \
  -p 8848:8848 \
  -p 9848:9848 \
  -p 9849:9849 \
  nacos/nacos-server:v2.2.0
```

### 方式 3：使用 Docker Compose（最优雅）

```yaml
version: '3.8'

services:
  nacos:
    image: nacos/nacos-server:v2.2.0
    container_name: nacos-server
    restart: always
    environment:
      - MODE=standalone
      - NACOS_AUTH_ENABLE=false
      - JVM_XMS=512m
      - JVM_XMX=512m
    ports:
      - "8848:8848"
      - "9848:9848"
      - "9849:9849"
      - "8080:8080"
    volumes:
      - nacos_data:/home/nacos/logs

volumes:
  nacos_data:
```

启动命令：
```bash
docker-compose up -d
```

---

## 验证 Nacos 启动成功

### 步骤 1: 检查容器状态

```powershell
docker ps --filter "name=nacos"
```

应该看到：
```
CONTAINER ID   IMAGE                    STATUS          PORTS
xxx            nacos/nacos-server:...   Up 2 minutes    0.0.0.0:8848->8848/tcp
                                                        0.0.0.0:9848->9848/tcp
                                                        0.0.0.0:9849->9849/tcp
                                                        0.0.0.0:8080->8080/tcp
```

### 步骤 2: 访问 Nacos Console

浏览器访问：
- Console: http://localhost:8080/nacos
- 或 HTTP API: http://localhost:8848/nacos

用户名/密码: nacos/nacos

### 步骤 3: 测试服务注册 API

```powershell
# 查询服务列表
Invoke-RestMethod -Uri "http://localhost:8848/nacos/v1/ns/service/list?pageNo=1&pageSize=10"
```

---

## 修改项目配置（连接到正确的 Nacos）

当前配置保持不变，因为 localhost:8848 现在会正确映射到容器内部的 8848 端口。

---

## 完整测试流程

### 1. 重启 Nacos（正确端口映射）

```powershell
# 停止旧容器
docker stop nacos-server
docker rm nacos-server

# 启动新容器（完整端口）
docker run -d --name nacos-server -e MODE=standalone -p 8848:8848 -p 9848:9848 -p 9849:9849 -p 8080:8080 nacos/nacos-server:v2.2.0

# 等待启动
Start-Sleep -Seconds 10
```

### 2. 验证 Nacos

```powershell
# 访问 Console
Start-Process "http://localhost:8080/nacos"

# 或测试 API
Invoke-WebRequest -Uri "http://localhost:8848/nacos/v1/console/health/readiness"
```

### 3. 启动 RPC 服务

```bash
cd user/rpc
go run userrpc.go -f etc/userrpc.yaml
```

观察日志，应该看到 Nacos 注册成功的提示。

### 4. 查看 Nacos 服务注册

访问 http://localhost:8080/nacos

【服务管理】→【服务列表】

应该看到：
- 服务名: user.rpc
- 实例数: 1
- 状态: 健康

### 5. 启动 API 服务

```bash
cd user/api
go run user.go -f etc/user-api.yaml
```

### 6. 测试接口

```powershell
Invoke-RestMethod -Method POST -Uri "http://localhost:8888/api/user/register" `
  -Headers @{"Content-Type"="application/json"} `
  -Body '{"username":"test","password":"123","email":"test@test.com"}'
```

---

## 常见问题

### Q: Nacos 启动很慢怎么办？

A: Nacos 需要约 10-20 秒启动，请耐心等待。

### Q: 如何查看 Nacos 日志？

```powershell
docker logs nacos-server --tail 50
```

### Q: Nacos Console 和 API 端口有什么区别？

- **Console (8080)**: 管理界面，http://localhost:8080/nacos
- **HTTP API (8848)**: 服务注册/发现 API，http://localhost:8848/nacos/v1/...
- **gRPC (9848/9849)**: 高性能通信端口

---

## 总结

当前问题根源：Nacos 容器端口映射不完整。

解决方案：重新启动 Nacos 容器，完整映射所有端口（8848, 9848, 9849, 8080）。

完成后，go-zero 的服务注册发现功能将正常工作。