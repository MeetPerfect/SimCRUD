package logic

import (
	"context"

	"comm/common/bcryptx"
	"comm/service/user/internal/svc"
	"comm/service/user/pb/user"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/status"
)

type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *LoginLogic) Login(in *user.LoginReq) (*user.LoginResp, error) {
	// todo: add your logic here and delete this line
	u, err := l.svcCtx.UserModel.FindOneByNameAndNotDeleted(l.ctx, in.Username)

	if err != nil {
		return nil, status.Error(400, "账号不存在，请注册")
	}
	err = bcryptx.ValidatePassword(u.Password, in.Password)
	if err != nil {
		return &user.LoginResp{}, status.Error(400, "密码错误")
	}
	// if u.Password != in.Password {
	// 	return &user.LoginResp{}, status.Error(400, "密码错误")
	// }

	return &user.LoginResp{
		UserId:   u.Id,
		Username: u.Name,
	}, nil
}
