package httptrace

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"eggtart-backend/pkg/config"

	"github.com/rs/zerolog/log"
)

const (
	defaultAlertTimeoutMS        = int64(3000)
	defaultAlertCooldownSeconds  = int64(300)
	defaultAlertChatCacheSeconds = int64(600)
	alertSendTimeout             = 8 * time.Second
)

type AlertEvent struct {
	Provider   string
	Method     string
	Host       string
	Path       string
	StatusCode int
	DurationMS int64
	Success    bool
	TraceID    string
	OccurredAt time.Time
}

type Alerter interface {
	Alert(ctx context.Context, event AlertEvent) error
}

type alertSettings struct {
	enabled   bool
	timeoutMS int64
	cooldown  time.Duration
	chatCache time.Duration
	appID     string
	appSecret string
}

var alertState = struct {
	sync.Mutex
	alerter       Alerter
	cooldownUntil map[string]time.Time
	now           func() time.Time
}{
	cooldownUntil: make(map[string]time.Time),
	now:           time.Now,
}

func maybeAlert(ctx context.Context, event AlertEvent) {
	settings := currentAlertSettings()
	if !settings.enabled || event.DurationMS < settings.timeoutMS || isAlertProvider(event.Provider) {
		return
	}
	if !reserveAlert(event, settings.cooldown) {
		return
	}

	alerter := configuredAlerter(settings)
	if alerter == nil {
		log.Error().
			Str("event", "third_party_http_alert_skipped").
			Str("provider", event.Provider).
			Str("method", event.Method).
			Str("host", event.Host).
			Str("path", event.Path).
			Msg("third-party alert skipped: feishu alerter is not configured")
		return
	}

	go func() {
		alertCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), alertSendTimeout)
		defer cancel()
		if err := alerter.Alert(alertCtx, event); err != nil {
			log.Error().
				Err(err).
				Str("event", "third_party_http_alert_failed").
				Str("provider", event.Provider).
				Str("method", event.Method).
				Str("host", event.Host).
				Str("path", event.Path).
				Int64("duration_ms", event.DurationMS).
				Msg("third-party alert failed")
		}
	}()
}

func currentAlertSettings() alertSettings {
	cfg := config.GlobalConfig
	if cfg == nil || !cfg.ThirdPartyAlert.Enabled {
		return alertSettings{}
	}

	timeoutMS := cfg.ThirdPartyAlert.TimeoutMS
	if timeoutMS <= 0 {
		timeoutMS = defaultAlertTimeoutMS
	}
	cooldownSeconds := cfg.ThirdPartyAlert.CooldownSeconds
	if cooldownSeconds <= 0 {
		cooldownSeconds = defaultAlertCooldownSeconds
	}
	chatCacheSeconds := cfg.ThirdPartyAlert.Feishu.ChatCacheSeconds
	if chatCacheSeconds <= 0 {
		chatCacheSeconds = defaultAlertChatCacheSeconds
	}

	return alertSettings{
		enabled:   true,
		timeoutMS: timeoutMS,
		cooldown:  time.Duration(cooldownSeconds) * time.Second,
		chatCache: time.Duration(chatCacheSeconds) * time.Second,
		appID:     strings.TrimSpace(cfg.ThirdPartyAlert.Feishu.AppID),
		appSecret: strings.TrimSpace(cfg.ThirdPartyAlert.Feishu.AppSecret),
	}
}

func configuredAlerter(settings alertSettings) Alerter {
	alertState.Lock()
	defer alertState.Unlock()

	if alertState.alerter != nil {
		return alertState.alerter
	}
	if settings.appID == "" || settings.appSecret == "" {
		return nil
	}
	alertState.alerter = newFeishuAlertClient(settings.appID, settings.appSecret, settings.chatCache)
	return alertState.alerter
}

func reserveAlert(event AlertEvent, cooldown time.Duration) bool {
	key := alertCooldownKey(event)
	now := alertState.now()

	alertState.Lock()
	defer alertState.Unlock()

	if until, ok := alertState.cooldownUntil[key]; ok && now.Before(until) {
		return false
	}
	alertState.cooldownUntil[key] = now.Add(cooldown)
	return true
}

func alertCooldownKey(event AlertEvent) string {
	return fmt.Sprintf("%s|%s|%s|%s", event.Provider, event.Method, event.Host, event.Path)
}

func isAlertProvider(provider string) bool {
	return provider == "feishu_alert"
}

func resetAlertStateForTest() {
	alertState.Lock()
	defer alertState.Unlock()
	alertState.alerter = nil
	alertState.cooldownUntil = make(map[string]time.Time)
	alertState.now = time.Now
}
