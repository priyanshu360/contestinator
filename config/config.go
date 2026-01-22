package config

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

func Init() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	viper.SetConfigName(".contestinator")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(home)

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			viper.Set("username", "")
			viper.Set("base_path", home+"/codeforces_practice")
			if err := viper.SafeWriteConfig(); err != nil {
				return fmt.Errorf("failed to create config file: %w", err)
			}
		} else {
			return fmt.Errorf("failed to read config: %w", err)
		}
	}

	return nil
}

func GetUsername() string {
	return viper.GetString("username")
}

func GetBasePath() string {
	return viper.GetString("base_path")
}

func SetUsername(u string) {
	viper.Set("username", u)
}

func SetBasePath(p string) {
	viper.Set("base_path", p)
}

func Save() error {
	return viper.WriteConfig()
}
