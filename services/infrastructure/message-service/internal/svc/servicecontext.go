package svc

import (
	"context"

	"github.com/askxuan/message-service/internal/config"
	"github.com/askxuan/message-service/internal/model"
	"github.com/askxuan/message-service/internal/mq"
	"github.com/askxuan/message-service/internal/webnotify"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// ServiceContext message 服务依赖容器
type ServiceContext struct {
	Config            config.Config
	DB                sqlx.SqlConn
	Redis             *redis.Redis
	Consumer          *mq.Consumer
	MessageModel      model.MessageModel
	TemplateModel     model.TemplateModel
	PushLogModel      model.PushLogModel
	DeviceTokenModel  model.DeviceTokenModel
	AnnouncementModel model.AnnouncementModel
	WebPush           *webnotify.Service
}

func NewServiceContext(c config.Config) *ServiceContext {
	db := sqlx.NewMysql(c.MySQL.DataSource)
	webPush, err := webnotify.FromEnv(db)
	if err != nil {
		logx.Errorf("部分系统通知渠道未启用: %v", err)
	}
	rds := redis.MustNewRedis(c.Redis)
	consumer := mq.NewConsumer(
		c.RabbitMQ.Host, c.RabbitMQ.Port,
		c.RabbitMQ.User, c.RabbitMQ.Password, c.RabbitMQ.VHost,
		rds,
	)
	return &ServiceContext{
		Config:            c,
		DB:                db,
		Redis:             rds,
		Consumer:          consumer,
		MessageModel:      model.NewMessageModel(db),
		TemplateModel:     model.NewTemplateModel(db),
		PushLogModel:      model.NewPushLogModel(db),
		DeviceTokenModel:  model.NewDeviceTokenModel(db),
		AnnouncementModel: model.NewAnnouncementModel(db),
		WebPush:           webPush,
	}
}

func (s *ServiceContext) StoreMessage(ctx context.Context, message *model.Message) error {
	if s.WebPush == nil {
		_, err := s.MessageModel.Insert(ctx, message)
		return err
	}
	return s.DB.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		return s.InsertMessage(ctx, tx, message)
	})
}

func (s *ServiceContext) InsertMessage(ctx context.Context, tx sqlx.Session, message *model.Message) error {
	id, err := model.NewMessageModel(sqlx.NewSqlConnFromSession(tx)).Insert(ctx, message)
	if err != nil {
		return err
	}
	return s.WebPush.QueueMessage(ctx, tx, message.UserId, id)
}
