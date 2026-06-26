package logic

import (
	"context"

	"zero-demo/user/api/internal/svc"
	"zero-demo/user/api/internal/types"
	"zero-demo/user/rpc/userrpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserInfoLogic {
	return &UserInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserInfoLogic) UserInfo(req *int64) (*types.UserInfoResp, error) {
	// 调用 User RPC 获取用户信息
	resp, err := l.svcCtx.UserRpc.GetUserInfo(l.ctx, &userrpc.GetUserInfoReq{
		UserId: *req,
	})
	if err != nil {
		return nil, err
	}

	return &types.UserInfoResp{
		UserId:    resp.UserId,
		Username:  resp.Username,
		Email:     resp.Email,
		CreatedAt: resp.CreatedAt,
	}, nil
}
