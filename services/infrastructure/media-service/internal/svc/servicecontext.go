package svc

import (
	"github.com/askxuan/common"
	"os"
	"strconv"

	"github.com/askxuan/media-service/internal/config"
	"github.com/askxuan/media-service/internal/model"
	"github.com/askxuan/media-service/internal/provider"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config        config.Config
	DB            sqlx.SqlConn
	MediaModel    model.MediaModel
	LiveRoomModel model.LiveRoomModel
	MediaProvider provider.MediaProvider
	LiveProvider  provider.LiveProvider
	LiveEnabled   bool
	CallbackToken string
}

func NewServiceContext(c config.Config) *ServiceContext {
	c = c.Runtime()
	if err := common.ValidateJWTSecret(c.Auth.AccessSecret); err != nil {
		panic(err)
	}
	if value := os.Getenv("LIVE_ENABLED"); value != "" {
		if enabled, err := strconv.ParseBool(value); err == nil {
			c.Live.Enabled = enabled
		}
	}
	if value := os.Getenv("LIVE_PROVIDER"); value != "" {
		c.Live.Provider = value
	}
	if value := os.Getenv("MEDIA_CALLBACK_TOKEN"); value != "" {
		c.Media.CallbackToken = value
	}
	if c.Media.CallbackToken != "" && len(c.Media.CallbackToken) < 32 {
		panic("media callback token must be empty (disabled) or at least 32 bytes")
	}
	mediaProvider, err := provider.NewMinIOProvider(c.MinIO)
	if err != nil {
		panic(err)
	}
	db := sqlx.NewMysql(c.MySQL.DataSource)
	return &ServiceContext{
		Config: c, DB: db,
		MediaModel: model.NewMediaModel(db), LiveRoomModel: model.NewLiveRoomModel(db),
		MediaProvider: mediaProvider,
		LiveProvider:  provider.DisabledLiveProvider{ProviderName: c.Live.Provider},
		LiveEnabled:   c.Live.Enabled, CallbackToken: c.Media.CallbackToken,
	}
}
