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

type GetProductInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetProductInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProductInfoLogic {
	return &GetProductInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetProductInfoLogic) GetProductInfo(req *types.GetProductInfoReq) (resp *types.GetProductInfoResp, err error) {
	// 调用 product.rpc 查询商品信息
	result, err := l.svcCtx.ProductRpc.GetProductInfo(l.ctx, &product_rpc_client.GetProductInfoReq{
		ProductId: req.ProductId,
		UserId:    req.UserId,
	})

	if err != nil {
		l.Errorf("调用 ProductRpc.GetProductInfo 失败: %v", err)
		return nil, err
	}

	return &types.GetProductInfoResp{
		ProductId:     result.ProductId,
		Name:          result.Name,
		OriginalPrice: result.OriginalPrice,
		MemberLevel:   int(result.MemberLevel),
		Discount:      result.Discount,
		FinalPrice:    result.FinalPrice,
		Stock:         int(result.Stock),
	}, nil
}