package config

import (
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	zrpc.RpcServerConf

	// MySQL 配置
	Mysql struct {
		DataSource string `json:"dataSource"`
	} `json:",optional"`

	// Nacos 服务注册配置
	Nacos NacosConf `json:",optional"`

	// Nacos 配置中心（用于拉取远程配置）
	NacosConfig NacosConf `json:",optional"`
}

type NacosConf struct {
	Host      string `json:"host"`
	Port      uint64 `json:"port"`
	Namespace string `json:"namespace"`
	Group     string `json:"group"`
	User      string `json:"user,optional"`
	Password  string `json:"password,optional"`
	DataId    string `json:"dataId,optional"`
}
