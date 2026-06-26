package logic

import (
	"context"
	"time"

	"zero-demo/user/rpc/internal/svc"
	"zero-demo/user/rpc/model"
	"zero-demo/user/rpc/userrpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateUserLogic {
	return &CreateUserLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 模拟内存存储（当 MySQL 未配置时使用）
var userStore = make(map[int64]*userrpc.GetUserInfoResp)
var userIdGen int64 = 1000

func (l *CreateUserLogic) CreateUser(in *userrpc.CreateUserReq) (*userrpc.CreateUserResp, error) {
	// 优先使用 MySQL
	if l.svcCtx.UserModel != nil {
		user := &model.User{
			Username:  in.Username,
			Password:  in.Password,
			Email:     in.Email,
			CreatedAt: time.Now(),
		}

		result, err := l.svcCtx.UserModel.Insert(l.ctx, user)
		if err != nil {
			l.Errorf("创建用户失败: %v", err)
			return nil, err
		}

		userId, err := result.LastInsertId()
		if err != nil {
			return nil, err
		}

		l.Infof("用户创建成功（MySQL）: userId=%d, username=%s", userId, in.Username)

		return &userrpc.CreateUserResp{
			UserId: userId,
		}, nil
	}

	// 回退到内存存储
	userIdGen++
	user := &userrpc.GetUserInfoResp{
		UserId:    userIdGen,
		Username:  in.Username,
		Email:     in.Email,
		CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}
	userStore[userIdGen] = user

	l.Infof("用户创建成功（内存）: userId=%d, username=%s", userIdGen, in.Username)

	return &userrpc.CreateUserResp{
		UserId: userIdGen,
	}, nil
}