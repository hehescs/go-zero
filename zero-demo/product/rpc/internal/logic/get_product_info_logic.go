package logic

import (
	"context"
	"errors"

	"zero-demo/product/rpc/internal/svc"
	"zero-demo/product/rpc/productrpc"
	"zero-demo/user/rpc/userrpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetProductInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetProductInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProductInfoLogic {
	return &GetProductInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 会员等级常量定义
const (
	MemberLevelNormal  = 0 // 普通会员
	MemberLevelSilver  = 1 // 银牌会员
	MemberLevelGold    = 2 // 金牌会员
)

// calculateDiscount 根据会员等级计算折扣比例
func calculateDiscount(memberLevel int32) float64 {
	switch memberLevel {
	case MemberLevelGold:
		return 0.90 // 金牌：10% 折扣（打九折）
	case MemberLevelSilver:
		return 0.95 // 银牌：5% 折扣（打九五折）
	default:
		return 1.00 // 普通：无折扣
	}
}

func (l *GetProductInfoLogic) GetProductInfo(in *productrpc.GetProductInfoReq) (*productrpc.GetProductInfoResp, error) {
	// 1. 查询商品信息
	product, err := l.svcCtx.ProductModel.FindOne(l.ctx, in.ProductId)
	if err != nil {
		l.Errorf("查询商品失败: %v", err)
		return nil, errors.New("商品不存在")
	}

	if product == nil {
		return nil, errors.New("商品不存在")
	}

	// 2. 调用 user.rpc 获取用户信息（核心：微服务调用）
	userInfo, err := l.svcCtx.UserRpc.GetUserInfo(l.ctx, &userrpc.GetUserInfoReq{
		UserId: in.UserId,
	})

	// 3. 错误处理：调用失败时降级为普通会员价格
	var memberLevel int32 = MemberLevelNormal
	var discount float64 = 1.00

	if err != nil {
		// 用户查询失败，降级处理：使用普通会员价格
		l.Errorf("调用 UserRpc 失败: %v，使用普通会员价格", err)
		memberLevel = MemberLevelNormal
		discount = 1.00
	} else {
		// 成功获取用户信息，计算折扣
		memberLevel = userInfo.MemberLevel
		discount = calculateDiscount(memberLevel)
	}

	// 4. 计算最终价格
	finalPrice := product.Price * discount

	// 5. 返回结果
	return &productrpc.GetProductInfoResp{
		ProductId:     product.Id,
		Name:          product.Name,
		OriginalPrice: product.Price,
		MemberLevel:   memberLevel,
		Discount:      discount,
		FinalPrice:    finalPrice,
		Stock:         int32(product.Stock),
	}, nil
}