package svc

import (
	"log"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/zrpc"

	"zero-demo/product/rpc/internal/config"
	"zero-demo/product/rpc/model"
	"zero-demo/user/rpc/userrpc"
)

type ServiceContext struct {
	Config       config.Config
	ProductModel model.ProductModel
	UserRpc      userrpc.UserRpcClient // 注入 UserRpc 客户端
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 初始化 MySQL 连接
	conn := sqlx.NewMysql(c.Mysql.DataSource)
	productModel := model.NewProductModel(conn)
	log.Println("✅ Product MySQL connection initialized")

	// 创建 UserRpc 客户端（通过 Etcd 服务发现）
	userRpcClient := zrpc.MustNewClient(c.UserRpc)
	log.Println("✅ UserRpc client initialized")

	return &ServiceContext{
		Config:       c,
		ProductModel: productModel,
		UserRpc:      userrpc.NewUserRpcClient(userRpcClient.Conn()),
	}
}