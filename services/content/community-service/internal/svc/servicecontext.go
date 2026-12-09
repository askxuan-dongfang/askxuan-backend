package svc

import (
	"github.com/askxuan/common"
	"github.com/askxuan/community-service/internal/config"
	"github.com/askxuan/community-service/internal/model"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config config.Config
	DB     sqlx.SqlConn
	Model  model.CommunityModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	if err := common.ValidateJWTSecret(c.Auth.AccessSecret); err != nil {
		panic(err)
	}
	db := sqlx.NewMysql(c.MySQL.DataSource)
	return &ServiceContext{Config: c, DB: db, Model: model.NewCommunityModel(db)}
}
