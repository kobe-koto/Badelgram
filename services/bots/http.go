package bots

import (
	"Badelgram/services/verification"
	"context"
	"net"
	"net/http"
	"time"

	"gitlab.com/CoiaPrant/clog"
)

// startHTTP serves the Mini App and the webhook receiver. Components that use the
// same listen address share one plain-HTTP server; HTTPS is left to a reverse proxy.
func (bot *Bot) startHTTP(ctx context.Context, hook *webhook) error {
	var addrs []string
	muxes := make(map[string]*http.ServeMux)
	mux := func(addr string) *http.ServeMux {
		if m, ok := muxes[addr]; ok {
			return m
		}
		m := http.NewServeMux()
		muxes[addr] = m
		addrs = append(addrs, addr)
		return m
	}

	if app := bot.captcha.MiniApp; app != nil {
		api := &verification.API{Config: bot.captcha, Token: bot.Token, Store: bot}
		api.Register(mux(app.Listen))
	}
	if hook != nil {
		mux(hook.listen).Handle(hook.pattern(), hook)
	}

	listeners := make([]net.Listener, 0, len(addrs))
	for _, addr := range addrs {
		listener, err := net.Listen("tcp", addr)
		if err != nil {
			for _, l := range listeners {
				l.Close()
			}
			return err
		}
		listeners = append(listeners, listener)
	}

	for i, listener := range listeners {
		server := &http.Server{
			Handler: muxes[addrs[i]], ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
			WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second,
		}
		go func() {
			<-ctx.Done()
			server.Close()
		}()
		go func() {
			if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
				clog.Errorf("[HTTP] server on %s: %s", listener.Addr(), err)
			}
		}()
		clog.Infof("[HTTP] listening on %s", listener.Addr())
	}
	return nil
}
