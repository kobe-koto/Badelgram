package bots

import (
	. "Topicgram/database"
	"Topicgram/model"
	"Topicgram/services/verification"
	"context"
	"net"
	"net/http"
	"time"

	"gitlab.com/CoiaPrant/clog"
)

func (bot *Bot) startVerificationHTTP(ctx context.Context) error {
	if bot.captcha.MiniApp == nil {
		return nil
	}
	listener, err := net.Listen("tcp", bot.captcha.MiniApp.Listen)
	if err != nil {
		return err
	}
	api := &verification.API{Config: bot.captcha, Token: bot.Token, Store: bot}
	server := &http.Server{
		Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second,
	}
	go func() {
		<-ctx.Done()
		server.Close()
	}()
	go func() {
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			clog.Errorf("Verification HTTP server: %s", err)
		}
	}()
	return nil
}

func (bot *Bot) Pending(userID int64, challenge uint64) (verification.PendingChallenge, error) {
	var topic model.Topic
	err := DB().Where("user_id = ? AND challange_id = ? AND verification = ?", userID, challenge, model.VerificationNotCompleted).Find(&topic).Error
	if err != nil || topic.IsBan || !topic.WebPrompt {
		return verification.PendingChallenge{}, err
	}
	return verification.PendingChallenge{Sent: topic.ChallangeSent, ContentRisk: topic.RiskTerm != ""}, nil
}

func (bot *Bot) Complete(userID int64, challenge uint64) (bool, error) {
	bot.bot.RLock()
	defer bot.bot.RUnlock()
	bot.topic.Lock()
	defer bot.topic.Unlock()

	var topic model.Topic
	err := DB().Where("user_id = ? AND challange_id = ? AND verification = ?", userID, challenge, model.VerificationNotCompleted).Find(&topic).Error
	if err != nil || topic.IsBan || !topic.WebPrompt || !bot.captcha.Active(topic.ChallangeSent) {
		return false, err
	}
	if err := bot.completeVerification(&topic); err != nil {
		return false, err
	}
	return true, nil
}
