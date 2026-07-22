// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"context"
	"encoding/json"

	"comm/api_gateway/user/internal/svc"
	"comm/api_gateway/user/internal/types"
	"comm/service/user/pb/user"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/status"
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

func (l *UserInfoLogic) UserInfo() (resp *types.UserInfoResponse, err error) {
	// todo: add your logic here and delete this line
	userId, err := l.ctx.Value("uid").(json.Number).Int64()

	if err != nil {
		return &types.UserInfoResponse{}, status.Error(401, "未登录，请重新登录")
	}

	user, err := l.svcCtx.UserRpc.UserInfo(l.ctx, &user.UserInfoRequest{
		UserId: userId,
	})

	if err != nil {
		return &types.UserInfoResponse{}, status.Error(400, err.Error())
	}
	return &types.UserInfoResponse{
		ID:   user.UserId,
		Name: user.Username,
	}, nil
}
