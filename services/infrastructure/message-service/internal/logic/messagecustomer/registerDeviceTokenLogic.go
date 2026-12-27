// Code scaffolded by goctl. Safe to edit.

package messagecustomer

import (
	"context"
	"encoding/hex"
	"strings"

	"github.com/askxuan/common"
	"github.com/askxuan/message-service/internal/middleware"
	"github.com/askxuan/message-service/internal/model"
	"github.com/askxuan/message-service/internal/svc"
	"github.com/askxuan/message-service/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterDeviceTokenLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegisterDeviceTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterDeviceTokenLogic {
	return &RegisterDeviceTokenLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *RegisterDeviceTokenLogic) RegisterDeviceToken(req *types.DeviceTokenRegisterReq) (*types.DeviceTokenResp, error) {
	owner, err := middleware.NotificationOwner(l.ctx)
	if err != nil {
		return nil, err
	}
	bundle := "com.dongfang.customer"
	if owner.Audience == "master" {
		bundle = "com.askxuan.master"
	}
	token := strings.ToLower(strings.TrimSpace(req.DeviceToken))
	decoded, err := hex.DecodeString(token)
	if err != nil || len(decoded) < 16 || len(decoded) > 127 {
		return nil, common.NewBizError(40032, "需要真实 APNs 设备令牌")
	}
	if req.ClientType != "" && req.ClientType != owner.Audience {
		return nil, common.ErrForbidden
	}
	if req.BundleId != bundle {
		return nil, common.ErrForbidden
	}
	environment := req.Environment
	if environment == "" {
		environment = "production"
	}
	if environment != "production" && environment != "sandbox" {
		return nil, common.ErrParamInvalid
	}
	platform := "ios"

	id, err := l.svcCtx.DeviceTokenModel.Upsert(l.ctx, &model.DeviceToken{
		UserId:       owner.UserID,
		ChatIdentity: owner.Device,
		Environment:  environment,
		ClientType:   owner.Audience,
		Platform:     platform,
		DeviceToken:  token,
		BundleId:     req.BundleId,
		AppVersion:   req.AppVersion,
	})
	if err != nil {
		l.Error("注册设备通知失败")
		return nil, common.ErrSystem
	}
	return &types.DeviceTokenResp{Id: id, Status: "active"}, nil
}
