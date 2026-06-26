# Nacos 安装指南

## 方式 1：下载官方版本（推荐）

### 下载地址
```
https://github.com/alibaba/nacos/releases
选择最新稳定版本（如 2.x）
下载 nacos-server-2.x.x.zip
```

### 安装步骤
```bash
# Windows
1. 解压 nacos-server-2.x.x.zip 到任意目录（如 D:\nacos）
2. 进入 bin 目录
3. 启动单机模式：
   startup.cmd -m standalone

# Linux/Mac
1. 解压 tar.gz 文件
2. 进入 bin 目录
3. 启动单机模式：
   sh startup.sh -m standalone
```

### 访问 Nacos
```
控制台地址: http://localhost:8848/nacos
用户名: nacos
密码: nacos
```

---

## 方式 2：使用 Docker（最快）

```bash
# 启动 Nacos（单机模式）
docker run -d \
  --name nacos \
  -e MODE=standalone \
  -p 8848:8848 \
  nacos/nacos-server:latest

# 访问
http://localhost:8848/nacos
用户名/密码: nacos/nacos
```

---

## 方式 3：集成到项目（开发环境）

如果你不想单独启动 Nacos，可以：
1. 继续使用当前的直连模式（不依赖 Nacos）
2. 后期需要服务发现时再安装

---

## 启动成功验证

访问 http://localhost:8848/nacos

【服务管理】→【服务列表】
应该看到空列表（因为还没启动 RPC）

---

## 启动服务流程（使用 Nacos）

```bash
# 1. 启动 Nacos
startup.cmd -m standalone

# 2. 启动 RPC（会自动注册到 Nacos）
cd user/rpc
go run userrpc.go -f etc/userrpc.yaml

# 3. 查看 Nacos 服务注册
访问 http://localhost:8848/nacos
【服务管理】→【服务列表】
应该看到:
  服务名: user.rpc
  实例数: 1
  地址: 127.0.0.1:8081 (健康)

# 4. 启动 API（会从 Nacos 发现 RPC）
cd ../..
cd user/api
go run user.go -f etc/user-api.yaml

# 5. 测试接口
curl -X POST http://localhost:8888/api/user/register \
  -H "Content-Type: application/json" \
  -d '{"username":"test","password":"123","email":"test@test.com"}'
```

---

## 多实例负载均衡演示（展示 Nacos 价值）

```bash
# 启动 RPC 实例 1（端口 8081）
go run userrpc.go -f etc/userrpc.yaml

# 启动 RPC 实例 2（端口 8082）
# 复制配置文件，修改端口
cp etc/userrpc.yaml etc/userrpc-8082.yaml
# 修改 ListenOn: 0.0.0.0:8082
go run userrpc.go -f etc/userrpc-8082.yaml

# 启动 RPC 实例 3（端口 8083）
cp etc/userrpc.yaml etc/userrpc-8083.yaml
# 修改 ListenOn: 0.0.0.0:8083
go run userrpc.go -f etc/userrpc-8083.yaml

# 查看 Nacos 服务注册
http://localhost:8848/nacos
【服务管理】→【服务列表】
应该看到:
  服务名: user.rpc
  实例数: 3  ← 注意这里有 3 个实例了！
  实例列表:
    - 127.0.0.1:8081 (健康)
    - 127.0.0.1:8082 (健康)
    - 127.0.0.1:8083 (健康)

# 启动 API
go run user.go -f etc/user-api.yaml

# 测试负载均衡（发送 10 个请求）
for i in {1..10}; do
  curl -X POST http://localhost:8888/api/user/register \
    -H "Content-Type: application/json" \
    -d "{\"username\":\"user_$i\",\"password\":\"pass$i\",\"email\":\"user$i@test.com\"}"
  sleep 1
done

# 观察 RPC 实例日志
# 每个实例应该处理了约 3-4 个请求（Nacos 自动负载均衡）
```