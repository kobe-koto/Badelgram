package model

type Word struct {
	Id     int64  `gorm:"column:id;primaryKey"`
	Term   string `gorm:"column:term;size:100;not null;uniqueIndex"`
	Reason string `gorm:"column:reason;size:200" json:"-"`
}

type RiskWord Word
type BanWord Word

type WordList uint8

const (
	WordListRisk WordList = iota
	WordListBan
)
