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

type UpdatePasswordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdatePasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePasswordLogic {
	return &UpdatePasswordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdatePasswordLogic) UpdatePassword(req *types.UpdatePasswordRequest) (resp *types.UpdatePasswordResponse, err error) {
	// todo: add your logic here and delete this line
	// 参数校验
	if req.NewPassword == "" {
		return nil, status.Error(400, "新密码不能为空")
	}
	// 安全获取uid，防止panic
	// uidVal := l.ctx.Value("uid")
	// if uidVal == nil {
	// 	return nil, status.Error(401, "未登录，请重新登录")
	// }
	// 上下文获取登录用户Id
	userId, err := l.ctx.Value("uid").(json.Number).Int64()
	if err != nil {
		return nil, status.Error(401, "未登录，请重新登录")
	}
	_, err = l.svcCtx.UserRpc.UpdatePassword(l.ctx, &user.UpdatePasswordReq{
		UserId:      userId,
		NewPassword: req.NewPassword,
	})
	if err != nil {
		// 解析grpc业务错误
		st, ok := status.FromError(err)
		if ok {
			return nil, status.Error(st.Code(), st.Message())
		}
		// 未知内部异常
		logx.Error("调用修改密码rpc失败", logx.Field("err", err))
		return nil, status.Error(500, "修改密码失败，请稍后重试")
	}
	return &types.UpdatePasswordResponse{
		Success: true,
		Msg:     "密码修改成功",
	}, nil
}
