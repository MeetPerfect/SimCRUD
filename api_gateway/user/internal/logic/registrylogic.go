// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"context"

	"comm/api_gateway/user/internal/svc"
	"comm/api_gateway/user/internal/types"
	"comm/service/user/pb/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegistryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegistryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegistryLogic {
	return &RegistryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegistryLogic) Registry(req *types.RegisterRequest) (resp *types.RegistryResponse, err error) {
	// todo: add your logic here and delete this line
	res, err := l.svcCtx.UserRpc.Registry(l.ctx, &user.RegistryReq{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		return &types.RegistryResponse{}, err
	}

	return &types.RegistryResponse{
		ID:       res.UserId,
		Username: res.Username,
	}, err
}
