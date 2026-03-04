package config

import (
	"log"

	"github.com/spf13/viper"
)

func Init(config_name string) error {

	viper.SetConfigName(config_name)
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")

	err := viper.ReadInConfig()
	if err != nil {
		log.Printf("Could not load configs due to following: %v", err)
		return err
	}

	return nil
}
