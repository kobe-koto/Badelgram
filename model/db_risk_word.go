package model

type RiskWord struct {
	Id   int64  `gorm:"column:id;primaryKey"`
	Term string `gorm:"column:term;size:100;not null;uniqueIndex"`
}
