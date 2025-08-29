package config

import (
	"fmt"
	"foo/validate/util"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	SchemaDir string `env:"SchemaDir"`
}

var c Config
var instance *Config

func GetConfig() *Config {
	if instance == nil {
		err := env.Parse(&c)
		util.Handle_err(err)
		util.Printf("Config:", c)
		fmt.Printf("%+v", c)
		instance = &c
	}
	return instance
}
