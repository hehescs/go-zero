package svc

import (
	"log"

	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"gopkg.in/yaml.v3"

	"zero-demo/user/rpc/internal/config"
	"zero-demo/user/rpc/model"
)

type ServiceContext struct {
	Config    config.Config
	UserModel model.UserModel // 注入 UserModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 从 Nacos 加载远程配置
	remoteConfig, err := loadRemoteConfig(c.NacosConfig)
	if err != nil {
		log.Printf("⚠️ load remote config failed: %v, use local config", err)
	} else if remoteConfig != nil {
		c.Mysql = remoteConfig.Mysql
		log.Printf("✅ load remote config success, dataId: %s", c.NacosConfig.DataId)
	}

	// 初始化 MySQL 连接
	var userModel model.UserModel
	if c.Mysql.DataSource != "" {
		conn := sqlx.NewMysql(c.Mysql.DataSource)
		userModel = model.NewUserModel(conn)
		log.Println("✅ MySQL connection initialized")
	} else {
		log.Println("ℹ️ MySQL not configured, using in-memory storage")
	}

	return &ServiceContext{
		Config:    c,
		UserModel: userModel,
	}
}

func loadRemoteConfig(nacosConf config.NacosConf) (*config.Config, error) {
	if nacosConf.Host == "" || nacosConf.DataId == "" {
		log.Println("ℹ️ Nacos config not configured, skip remote config loading")
		return nil, nil
	}

	client, err := clients.NewConfigClient(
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

	var remoteConfig config.Config
	if err := yaml.Unmarshal([]byte(content), &remoteConfig); err != nil {
		return nil, err
	}

	return &remoteConfig, nil
}
