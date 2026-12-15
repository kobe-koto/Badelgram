package verification

import (
	"errors"
	"time"
)

type Config struct {
	Timeout       int
	ReviewTopicId int
}

func (config *Config) Prepare() error {
	if config.ReviewTopicId < 0 {
		return errors.New("Captcha.ReviewTopicId cannot be negative")
	}
	if config.Timeout == 0 {
		config.Timeout = 60
	}
	if config.Timeout < 1 || config.Timeout > 86400 {
		return errors.New("Captcha.Timeout must be between 1 and 86400 seconds")
	}
	return nil
}

func (config Config) Duration() time.Duration {
	return time.Duration(config.Timeout) * time.Second
}

func (config Config) Active(sent int64) bool {
	return sent > 0 && time.Now().Unix() < sent+int64(config.Timeout)
}
