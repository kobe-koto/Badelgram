package model

import (
	"database/sql/driver"

	"gorm.io/gorm/schema"
)

type Verification uint8

const (
	VerificationNotSent Verification = iota
	VerificationNotCompleted
	VerificationCompleted
)

func (Verification) GormDataType() string {
	return string(schema.Uint)
}

func (p Verification) Value() (driver.Value, error) {
	return int64(p), nil
}

type VerificationMethod uint8

const (
	VerificationMethodUnknown VerificationMethod = iota
	VerificationMethodMath
	VerificationMethodSudoku
	VerificationMethodTurnstile
	VerificationMethodBiometrics
	VerificationMethodReviewButton
	VerificationMethodReviewCommand
	VerificationMethodAdminReply
)

// BanReason records why a topic was banned. BanReasonUnknown covers
// bans stored before the reason was tracked.
type BanReason uint8

const (
	BanReasonUnknown BanReason = iota
	BanReasonContent
	BanReasonAdmin
)

func (BanReason) GormDataType() string {
	return string(schema.Uint)
}

func (p BanReason) Value() (driver.Value, error) {
	return int64(p), nil
}

type ReviewStatus uint8

const (
	ReviewStatusPending ReviewStatus = iota
	ReviewStatusSaveFailed
	ReviewStatusPassed
	ReviewStatusRechallenged
	ReviewStatusExpired
	ReviewStatusFailed
	ReviewStatusBanned
)

type ReviewCard struct {
	Status     ReviewStatus
	Method     VerificationMethod
	UserId     int64
	Name       string
	Username   string
	RiskTerm   string
	RiskReason string
}
