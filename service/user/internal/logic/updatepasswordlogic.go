package logic

import (
	"context"
	"errors"

	"comm/common/bcryptx"
	"comm/service/user/internal/svc"
	"comm/service/user/model"
	"comm/service/user/pb/user"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/status"
)

type UpdatePasswordLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdatePasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePasswordLogic {
	return &UpdatePasswordLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpdatePasswordLogic) UpdatePassword(in *user.UpdatePasswordReq) (*user.UpdatePasswordResp, error) {
	// todo: add your logic here and delete this line
	// hash, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), bcrypt.DefaultCost)
	hash, err := bcryptx.HashPassword(in.NewPassword)

	if err != nil {
		return nil, status.Error(500, "加密失败")
	}

	err = l.svcCtx.UserModel.UpdatePassword(l.ctx, hash, in.UserId)

	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, status.Error(400, "用户不存在")
		}
		return nil, status.Error(500, "更新密码失败")
	}
	return &user.UpdatePasswordResp{}, nil
}
