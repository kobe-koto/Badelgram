package verification

import (
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"
)

type Config struct {
	Timeout       int
	ReviewTopicId int
	MiniApp       *MiniApp
}

type MiniApp struct {
	PublicURL       string
	Listen          string
	TrustBiometrics bool
	Turnstile       *Turnstile
	Sudoku          struct{ Difficulty string }
}

type Turnstile struct {
	SiteKey   string
	SecretKey string
}

func (config *Config) Prepare() error {
	if config.ReviewTopicId < 0 {
		return errors.New("Captcha.ReviewTopicId cannot be negative")
	}
	if config.Timeout == 0 {
		config.Timeout = 60
		if config.MiniApp != nil {
			config.Timeout = 300
		}
	}
	if config.Timeout < 1 || config.Timeout > 86400 {
		return errors.New("Captcha.Timeout must be between 1 and 86400 seconds")
	}
	app := config.MiniApp
	if app == nil {
		return nil
	}
	public, err := url.Parse(app.PublicURL)
	if err != nil || public.Scheme != "https" || public.Hostname() == "" || public.User != nil ||
		public.RawQuery != "" || public.ForceQuery || public.Fragment != "" || (public.Path != "" && public.Path != "/") {
		return errors.New("Captcha.MiniApp.PublicURL must be an HTTPS origin")
	}
	app.PublicURL = "https://" + public.Host
	if app.Listen == "" {
		app.Listen = "127.0.0.1:8080"
	}
	if keys := app.Turnstile; keys != nil && (strings.TrimSpace(keys.SiteKey) == "" || strings.TrimSpace(keys.SecretKey) == "") {
		return errors.New("Turnstile requires both SiteKey and SecretKey")
	}
	if app.Sudoku.Difficulty == "" {
		app.Sudoku.Difficulty = "easy"
	}
	if !slices.Contains(levels, app.Sudoku.Difficulty) {
		return errors.New("Sudoku.Difficulty must be easy, medium or hard")
	}
	return nil
}

func (config Config) Duration() time.Duration {
	return time.Duration(config.Timeout) * time.Second
}

func (config Config) Active(sent int64) bool {
	return sent > 0 && time.Now().Unix() < sent+int64(config.Timeout)
}
