package logic

import (
	"context"

	"comm/service/user/internal/svc"
	"comm/service/user/pb/user"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/status"
)

type UserInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserInfoLogic {
	return &UserInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UserInfoLogic) UserInfo(in *user.UserInfoRequest) (*user.UserInfoResponse, error) {
	// todo: add your logic here and delete this line
	u, err := l.svcCtx.UserModel.FindById(l.ctx, in.UserId)

	if err != nil {
		return &user.UserInfoResponse{}, status.Error(400, "用户不存在")
	}

	return &user.UserInfoResponse{
		UserId:   u.Id,
		Username: u.Name,
	}, nil
}
