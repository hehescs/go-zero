# Nacos 服务发现验证步骤

## 当前问题诊断

错误信息：
```
dial tcp: lookup tcp///user.rpc: unknown port
```

这说明 API 无法通过 Nacos 找到 RPC 服务。

## 可能的原因

1. RPC 服务没有成功注册到 Nacos
2. Nacos 地址配置有问题
3. Target URL 格式不正确

## 验证步骤

### 步骤 1: 检查 Nacos 是否运行

```powershell
# 检查 Docker 容器
docker ps | Select-String "nacos"

# 或者检查端口
netstat -ano | findstr ":8848"
```

### 步骤 2: 访问 Nacos 控制台

打开浏览器访问：
http://localhost:8848/nacos

用户名/密码: nacos/nacos

进入【服务管理】→【服务列表】

查看是否有 `user.rpc` 服务注册。

### 步骤 3: 手动验证服务注册

在 Nacos 控制台应该看到：

服务名: user.rpc
实例数: 1
健康实例: 1
触发保护阈值: false

实例详情:
- IP: 127.0.0.1 或 192.168.x.x
- Port: 8081
- 状态: 健康 ✓

### 步骤 4: 如果没有看到服务注册

可能原因：
- go-zero 的 Nacos 注册配置不正确
- RPC 服务启动时没有成功注册

解决方法：
检查 go-zero 版本和 Nacos SDK 版本是否兼容。

## 正确的 Nacos 配置示例

### RPC 服务端配置（注册）

```yaml
Name: user.rpc
ListenOn: 0.0.0.0:8081

# Nacos 服务注册配置
Nacos:
  Host: localhost
  Port: 8848
  Namespace: public
  Group: DEFAULT_GROUP

Mysql:
  DataSource: root:123456@tcp(localhost:3306)/user_db?charset=utf8mb4&parseTime=true
```

### API 客户端配置（发现）

```yaml
Name: user-api
Host: 0.0.0.0
Port: 8888

UserRpcConf:
  Target: nacos://user.rpc?namespace=public&group=DEFAULT_GROUP&address=localhost:8848
```

## 测试服务发现

```bash
# 启动 RPC 后，查询 Nacos 服务列表
curl -X GET "http://localhost:8848/nacos/v1/ns/instance/list?serviceName=user.rpc"

# 应该返回类似：
{
  "hosts": [
    {
      "ip": "127.0.0.1",
      "port": 8081,
      "serviceName": "user.rpc",
      "healthy": true
    }
  ]
}
```

## 故障排查

### 检查 go-zero 日志

RPC 服务启动后应该有类似日志：
```
Registering service user.rpc to Nacos...
```

如果没有，说明注册失败。

### 检查网络连接

```bash
# 从 RPC 服务所在机器连接 Nacos
curl http://localhost:8848/nacos/

# 如果失败，可能是网络不通
```

### 检查配置格式

go-zero 的 Nacos Target URL 格式：
```
nacos://<服务名>?namespace=<命名空间>&group=<分组>&address=<Nacos地址>
```

注意：
- `address` 是 Nacos 服务器的地址
- `服务名` 必须和 RPC 配置的 `Name` 一致