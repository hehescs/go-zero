// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"context"

	"zero-demo/product/api/internal/svc"
	"zero-demo/product/api/internal/types"
	"zero-demo/product/rpc/product_rpc_client"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateProductLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateProductLogic {
	return &CreateProductLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateProductLogic) CreateProduct(req *types.CreateProductReq) (resp *types.CreateProductResp, err error) {
	// 调用 product.rpc 创建商品
	result, err := l.svcCtx.ProductRpc.CreateProduct(l.ctx, &product_rpc_client.CreateProductReq{
		Name:  req.Name,
		Price: req.Price,
		Stock: int32(req.Stock),
	})

	if err != nil {
		l.Errorf("调用 ProductRpc.CreateProduct 失败: %v", err)
		return nil, err
	}

	return &types.CreateProductResp{
		ProductId: result.ProductId,
	}, nil
}