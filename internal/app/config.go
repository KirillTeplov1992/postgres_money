package app

import (
	"log"
	"postgres_money/pkg/postgres"
	"github.com/BurntSushi/toml"
)

type Config struct{
	BindAddr string`toml:"bind_addr"`
	StoreConfig *postgres.Config`toml:"store"`
}

func NewConfig() *Config{
	var config Config

	config_path := "/home/kirill/go/postgres_money/configs/configs.toml"

	_, err := toml.DecodeFile(config_path, &config)
	if err != nil{
		log.Println("toml не хочет парсится", err)
	}

	return &config
}