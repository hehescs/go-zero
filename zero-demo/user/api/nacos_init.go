package main

import (
	"log"

	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"

	"zero-demo/nacosresolver"
)

// initNacosResolver 初始化并注册 Nacos resolver
func initNacosResolver(nacosHost string, nacosPort uint64, username, password string) error {
	// 创建 Nacos 客户端
	client, err := clients.NewNamingClient(
		vo.NacosClientParam{
			ClientConfig: &constant.ClientConfig{
				NamespaceId:         "public",
				TimeoutMs:           5000,
				NotLoadCacheAtStart: true,
				LogLevel:            "info",
				Username:            username,
				Password:            password,
			},
			ServerConfigs: []constant.ServerConfig{
				{
					IpAddr: nacosHost,
					Port:   nacosPort,
				},
			},
		},
	)

	if err != nil {
		return err
	}

	// 注册 Nacos resolver
	nacosresolver.Register(client)

	log.Println("✅ Nacos resolver registered successfully")
	return nil
}