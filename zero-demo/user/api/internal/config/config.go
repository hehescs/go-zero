package config

import (
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf

	// RPC 客户端配置
	UserRpcConf zrpc.RpcClientConf `json:",optional"`

	// Nacos 配置中心（用于拉取远程配置）
	NacosConfig NacosConf `json:",optional"`

	// ✅ 改成 AppLog，避免和 go-zero 的 Log 冲突
	AppLog struct {
		Mode  string `json:"mode"`
		Level string `json:"level"`
	} `json:",optional"`

	// 或者直接删除 Log 字段，因为 rest.RestConf 里已经有 Log 了
	// 如果不需要自定义日志配置，直接删除下面这些
	Mysql struct {
		DataSource string `json:"dataSource"`
	} `json:",optional"`

	Redis struct {
		Host string `json:"host"`
		Pass string `json:"pass"`
		Type string `json:"type"`
	} `json:",optional"`
}

type NacosConf struct {
	Host      string `json:"host"`
	Port      uint64 `json:"port"`
	Namespace string `json:"namespace"`
	Group     string `json:"group"`
	DataId    string `json:"dataId"`
}
