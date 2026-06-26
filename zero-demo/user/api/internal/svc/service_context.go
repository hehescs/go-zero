package svc

import (
	"log"

	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
	"github.com/zeromicro/go-zero/zrpc"
	"gopkg.in/yaml.v3"

	"zero-demo/user/api/internal/config"
	"zero-demo/user/rpc/userrpc"
)

type ServiceContext struct {
	Config  config.Config
	UserRpc userrpc.UserRpcClient // 注入 RPC 客户端
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 创建 RPC 客户端（通过 Nacos 服务发现）
	client := zrpc.MustNewClient(c.UserRpcConf)

	return &ServiceContext{
		Config:  c,
		UserRpc: userrpc.NewUserRpcClient(client.Conn()),
	}
}

// loadRemoteConfig 从 Nacos 拉取远程配置
func loadRemoteConfig(nacosConf config.NacosConf) (*config.Config, error) {
	// 如果没配置 Nacos，直接返回 nil
	if nacosConf.Host == "" || nacosConf.DataId == "" {
		log.Println("ℹ️ Nacos config not configured, skip remote config loading")
		return nil, nil
	}

	// 创建 Nacos 配置客户端
	// 创建 Nacos 配置客户端
	client, err := clients.NewConfigClient( // ✅ 改成 clients.NewConfigClient
		vo.NacosClientParam{
			ClientConfig: &constant.ClientConfig{
				NamespaceId:         nacosConf.Namespace,
				TimeoutMs:           5000,
				NotLoadCacheAtStart: true,
				LogLevel:            "info",
			},
			ServerConfigs: []constant.ServerConfig{
				{
					IpAddr: nacosConf.Host,
					Port:   nacosConf.Port,
				},
			},
		},
	)
	if err != nil {
		return nil, err
	}

	// 拉取配置内容
	content, err := client.GetConfig(vo.ConfigParam{
		DataId: nacosConf.DataId,
		Group:  nacosConf.Group,
	})
	if err != nil {
		return nil, err
	}

	if content == "" {
		return nil, nil
	}

	// 解析 YAML 到 Config
	var remoteConfig config.Config
	if err := yaml.Unmarshal([]byte(content), &remoteConfig); err != nil {
		return nil, err
	}

	return &remoteConfig, nil
}
