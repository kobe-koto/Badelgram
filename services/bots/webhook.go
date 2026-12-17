package bots

import (
	"Badelgram/model"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"

	botapi "github.com/OvyFlash/telegram-bot-api"
	"gitlab.com/CoiaPrant/clog"
)

const (
	defaultWebhookListen = "127.0.0.1:8080"
	webhookBodyLimit     = 1 << 20
	secretTokenHeader    = "X-Telegram-Bot-Api-Secret-Token"
)

var webhookPath = regexp.MustCompile(`^/[A-Za-z0-9._~/-]*$`)

// webhook receives updates pushed by Telegram over plain HTTP behind an HTTPS reverse proxy.
type webhook struct {
	endpoint *url.URL
	listen   string
	secret   string
	handle   func(*botapi.Update)
}

func newWebhook(config *model.WebhookConfig) (*webhook, error) {
	if config.Endpoint == "" {
		return nil, errors.New("Bot.Webhook.Endpoint is required; legacy Bot.WebHook.Host is no longer supported, remove Bot.WebHook to use getUpdates polling")
	}
	endpoint, err := url.Parse(config.Endpoint)
	if err != nil || endpoint.Scheme != "https" || endpoint.Hostname() == "" || endpoint.User != nil ||
		endpoint.RawQuery != "" || endpoint.ForceQuery || endpoint.Fragment != "" {
		return nil, errors.New("Bot.Webhook.Endpoint must be an HTTPS URL without query or fragment")
	}
	switch endpoint.Port() {
	case "", "443", "88", "8443":
	default:
		return nil, errors.New("Bot.Webhook.Endpoint port must be 443, 88 or 8443 (Telegram limitation)")
	}
	if endpoint.Path == "" {
		endpoint.Path = "/"
	}
	if !webhookPath.MatchString(endpoint.Path) || endpoint.RawPath != "" ||
		(path.Clean(endpoint.Path) != endpoint.Path && path.Clean(endpoint.Path)+"/" != endpoint.Path) {
		return nil, errors.New("Bot.Webhook.Endpoint path may only contain letters, digits and - . _ ~ /")
	}
	if endpoint.Path == "/verify" || strings.HasPrefix(endpoint.Path, "/verify/") {
		return nil, errors.New("Bot.Webhook.Endpoint path must not be under /verify/, which is reserved for the Mini App")
	}

	listen := config.Listen
	if listen == "" {
		listen = defaultWebhookListen
	}
	if _, _, err := net.SplitHostPort(listen); err != nil {
		return nil, errors.New("Bot.Webhook.Listen must be host:port")
	}

	var random [32]byte
	if _, err := rand.Read(random[:]); err != nil {
		return nil, err
	}
	return &webhook{endpoint: endpoint, listen: listen, secret: hex.EncodeToString(random[:])}, nil
}

// pattern is the local route; the reverse proxy must forward the endpoint path unchanged.
func (hook *webhook) pattern() string {
	if strings.HasSuffix(hook.endpoint.Path, "/") {
		return "POST " + hook.endpoint.Path + "{$}"
	}
	return "POST " + hook.endpoint.Path
}

func (hook *webhook) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if subtle.ConstantTimeCompare([]byte(request.Header.Get(secretTokenHeader)), []byte(hook.secret)) != 1 {
		http.Error(writer, "forbidden", http.StatusForbidden)
		return
	}
	body, err := io.ReadAll(io.LimitReader(request.Body, webhookBodyLimit+1))
	if err != nil || len(body) > webhookBodyLimit {
		http.Error(writer, "bad request", http.StatusBadRequest)
		return
	}
	var update botapi.Update
	if err := json.Unmarshal(body, &update); err != nil {
		http.Error(writer, "bad request", http.StatusBadRequest)
		return
	}
	// Acknowledge immediately so Telegram does not redeliver while the update is processed.
	writer.WriteHeader(http.StatusOK)
	go hook.handle(&update)
}

// register points Telegram at the endpoint. The webhook is kept on shutdown so that
// Telegram queues updates across restarts.
func (hook *webhook) register(api *botapi.BotAPI) error {
	_, err := api.Request(botapi.WebhookConfig{URL: hook.endpoint, SecretToken: hook.secret})
	if err != nil {
		return err
	}
	clog.Successf("[Bot] Webhook registered at %s", hook.endpoint)
	return nil
}
