package logic

import (
	"context"

	"github.com/askxuan/payment-service/internal/model"
	"github.com/askxuan/payment-service/internal/mq"
	"github.com/askxuan/payment-service/internal/svc"
	"github.com/askxuan/payment-service/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

// ==================== 共享 helper ====================

// toTypesPayment 将 model.Payment 转为 types.Payment
func toTypesPayment(p model.Payment) types.Payment {
	return types.Payment{
		Id:         p.Id,
		PaymentNo:  p.PaymentNo,
		OrderType:  p.OrderType,
		OrderNo:    p.OrderNo,
		Amount:     p.Amount,
		Channel:    p.Channel,
		Status:     p.Status,
		TradeNo:    p.TradeNo,
		CreateTime: p.CreateTime,
	}
}

// publishPaymentNotify 发送支付结果 MQ 通知（不阻塞主流程）
func publishPaymentNotify(ctx context.Context, svcCtx *svc.ServiceContext, logger logx.Logger, p model.Payment, action string) {
	if svcCtx.MqProducer == nil {
		return
	}
	if err := svcCtx.MqProducer.Publish(ctx, mq.PaymentNotify{
		PaymentNo: p.PaymentNo,
		UserId:    p.UserId,
		OrderType: p.OrderType,
		OrderNo:   p.OrderNo,
		Amount:    p.Amount,
		Action:    action,
	}); err != nil {
		logger.Errorf("发送支付通知失败，不影响主流程: %v", err)
	}
}
