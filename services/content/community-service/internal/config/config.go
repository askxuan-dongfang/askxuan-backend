package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	Auth struct {
		AccessSecret  string
		ReviewService string `json:",optional"`
	}
	MySQL struct{ DataSource string }
}
