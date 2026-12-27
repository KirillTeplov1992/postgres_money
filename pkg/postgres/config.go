package postgres

import (
	"log"

	"github.com/BurntSushi/toml"
)

type Config struct{
	User string`toml:"user"`
	Password string`toml:"password"`
	LocalHost string`toml:"localhost"`
	DBName string `toml:"db_name"`
}

func NewConfig() (*Config, error) {
	var config Config

	config_path := "/home/kirill/go/postgres_money/configs/configs.toml"

	_, err := toml.DecodeFile(config_path, &config)
	if err != nil{
		log.Println("toml не хочет парсится", err)
		return nil, err
	}

	return &config, nil
}