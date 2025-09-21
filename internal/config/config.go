package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	MongoURI      string `mapstructure:"MONGO_URI"`
	MongoDatabase string `mapstructure:"MONGO_DATABASE"`
	RedisURI      string `mapstructure:"REDIS_URI"`
}

func LoadConfig() *Config {
	viper.AddConfigPath(".")
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AutomaticEnv()
	var config Config

	if err := viper.ReadInConfig(); err != nil {
		log.Fatal(err)
		return nil
	}

	if err := viper.Unmarshal(&config); err != nil {
		log.Fatal(err)
		return nil
	}

	return &config
}
