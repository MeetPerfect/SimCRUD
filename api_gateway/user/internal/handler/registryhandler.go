// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package handler

import (
	"net/http"

	"comm/api_gateway/user/internal/logic"
	"comm/api_gateway/user/internal/svc"
	"comm/api_gateway/user/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func RegistryHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RegisterRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewRegistryLogic(r.Context(), svcCtx)
		resp, err := l.Registry(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
