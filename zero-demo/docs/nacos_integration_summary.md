# go-zero Nacos 完整集成方案

## 当前状态总结

| 功能 | 实现状态 | 说明 |
|------|---------|------|
| Nacos Resolver | ✅ 已实现 | API 客户端可以发现服务 |
| Nacos 服务注册 | ❌ 未实现 | RPC 服务未注册到 Nacos |
| 动态服务发现 | ⚠️ 部分实现 | Resolver 已实现，但无服务可发现 |

## 下一步：实现 RPC 服务注册到 Nacos

需要手动在 RPC 服务启动时注册到 Nacos。

### 实现方式 1：修改 RPC 启动代码

```go
// user/rpc/userrpc.go
package main

import (
    ...
    "github.com/nacos-group/nacos-sdk-go/v2/clients"
    "github.com/nacos-group/nacos-sdk-go/v2/common/constant"
    "github.com/nacos-group/nacos-sdk-go/v2/vo"
)

func main() {
    flag.Parse()

    var c config.Config
    conf.MustLoad(*configFile, &c)
    ctx := svc.NewServiceContext(c)

    // ✅ 注册服务到 Nacos
    if c.Nacos.Host != "" {
        registerToNacos(c)
    }

    s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
        userrpc.RegisterUserRpcServer(grpcServer, server.NewUserRpcServer(ctx))
        ...
    })
    ...
}

func registerToNacos(c config.Config) {
    client, err := clients.NewNamingClient(
        vo.NacosClientParam{
            ClientConfig: &constant.ClientConfig{
                NamespaceId: "public",
                Username:    "nacos",
                Password:    "nacos",
            },
            ServerConfigs: []constant.ServerConfig{
                {
                    IpAddr: c.Nacos.Host,
                    Port:   c.Nacos.Port,
                },
            },
        },
    )
    if err != nil {
        log.Fatalf("Failed to create Nacos client: %v", err)
    }

    // 注册服务实例
    ip := getLocalIP()
    port := extractPort(c.ListenOn)

    _, err = client.RegisterInstance(vo.RegisterInstanceParam{
        Ip:          ip,
        Port:        port,
        ServiceName: "user.rpc",
        GroupName:   "DEFAULT_GROUP",
        Weight:      10,
        Enable:      true,
        Healthy:     true,
        Ephemeral:   true,
    })

    if err != nil {
        log.Fatalf("Failed to register to Nacos: %v", err)
    }

    log.Printf("✅ RPC service registered to Nacos: %s:%d", ip, port)
}
```

### 实现方式 2：使用 go-zero 扩展机制

如果不想修改 go-zero 源代码，可以使用扩展机制：

```go
// 创建自定义 Server 启动器
type NacosRpcServer struct {
    *zrpc.RpcServer
    namingClient naming_client.INamingClient
    serviceName string
}

func NewNacosRpcServer(c RpcServerConf, opts ...ServerOption) (*NacosRpcServer, error) {
    server := zrpc.MustNewServer(c, opts...)
    // 创建 Nacos 客户端并注册
    ...
    return &NacosRpcServer{
        RpcServer: server,
        namingClient: client,
        serviceName: c.Name,
    }, nil
}

func (s *NacosRpcServer) Start() {
    // 注册服务
    s.register()
    // 启动 RPC 服务
    s.RpcServer.Start()
}

func (s *NacosRpcServer) Stop() {
    // 取消注册
    s.deregister()
    // 停止 RPC 服务
    s.RpcServer.Stop()
}
```

---

## 简化方案（立即可用）

如果想要快速测试，可以切换到 go-zero 原生支持的 **Etcd**：

```bash
# 启动 Etcd
docker run -d --name etcd -p 2379:2379 bitnami/etcd

# 修改 RPC 配置
Etcd:
  Hosts:
    - localhost:2379
  Key: user.rpc

# 修改 API 配置
UserRpcConf:
  Etcd:
    Hosts:
      - localhost:2379
    Key: user.rpc

# 重启服务即可
```

**优点：**
- go-zero 官方支持
- 立即可用
- 无需额外开发

---

## 总结

**go-zero v1.10.2 原生不支持 Nacos**。

我已经为你实现了：
- ✅ Nacos Resolver（客户端发现）
- ❌ Nacos 服务注册（需要额外实现）

**下一步选择：**
1. **完成 Nacos 服务注册实现**（我可以帮你实现）
2. **切换到 Etcd**（立即可用，官方支持）
3. **使用直连模式**（适合单体项目）

你想选择哪个方向？