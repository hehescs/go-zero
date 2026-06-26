package logic

import (
	"context"

	"zero-demo/user/api/internal/svc"
	"zero-demo/user/api/internal/types"
	"zero-demo/user/rpc/userrpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegisterLogic) Register(req *types.RegisterReq) (*types.RegisterResp, error) {
	// 1. 调用 User RPC 创建用户
	createResp, err := l.svcCtx.UserRpc.CreateUser(l.ctx, &userrpc.CreateUserReq{
		Username: req.Username,
		Password: req.Password,
		Email:    req.Email,
	})
	if err != nil {
		return nil, err
	}

	// 2. 返回结果（简化：直接用 userId 当 token）
	return &types.RegisterResp{
		UserId: createResp.UserId,
		Token:  "fake-token-" + string(rune(createResp.UserId)),
	}, nil
}
