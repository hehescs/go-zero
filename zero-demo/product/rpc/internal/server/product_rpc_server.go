package server

import (
	"context"

	"zero-demo/product/rpc/internal/logic"
	"zero-demo/product/rpc/internal/svc"
	"zero-demo/product/rpc/productrpc"
)

type ProductRpcServer struct {
	svcCtx                                  *svc.ServiceContext
	productrpc.UnimplementedProductRpcServer // 必须嵌入
}

func NewProductRpcServer(svcCtx *svc.ServiceContext) *ProductRpcServer {
	return &ProductRpcServer{
		svcCtx: svcCtx,
	}
}

// CreateProduct 创建商品
func (s *ProductRpcServer) CreateProduct(ctx context.Context, in *productrpc.CreateProductReq) (*productrpc.CreateProductResp, error) {
	l := logic.NewCreateProductLogic(ctx, s.svcCtx)
	return l.CreateProduct(in)
}

// GetProductInfo 查询商品信息
func (s *ProductRpcServer) GetProductInfo(ctx context.Context, in *productrpc.GetProductInfoReq) (*productrpc.GetProductInfoResp, error) {
	l := logic.NewGetProductInfoLogic(ctx, s.svcCtx)
	return l.GetProductInfo(in)
}