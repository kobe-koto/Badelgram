package verification

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Store interface {
	Pending(userID int64, challenge uint64) (int64, error)
	Complete(userID int64, challenge uint64) (bool, error)
}

type API struct {
	Config Config
	Token  string
	Store  Store
}

type submission struct {
	InitData  string `json:"initData"`
	Challenge string `json:"challenge"`
	Method    string `json:"method"`
	Level     string `json:"level"`
	Answer    string `json:"answer"`
}

type options struct {
	Seconds    int64    `json:"seconds"`
	Biometrics bool     `json:"biometrics"`
	SiteKey    string   `json:"siteKey,omitempty"`
	Levels     []string `json:"levels"`
}

func (api *API) userID(initData string) int64 {
	values, err := url.ParseQuery(initData)
	if err != nil || len(values["hash"]) != 1 {
		return 0
	}
	signature, err := hex.DecodeString(values.Get("hash"))
	if err != nil {
		return 0
	}
	values.Del("hash")
	fields := make([]string, 0, len(values))
	for key, entries := range values {
		if len(entries) != 1 {
			return 0
		}
		fields = append(fields, key+"="+entries[0])
	}
	slices.Sort(fields)
	key := hmac.New(sha256.New, []byte("WebAppData"))
	key.Write([]byte(api.Token))
	mac := hmac.New(sha256.New, key.Sum(nil))
	mac.Write([]byte(strings.Join(fields, "\n")))
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return 0
	}
	created, err := strconv.ParseInt(values.Get("auth_date"), 10, 64)
	now := time.Now().Unix()
	if err != nil || created > now+30 || created < now-int64(api.Config.Timeout)-30 {
		return 0
	}
	var user struct{ ID int64 }
	if json.Unmarshal([]byte(values.Get("user")), &user) != nil || user.ID <= 0 {
		return 0
	}
	return user.ID
}

func (api *API) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Cache-Control", "no-store")
	if request.Method != http.MethodPost {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var input submission
	decoder := json.NewDecoder(http.MaxBytesReader(writer, request.Body, 16384))
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	userID := api.userID(input.InitData)
	challenge, err := strconv.ParseUint(input.Challenge, 10, 63)
	if userID == 0 || err != nil || challenge == 0 {
		writer.WriteHeader(http.StatusUnauthorized)
		return
	}
	sent, err := api.Store.Pending(userID, challenge)
	if err != nil {
		writer.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	if !api.Config.Active(sent) {
		writer.WriteHeader(http.StatusGone)
		return
	}
	app := api.Config.MiniApp
	allowed := levels[slices.Index(levels, app.Sudoku.Difficulty):]
	writer.Header().Set("Content-Type", "application/json")
	valid := false
	switch input.Method {
	case "options":
		info := options{
			Seconds:    sent + int64(api.Config.Timeout) - time.Now().Unix(),
			Biometrics: app.TrustBiometrics,
			Levels:     allowed,
		}
		if app.Turnstile != nil {
			info.SiteKey = app.Turnstile.SiteKey
		}
		json.NewEncoder(writer).Encode(info)
		return
	case "puzzle", "sudoku":
		if !slices.Contains(allowed, input.Level) {
			writer.WriteHeader(http.StatusBadRequest)
			return
		}
		board := newPuzzle(api.Token, challenge, input.Level)
		if input.Method == "puzzle" {
			json.NewEncoder(writer).Encode(board)
			return
		}
		valid = input.Answer == board.solution
	case "turnstile":
		valid, err = app.verifyTurnstile(request.Context(), input)
		if err != nil {
			writer.WriteHeader(http.StatusBadGateway)
			return
		}
	case "biometrics":
		valid = app.TrustBiometrics && input.Answer == "authenticated"
	}
	if !valid {
		writer.WriteHeader(http.StatusUnprocessableEntity)
		return
	}
	completed, err := api.Store.Complete(userID, challenge)
	if err != nil {
		writer.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	if !completed {
		writer.WriteHeader(http.StatusGone)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (app *MiniApp) verifyTurnstile(ctx context.Context, input submission) (bool, error) {
	if app.Turnstile == nil || len(input.Answer) == 0 || len(input.Answer) > 2048 {
		return false, nil
	}
	data := url.Values{"secret": {app.Turnstile.SecretKey}, "response": {input.Answer}}
	const endpoint = "https://challenges.cloudflare.com/turnstile/v0/siteverify"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return false, err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{Timeout: 8 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return false, err
	}
	defer response.Body.Close()
	var result struct {
		Success  bool
		Hostname string
		Action   string
		CData    string
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 16384)).Decode(&result); err != nil {
		return false, err
	}
	public, _ := url.Parse(app.PublicURL)
	return response.StatusCode == http.StatusOK && result.Success && strings.EqualFold(result.Hostname, public.Hostname()) &&
		result.Action == "topicgram" && result.CData == input.Challenge, nil
}
