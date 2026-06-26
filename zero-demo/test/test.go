// test.go
package main

import (
	"fmt"
	"log"

	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
)

func main() {
	client, err := clients.NewConfigClient(
		vo.NacosClientParam{
			ClientConfig: &constant.ClientConfig{
				NamespaceId: "public",
				TimeoutMs:   5000,
				LogLevel:    "info",
			},
			ServerConfigs: []constant.ServerConfig{
				{
					IpAddr: "localhost",
					Port:   8848,
				},
			},
		},
	)
	if err != nil {
		log.Fatalf("创建 Nacos 客户端失败: %v", err)
	}

	// 测试获取配置
	content, err := client.GetConfig(vo.ConfigParam{
		DataId: "user-rpc.yaml",
		Group:  "DEFAULT_GROUP",
	})
	if err != nil {
		log.Printf("获取配置失败: %v", err)
	}

	fmt.Printf("配置内容: %s\n", content)
}
