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

	// ✅ 用 `json:",optional"` 标记为可选
	// 并且字段名改成 NacosConfig，避免和 RpcServerConf 内部的 Nacos 冲突
	NacosConfig NacosConf `json:",optional"`
}

type NacosConf struct {
	Host      string `json:"host"`
	Port      uint64 `json:"port"`
	Namespace string `json:"namespace"`
	Group     string `json:"group"`
	DataId    string `json:"dataId"`
}
