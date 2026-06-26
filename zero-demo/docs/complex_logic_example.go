package logic

import (
	"context"
	"errors"

	"zero-demo/user/rpc/internal/svc"
	"zero-demo/user/rpc/userrpc"

	"github.com/zeromicro/go-zero/core/logx"
)

// 示例：复杂业务逻辑封装在 RPC
type RegisterUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRegisterUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterUserLogic {
	return &RegisterUserLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RegisterUserLogic) RegisterUser(in *userrpc.RegisterUserReq) (*userrpc.RegisterUserResp, error) {
	// ========== 这里封装了复杂业务逻辑 ==========
	// 1. 检查用户名是否已存在
	existingUser, err := l.svcCtx.UserModel.FindOneByUsername(l.ctx, in.Username)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, errors.New("用户名已存在")
	}

	// 2. 检查邮箱是否已存在（假设有 FindOneByEmail 方法）
	// ...

	// 3. 密码加密（复杂的加密逻辑）
	// hashedPassword := hashPassword(in.Password)

	// 4. 创建用户记录
	// ...

	// 5. 发送欢迎邮件（调用邮件服务）
	// l.svcCtx.EmailService.SendWelcomeEmail(in.Email)

	// 6. 记录用户注册日志（调用日志服务）
	// l.svcCtx.LogService.RecordRegistration(userId)

	// 7. 初始化用户积分（调用积分服务）
	// l.svcCtx.PointService.InitUserPoints(userId)

	// ========== 所有这些逻辑都封装在 RPC 中 ==========

	return &userrpc.RegisterUserResp{
		UserId: 1,
	}, nil
}