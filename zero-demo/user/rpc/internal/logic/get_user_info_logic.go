package logic

import (
	"context"
	"errors"
	"time"

	"zero-demo/user/rpc/internal/svc"
	"zero-demo/user/rpc/userrpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserInfoLogic {
	return &GetUserInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// calculateMemberLevel 根据注册时间计算会员等级
func calculateMemberLevel(createdAt time.Time) int32 {
	daysSinceRegistration := time.Since(createdAt).Hours() / 24

	if daysSinceRegistration > 90 {
		return 2 // 金牌会员
	} else if daysSinceRegistration > 30 {
		return 1 // 银牌会员
	} else {
		return 0 // 普通会员
	}
}

func (l *GetUserInfoLogic) GetUserInfo(in *userrpc.GetUserInfoReq) (*userrpc.GetUserInfoResp, error) {
	// 优先使用 MySQL
	if l.svcCtx.UserModel != nil {
		user, err := l.svcCtx.UserModel.FindOne(l.ctx, in.UserId)
		if err != nil {
			l.Errorf("查询用户失败: %v", err)
			return nil, err
		}

		if user == nil {
			return nil, errors.New("用户不存在")
		}

		// 计算会员等级（根据注册时间）
		memberLevel := calculateMemberLevel(user.CreatedAt)

		return &userrpc.GetUserInfoResp{
			UserId:      user.Id,
			Username:    user.Username,
			Email:       user.Email,
			CreatedAt:   user.CreatedAt.Format("2006-01-02 15:04:05"),
			MemberLevel: memberLevel, // 新增：返回会员等级
		}, nil
	}

	// 回退到内存存储
	user, ok := userStore[in.UserId]
	if !ok {
		return nil, errors.New("用户不存在")
	}
	return user, nil
}

// 内存存储（用于测试）
var userStore = map[int64]*userrpc.GetUserInfoResp{
	1: {
		UserId:      1,
		Username:    "testuser",
		Email:       "test@example.com",
		CreatedAt:   "2025-01-01 00:00:00",
		MemberLevel: 0,
	},
}