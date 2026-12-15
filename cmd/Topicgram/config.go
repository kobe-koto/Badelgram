package main

import (
	"Topicgram/config"
	"Topicgram/model"
	"Topicgram/services/verification"
)

type Config struct {
	Database struct {
		Type string // sqlite3, mysql, postgres, oracle

		SQLite3  *config.SQLite3
		MySQL    *config.MySQL
		Postgres *config.Postgres
		Oracle   *config.Oracle
	}

	Bot     *model.BotConfig
	Captcha verification.Config

	Security struct {
		InsecureSkipVerify bool
	}

	Proxy string
}
