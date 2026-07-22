package logic

import (
	"context"

	"comm/service/user/internal/svc"
	"comm/service/user/model"
	"comm/service/user/pb/user"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/status"
)

type RegistryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRegistryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegistryLogic {
	return &RegistryLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RegistryLogic) Registry(in *user.RegistryReq) (*user.RegistryResp, error) {
	// todo: add your logic here and delete this line
	_, err := l.svcCtx.UserModel.FindOneByNameAndNotDeleted(l.ctx, in.Username)

	if err == nil {
		return &user.RegistryResp{}, status.Error(400, "该用户已注册")
	}

	if err == model.ErrNotFound {
		res, err := l.svcCtx.UserModel.Insert(l.ctx,
			&model.User{
				Name:     in.Username,
				Password: in.Password,
			})

		if err != nil {
			return &user.RegistryResp{}, status.Error(400, err.Error())
		}

		id, err := res.LastInsertId()
		if err != nil {
			return &user.RegistryResp{}, status.Error(400, err.Error())
		}

		return &user.RegistryResp{
			UserId:   id,
			Username: in.Username,
		}, nil

	}
	return &user.RegistryResp{}, status.Error(500, err.Error())
}
