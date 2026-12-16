package jobs

import (
	"Badelgram/services/bots"
	"Badelgram/services/cron"

	"gitlab.com/CoiaPrant/clog"
)

func init() {
	if _, err := cron.AddCron("@every 15s", bots.ExpireChallenges); err != nil {
		clog.Fatalf("[CronJob] failed to add job, error: %s", err)
	}
}
