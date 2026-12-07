package configuration

import (
	"fmt"
	"os"
)

type Configuration struct {
	TelegramBotKey string
}

func Load() (*Configuration, error) {
	botKey := os.Getenv("TELEGRAM_BOT_KEY")
	if botKey == "" {
		return nil, fmt.Errorf("bot key (TELEGRAM_BOT_KEY) is required but not set")
	}

	return &Configuration{
		TelegramBotKey: botKey,
	}, nil
}
