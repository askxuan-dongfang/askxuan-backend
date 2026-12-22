package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/askxuan/common"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"os"
	"os/signal"
	"syscall"

	"github.com/askxuan/diy-service/internal/config"
	"github.com/askxuan/diy-service/internal/handler"
	"github.com/askxuan/diy-service/internal/model"
	"github.com/askxuan/diy-service/internal/mq"
	"github.com/askxuan/diy-service/internal/svc"
	"github.com/askxuan/diy-service/rpc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/diy.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	if err := common.ValidateJWTSecret(c.AuthSecret); err != nil {
		panic(err)
	}

	logEnabled := c.Middlewares.Log
	c.Middlewares.Log = false
	server := rest.MustNewServer(c.RestConf)
	if logEnabled {
		server.Use(handler.SafeModelingLog(c.Verbose))
	}
	defer server.Stop()

	svcCtx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, svcCtx)

	// 启动 gRPC server（供 master-service / temple-service 通过 zrpc 调用查询 blessing_task）
	rpcServer := rpc.MustStartDiyRpcServer(c, svcCtx)
	defer rpcServer.Stop()

	// 启动 RabbitMQ 消费者
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	startConsumer(ctx, svcCtx)
	model.StartCreatorRewards(ctx, svcCtx.DB)
	svcCtx.Modeling.Start(ctx)
	mq.StartOutbox(ctx, svcCtx.DB, svcCtx.MqProducer)

	// 优雅退出
	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
		<-ch
		cancel()
	}()

	fmt.Printf("启动 diy-service，监听 %s:%d\n", c.Host, c.Port)
	server.Start()
}

// startConsumer 启动 3 个 MQ 消费者：
//  1. blessing.complete — master-service 加持完成回传，更新 blessing_task + diy_order 状态
//  2. payment.notify    — payment-service 支付成功，更新独立支付状态并生成作者待结算记录
//  3. logistics.sync    — logistics-service 签收回传，diy_order shipped → completed
func startConsumer(ctx context.Context, svcCtx *svc.ServiceContext) {
	if svcCtx.Consumer == nil {
		return
	}
	bindings := []mq.Binding{
		{
			Exchange: mq.ExchangeBlessingEvents,
			Queue:    mq.QueueDiyBlessingComplete,
			Handler:  handleBlessingComplete(ctx, svcCtx),
		},
		{
			Exchange: mq.ExchangePaymentEvents,
			Queue:    mq.QueueDiyPaymentNotify,
			Handler:  handlePaymentNotify(ctx, svcCtx),
		},
		{
			Exchange: mq.ExchangeLogisticsEvents,
			Queue:    mq.QueueDiyLogisticsSync,
			Handler:  handleLogisticsSync(ctx, svcCtx),
		},
	}
	svcCtx.Consumer.Start(ctx, bindings)
	logx.Info("diy-service 已启动 3 个 MQ 消费者（blessing.complete / payment.notify / logistics.sync）")
}

// handleBlessingComplete 加持完成回传 → 更新 blessing_task 为 completed + diy_order 为 awaiting_shipment
func handleBlessingComplete(ctx context.Context, svcCtx *svc.ServiceContext) func([]byte) error {
	return func(body []byte) error {
		evt, ok := mq.ParseBlessingComplete(body)
		if !ok {
			return nil
		}
		if evt.Status != "completed" {
			return nil
		}
		logx.Infof("收到加持完成回传: taskNo=%s diyOrderId=%s", evt.TaskNo, evt.DiyOrderId)

		task, err := svcCtx.BlessingTaskModel.FindByDiyOrderNo(ctx, evt.DiyOrderId)
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if task.TaskNo != evt.TaskNo || task.MasterCode != evt.MasterCode || task.TempleCode != evt.TempleCode || task.Status != model.BlessingTaskStatusCompleted || len(task.CertificateUrls) == 0 {
			return nil
		}

		// 2. 更新 diy_order 状态：awaiting_blessing → blessing_in_progress → blessing_completed → awaiting_shipment
		order, err := svcCtx.DiyOrderModel.FindByOrderNo(ctx, evt.DiyOrderId)
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if model.CanDiyTransit(order.Status, model.DiyStatusBlessingInProgress) {
			order, err = svcCtx.DiyOrderModel.UpdateStatusIfCurrent(ctx, order.Id, order.Status, model.DiyStatusBlessingInProgress)
			if err != nil {
				return err
			}
		}
		if model.CanDiyTransit(order.Status, model.DiyStatusBlessingCompleted) {
			order, err = svcCtx.DiyOrderModel.UpdateStatusIfCurrent(ctx, order.Id, order.Status, model.DiyStatusBlessingCompleted)
			if err != nil {
				return err
			}
		}
		if model.CanDiyTransit(order.Status, model.DiyStatusAwaitingShipment) {
			_, err = svcCtx.DiyOrderModel.UpdateStatusIfCurrent(ctx, order.Id, order.Status, model.DiyStatusAwaitingShipment)
			if err != nil {
				return err
			}
		}
		return nil
	}
}

// handlePaymentNotify 支付成功后更新支付状态并生成设计作者待结算记录。
func handlePaymentNotify(ctx context.Context, svcCtx *svc.ServiceContext) func([]byte) error {
	return func(body []byte) error {
		evt, ok := mq.ParsePaymentNotify(body)
		if !ok {
			return nil
		}
		if evt.OrderType == "diy_order" && evt.Action == "refunded" {
			return svcCtx.DB.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
				if _, err := tx.ExecCtx(ctx, `UPDATE diy_order SET payment_status='refunded',update_time=NOW() WHERE order_no=? AND status='cancelled'`, evt.OrderNo); err != nil {
					return err
				}
				_, err := tx.ExecCtx(ctx, `UPDATE diy_creator_earning SET status='cancelled' WHERE order_no=? AND status='pending'`, evt.OrderNo)
				return err
			})
		}
		if evt.Action != "success" || evt.OrderType != "diy_order" {
			return nil
		}
		logx.Infof("收到支付成功通知: orderNo=%s orderType=%s", evt.OrderNo, evt.OrderType)

		if err := svcCtx.CreatorEarningModel.RecordPaymentSuccess(ctx, evt.OrderNo, evt.PaymentNo); err != nil {
			return err
		}
		if evt.Channel == "mock" {
			approved, err := model.AutoReviewMockOrder(ctx, svcCtx.DB, evt.OrderNo, evt.PaymentNo)
			if err != nil {
				// Payment handling is complete. A review outage must not replay it.
				logx.Errorf("模拟手串自动审核不可用，保留人工核对 orderNo=%s: %v", evt.OrderNo, err)
			} else if approved {
				logx.Infof("模拟手串自动审核通过 orderNo=%s", evt.OrderNo)
			}
		}
		return nil
	}
}

// handleLogisticsSync 物流签收 → diy_order shipped → completed
func handleLogisticsSync(ctx context.Context, svcCtx *svc.ServiceContext) func([]byte) error {
	return func(body []byte) error {
		evt, ok := mq.ParseLogisticsSync(body)
		if !ok {
			return nil
		}
		if evt.Status != "signed" || evt.OrderType != "diy_order" {
			return nil
		}
		logx.Infof("收到物流签收通知: orderId=%s orderType=%s", evt.OrderId, evt.OrderType)

		order, err := svcCtx.DiyOrderModel.FindByOrderNo(ctx, evt.OrderId)
		if err != nil {
			return nil
		}
		if model.CanDiyTransit(order.Status, model.DiyStatusCompleted) {
			_, _ = svcCtx.DiyOrderModel.UpdateStatus(ctx, order.Id, model.DiyStatusCompleted)
		}
		return nil
	}
}
