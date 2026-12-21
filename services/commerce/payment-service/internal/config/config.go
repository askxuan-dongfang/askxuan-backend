package config

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

// RabbitMQConf RabbitMQ 连接配置
type RabbitMQConf struct {
	Host     string
	Port     int
	User     string
	Password string
	VHost    string
}

// Credentials are mounted files. Only approved, self-operated items can use Checkout.
type StripeConfig struct {
	Enabled               bool     `json:",default=false"`
	Live                  bool     `json:",default=false"`
	APIKeyFile            string   `json:",optional"`
	WebhookSecretFile     string   `json:",optional"`
	ReturnOrigin          string   `json:",optional"`
	ProductIDs            []int64  `json:",optional"`
	GardenSKUs            []string `json:",optional"`
	GardenAdaptivePricing bool     `json:",default=false"`
	MaterialIDs           []int64  `json:",optional"`
}

// Config payment 服务配置
type Config struct {
	rest.RestConf
	AppEnv        string       `json:",default=development"`
	Provider      string       `json:",default=mock"`
	GrowthEnabled bool         `json:",default=false"`
	Stripe        StripeConfig `json:",optional"`
	PaymentRpc    zrpc.RpcServerConf
	OrderRpc      zrpc.RpcClientConf
	DataSource    string // MySQL 数据源
	Redis         redis.RedisConf
	RabbitMQ      RabbitMQConf
	Auth          struct {
		AccessSecret string
		AccessExpire int64
	}
}
