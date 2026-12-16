package database

import (
	"Badelgram/config"
	"Badelgram/model"

	"gorm.io/gorm"
)

var db *gorm.DB

func InitDB(config config.Database) error {
	dialector, err := config.Open()
	if err != nil {
		return err
	}

	connection, err := gorm.Open(dialector, &gorm.Config{
		AllowGlobalUpdate: true,
		Logger:            newLogger(),
	})
	if err != nil {
		return err
	}

	if err := connection.AutoMigrate(model.Topic{}, model.Msg{}, model.RiskWord{}, model.BanWord{}); err != nil {
		return err
	}
	db = connection
	return nil
}

func DB() *gorm.DB {
	return db.Unscoped()
}
