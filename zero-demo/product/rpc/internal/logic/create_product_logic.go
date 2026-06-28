package logic

import (
	"context"
	"time"

	"zero-demo/product/rpc/internal/svc"
	"zero-demo/product/rpc/model"
	"zero-demo/product/rpc/productrpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateProductLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateProductLogic {
	return &CreateProductLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreateProductLogic) CreateProduct(in *productrpc.CreateProductReq) (*productrpc.CreateProductResp, error) {
	// 创建商品记录
	product := &model.Product{
		Name:      in.Name,
		Price:     in.Price,
		Stock:     int64(in.Stock),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 插入数据库
	result, err := l.svcCtx.ProductModel.Insert(l.ctx, product)
	if err != nil {
		l.Errorf("创建商品失败: %v", err)
		return nil, err
	}

	// 获取插入的ID
	productId, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &productrpc.CreateProductResp{
		ProductId: productId,
	}, nil
}