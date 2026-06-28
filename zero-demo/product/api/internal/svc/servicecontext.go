// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package svc

import (
	"log"

	"github.com/zeromicro/go-zero/zrpc"

	"zero-demo/product/api/internal/config"
	"zero-demo/product/rpc/product_rpc_client"
)

type ServiceContext struct {
	Config     config.Config
	ProductRpc product_rpc_client.ProductRpc // 注入 ProductRpc 客户端
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 创建 ProductRpc 客户端（通过 Etcd 服务发现）
	productRpcClient := zrpc.MustNewClient(c.ProductRpc)
	log.Println("✅ ProductRpc client initialized")

	return &ServiceContext{
		Config:     c,
		ProductRpc: product_rpc_client.NewProductRpc(productRpcClient),
	}
}