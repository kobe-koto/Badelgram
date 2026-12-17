package bots

import (
	"Badelgram/model"
	"Badelgram/services/verification"
	"context"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	botapi "github.com/OvyFlash/telegram-bot-api"
)

func TestNewWebhookValidation(t *testing.T) {
	for _, tc := range []struct {
		endpoint, listen string
		ok               bool
		pattern          string
	}{
		{"https://bot.example.com/telegram", "", true, "POST /telegram"},
		{"https://bot.example.com", "127.0.0.1:9000", true, "POST /{$}"},
		{"https://bot.example.com:8443/hook/", "", true, "POST /hook/{$}"},
		{"", "", false, ""},
		{"http://bot.example.com/telegram", "", false, ""},
		{"https://bot.example.com:9443/telegram", "", false, ""},
		{"https://bot.example.com/telegram?x=1", "", false, ""},
		{"https://bot.example.com/verify/hook", "", false, ""},
		{"https://bot.example.com/{id}", "", false, ""},
		{"https://bot.example.com/a/../b", "", false, ""},
		{"https://bot.example.com/telegram", "8080", false, ""},
	} {
		hook, err := newWebhook(&model.WebhookConfig{Endpoint: tc.endpoint, Listen: tc.listen})
		if (err == nil) != tc.ok {
			t.Errorf("%s %q: err = %v, want ok = %v", tc.endpoint, tc.listen, err, tc.ok)
			continue
		}
		if !tc.ok {
			continue
		}
		if got := hook.pattern(); got != tc.pattern {
			t.Errorf("%s: pattern = %q, want %q", tc.endpoint, got, tc.pattern)
		}
		if tc.listen == "" && hook.listen != defaultWebhookListen {
			t.Errorf("%s: listen = %q, want default", tc.endpoint, hook.listen)
		}
		if len(hook.secret) != 64 {
			t.Errorf("%s: secret length = %d", tc.endpoint, len(hook.secret))
		}
	}
}

func freeAddr(t *testing.T) string {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().String()
}

func TestWebhookSharesMiniAppServer(t *testing.T) {
	addr := freeAddr(t)
	hook, err := newWebhook(&model.WebhookConfig{Endpoint: "https://bot.example.com/telegram", Listen: addr})
	if err != nil {
		t.Fatal(err)
	}
	received := make(chan int, 1)
	hook.handle = func(update *botapi.Update) { received <- update.UpdateID }

	b := &Bot{BotConfig: &model.BotConfig{}, captcha: verification.Config{Timeout: 300, MiniApp: &verification.MiniApp{Listen: addr}}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := b.startHTTP(ctx, hook); err != nil {
		t.Fatal(err)
	}

	base := "http://" + addr
	post := func(path, secret, body string) int {
		request, _ := http.NewRequest(http.MethodPost, base+path, strings.NewReader(body))
		if secret != "" {
			request.Header.Set(secretTokenHeader, secret)
		}
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		return response.StatusCode
	}

	if code := post("/telegram", "", `{"update_id":1}`); code != http.StatusForbidden {
		t.Errorf("missing secret: status %d", code)
	}
	if code := post("/telegram", "wrong", `{"update_id":1}`); code != http.StatusForbidden {
		t.Errorf("wrong secret: status %d", code)
	}
	if code := post("/telegram", hook.secret, `not json`); code != http.StatusBadRequest {
		t.Errorf("bad body: status %d", code)
	}
	if code := post("/telegram", hook.secret, `{"update_id":42}`); code != http.StatusOK {
		t.Errorf("valid update: status %d", code)
	}
	select {
	case id := <-received:
		if id != 42 {
			t.Errorf("update id = %d", id)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("update not dispatched")
	}

	response, err := http.Get(base + "/verify/")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Errorf("Mini App on shared listener: status %d", response.StatusCode)
	}
}

func TestStartHTTPSeparateListeners(t *testing.T) {
	appAddr, hookAddr := freeAddr(t), freeAddr(t)
	hook, err := newWebhook(&model.WebhookConfig{Endpoint: "https://bot.example.com/telegram", Listen: hookAddr})
	if err != nil {
		t.Fatal(err)
	}
	hook.handle = func(*botapi.Update) {}
	b := &Bot{BotConfig: &model.BotConfig{}, captcha: verification.Config{Timeout: 300, MiniApp: &verification.MiniApp{Listen: appAddr}}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := b.startHTTP(ctx, hook); err != nil {
		t.Fatal(err)
	}
	for addr, path := range map[string]string{appAddr: "/verify/", hookAddr: "/verify/"} {
		response, err := http.Get("http://" + addr + path)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		want := http.StatusOK
		if addr == hookAddr {
			want = http.StatusNotFound
		}
		if response.StatusCode != want {
			t.Errorf("%s%s: status %d, want %d", addr, path, response.StatusCode, want)
		}
	}
}
