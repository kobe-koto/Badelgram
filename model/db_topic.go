package model

type Topic struct {
	Id int64 `gorm:"column:id; primaryKey; not null"`

	UserId  int64 `gorm:"column:user_id; not null"`
	TopicId int   `gorm:"column:topic_id; not null"`

	Verification   Verification `gorm:"column:verification; not null; default: 0"`
	ChallangeId    uint64       `gorm:"column:challange_id; not null; default: 0"`
	ChallangeSent  int64        `gorm:"column:challange_sent; not null; default: 0"`
	PromptId       int          `gorm:"column:prompt_id; not null; default:0"`
	WebPrompt      bool         `gorm:"column:web_prompt;not null;default:false"`
	ReviewId       int          `gorm:"column:review_id; not null; default:0"`
	ReviewThread   int          `gorm:"column:review_thread;not null;default:0"`
	ReviewName     string       `gorm:"column:review_name;size:129"`
	ReviewUsername string       `gorm:"column:review_username;size:32"`
	ReviewPhoto    bool         `gorm:"column:review_photo;not null;default:false"`
	RiskDigest     string       `gorm:"column:risk_digest;size:64"`
	RiskTerm       string       `gorm:"column:risk_term;size:100"`
	RiskUntil      int64        `gorm:"column:risk_until;not null;default:0"`

	IsBan        bool      `gorm:"column:is_ban; not null"`
	BanReason    BanReason `gorm:"column:ban_reason;not null;default:0"`
	LanguageCode string    `gorm:"column:language_code; not null"`
}

func (*Topic) TableName() string {
	return "topics"
}

func (topic *Topic) MarkVerified() {
	topic.Verification = VerificationCompleted
	topic.ChallangeId = 0
	topic.ChallangeSent = 0
	topic.PromptId = 0
	topic.WebPrompt = false
	topic.ReviewId = 0
	topic.ReviewThread = 0
	topic.ReviewPhoto = false
}

func (topic *Topic) ClearRisk() {
	topic.RiskDigest = ""
	topic.RiskTerm = ""
	topic.RiskUntil = 0
}
