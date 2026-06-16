package service

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/pkg/client/feishuopen"
	"eggtart-backend/pkg/config"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"
)

const (
	defaultNegativePRSchedule               = "0 * * * * *"
	defaultNegativePRInitialLookbackSeconds = 3600
	feishuBitableObjType                    = "bitable"
	msgTypeText                             = "text"
	msgTypePost                             = "post"
	msgTypeInteractive                      = "interactive"
	alertFieldMatchCount                    = 3
	millisecondsPerSecond                   = 1000
	secondsPerMinute                        = 60
	secondsPerHour                          = 3600
)

var (
	alertFieldRe = regexp.MustCompile(`^([\p{Han}]+)[：:]\s*(.+?)\s*$`)
	keywordRe    = regexp.MustCompile(`[、,;；\s]+`)
)

type NegativePRCollectorService interface {
	Tick(ctx context.Context)
}

type negativePRCollectorService struct {
	repo   dao.NegativePRCollectorRepository
	client negativePRFeishuClient
	cfg    config.NegativePRCollectorConfig

	mu            sync.Mutex
	appToken      string
	chatNameCache map[string]string
}

type negativePRFeishuClient interface {
	WikiNode(ctx context.Context, nodeToken string) (*feishuopen.WikiNode, error)
	ChatInfo(ctx context.Context, chatID string) (*feishuopen.ChatInfo, error)
	ListMessages(ctx context.Context, chatID string, startTS, endTS int64) ([]feishuopen.Message, error)
	BitableBatchCreate(ctx context.Context, appToken, tableID string, records []map[string]any) error
}

var (
	negativePRCollectorServiceInstance NegativePRCollectorService
	negativePRCollectorServiceOnce     sync.Once
)

func GetNegativePRCollectorService() NegativePRCollectorService {
	negativePRCollectorServiceOnce.Do(func() {
		cfg := config.NegativePRCollectorConfig{}
		if config.GlobalConfig != nil {
			cfg = config.GlobalConfig.NegativePRCollector
		}
		negativePRCollectorServiceInstance = NewNegativePRCollectorService(cfg)
	})
	return negativePRCollectorServiceInstance
}

func NewNegativePRCollectorService(cfg config.NegativePRCollectorConfig) NegativePRCollectorService {
	var repo dao.NegativePRCollectorRepository
	if database.GetDB() != nil {
		repo = dao.NewNegativePRCollectorRepository(database.GetDB())
	}
	return &negativePRCollectorService{
		repo:          repo,
		client:        feishuopen.NewClient(cfg.AppID, cfg.AppSecret),
		cfg:           normalizeNegativePRCollectorConfig(cfg),
		chatNameCache: make(map[string]string),
	}
}

func normalizeNegativePRCollectorConfig(cfg config.NegativePRCollectorConfig) config.NegativePRCollectorConfig {
	if strings.TrimSpace(cfg.Schedule) == "" {
		cfg.Schedule = defaultNegativePRSchedule
	}
	if cfg.InitialLookbackSeconds <= 0 {
		cfg.InitialLookbackSeconds = defaultNegativePRInitialLookbackSeconds
	}
	cleanChats := make([]string, 0, len(cfg.WatchChatIDs))
	for _, chatID := range cfg.WatchChatIDs {
		if chatID = strings.TrimSpace(chatID); chatID != "" {
			cleanChats = append(cleanChats, chatID)
		}
	}
	cfg.WatchChatIDs = cleanChats
	return cfg
}

func NegativePRCollectorSchedule(cfg config.NegativePRCollectorConfig) string {
	return normalizeNegativePRCollectorConfig(cfg).Schedule
}

func (s *negativePRCollectorService) Tick(ctx context.Context) {
	if !s.cfg.Enabled {
		return
	}
	if err := s.validateConfig(); err != nil {
		logger.ErrorCtx2f(ctx, err, "negative pr collector config invalid")
		return
	}
	if s.repo == nil {
		logger.ErrorfCtxf(ctx, "negative pr collector skipped: database is nil")
		return
	}
	if _, err := s.resolveAppToken(ctx); err != nil {
		logger.ErrorCtx2f(ctx, err, "negative pr collector resolve app token failed")
		return
	}

	for _, chatID := range s.cfg.WatchChatIDs {
		if err := s.pullChat(ctx, chatID); err != nil {
			logger.ErrorCtx2f(ctx, err, "negative pr collector pull chat failed: chat_id=%s", chatID)
		}
	}
}

func (s *negativePRCollectorService) validateConfig() error {
	if strings.TrimSpace(s.cfg.AppID) == "" || strings.TrimSpace(s.cfg.AppSecret) == "" {
		return fmt.Errorf("app_id/app_secret is required")
	}
	if strings.TrimSpace(s.cfg.WikiNodeToken) == "" || strings.TrimSpace(s.cfg.BitableTableID) == "" {
		return fmt.Errorf("wiki_node_token/bitable_table_id is required")
	}
	if len(s.cfg.WatchChatIDs) == 0 {
		return fmt.Errorf("watch_chat_ids is empty")
	}
	return nil
}

func (s *negativePRCollectorService) resolveAppToken(ctx context.Context) (string, error) {
	s.mu.Lock()
	if s.appToken != "" {
		appToken := s.appToken
		s.mu.Unlock()
		return appToken, nil
	}
	s.mu.Unlock()

	node, err := s.client.WikiNode(ctx, s.cfg.WikiNodeToken)
	if err != nil {
		return "", err
	}
	if node.ObjType != feishuBitableObjType {
		return "", fmt.Errorf("wiki node obj_type=%s, want %s", node.ObjType, feishuBitableObjType)
	}
	if strings.TrimSpace(node.ObjToken) == "" {
		return "", fmt.Errorf("wiki node returned empty obj_token")
	}

	s.mu.Lock()
	s.appToken = node.ObjToken
	s.mu.Unlock()
	logger.InfofCtxf(ctx, "negative pr collector resolved wiki node to bitable app token")
	return node.ObjToken, nil
}

func (s *negativePRCollectorService) pullChat(ctx context.Context, chatID string) error {
	nowTS := time.Now().Unix()
	lastTS, err := s.repo.GetCursor(ctx, chatID, nowTS-int64(s.cfg.InitialLookbackSeconds))
	if err != nil {
		return fmt.Errorf("get cursor: %w", err)
	}
	chatName := s.chatName(ctx, chatID)
	messages, err := s.client.ListMessages(ctx, chatID, lastTS, nowTS)
	if err != nil {
		return fmt.Errorf("list messages: %w", err)
	}

	records := make([]map[string]any, 0)
	for _, msg := range messages {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("negative pr collector context done: %w", err)
		}
		messageID := strings.TrimSpace(msg.MessageID)
		if messageID == "" {
			continue
		}
		seen, err := s.repo.IsSeen(ctx, messageID)
		if err != nil {
			return fmt.Errorf("check seen message %s: %w", messageID, err)
		}
		if seen {
			continue
		}

		text := ExtractText(msg)
		if parsed := ParseAlert(text); parsed != nil {
			records = append(records, BuildNegativePRRecord(*parsed, msg, chatName))
		}
		createdAtTS := messageCreateTimeSeconds(msg)
		if err := s.repo.MarkSeen(ctx, messageID, chatID, createdAtTS); err != nil {
			return fmt.Errorf("mark seen message %s: %w", messageID, err)
		}
	}

	if len(records) > 0 {
		appToken, err := s.resolveAppToken(ctx)
		if err != nil {
			return err
		}
		logger.InfofCtxf(ctx, "negative pr collector write records: chat=%s count=%d", chatName, len(records))
		if err := s.client.BitableBatchCreate(ctx, appToken, s.cfg.BitableTableID, records); err != nil {
			return fmt.Errorf("write bitable: %w", err)
		}
	} else {
		logger.InfofCtxf(ctx, "negative pr collector no new records: chat=%s", chatName)
	}

	if err := s.repo.SetCursor(ctx, chatID, nowTS); err != nil {
		return fmt.Errorf("set cursor: %w", err)
	}
	return nil
}

func (s *negativePRCollectorService) chatName(ctx context.Context, chatID string) string {
	s.mu.Lock()
	if name := s.chatNameCache[chatID]; name != "" {
		s.mu.Unlock()
		return name
	}
	s.mu.Unlock()

	name := chatID
	info, err := s.client.ChatInfo(ctx, chatID)
	if err != nil {
		logger.ErrorCtx2f(ctx, err, "negative pr collector get chat info failed: chat_id=%s", chatID)
	} else if strings.TrimSpace(info.Name) != "" {
		name = info.Name
	}

	s.mu.Lock()
	s.chatNameCache[chatID] = name
	s.mu.Unlock()
	return name
}

type ParsedAlert struct {
	Title    string
	PubTime  time.Time
	Source   string
	Author   string
	Summary  string
	URL      string
	Keywords []string
}

func ExtractText(msg feishuopen.Message) string {
	raw := strings.TrimSpace(msg.Body.Content)
	if raw == "" {
		return ""
	}

	var content any
	if err := json.Unmarshal([]byte(raw), &content); err != nil {
		return raw
	}

	switch msg.MsgType {
	case msgTypeText:
		if obj, ok := content.(map[string]any); ok {
			return stringValue(obj[msgTypeText])
		}
	case msgTypePost:
		if obj, ok := content.(map[string]any); ok {
			for _, lang := range []string{"zh_cn", "zh-CN", "en_us", "ja_jp"} {
				if node, ok := obj[lang].(map[string]any); ok {
					return flattenPost(node)
				}
			}
			for _, value := range obj {
				if node, ok := value.(map[string]any); ok {
					return flattenPost(node)
				}
			}
		}
	case msgTypeInteractive:
		out := make([]string, 0)
		walkInteractiveText(content, &out)
		return strings.Join(out, "\n")
	}
	return raw
}

func flattenPost(content map[string]any) string {
	lines := make([]string, 0)
	if title := stringValue(content["title"]); title != "" {
		lines = append(lines, title)
	}
	if blocks, ok := content["content"].([]any); ok {
		for _, block := range blocks {
			parts := make([]string, 0)
			elements, ok := block.([]any)
			if !ok {
				continue
			}
			for _, element := range elements {
				el, ok := element.(map[string]any)
				if !ok {
					continue
				}
				switch stringValue(el["tag"]) {
				case msgTypeText, "md":
					parts = append(parts, stringValue(el[msgTypeText]))
				case "a":
					if href := stringValue(el["href"]); href != "" {
						parts = append(parts, href)
					} else {
						parts = append(parts, stringValue(el[msgTypeText]))
					}
				}
			}
			lines = append(lines, strings.Join(parts, ""))
		}
	}
	return strings.Join(lines, "\n")
}

func walkInteractiveText(node any, out *[]string) {
	switch v := node.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			value := v[key]
			if (key == "content" || key == "text") && stringValue(value) != "" {
				*out = append(*out, stringValue(value))
				continue
			}
			walkInteractiveText(value, out)
		}
	case []any:
		for _, value := range v {
			walkInteractiveText(value, out)
		}
	}
}

func ParseAlert(text string) *ParsedAlert {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	fields := make(map[string]string)
	for _, line := range strings.Split(text, "\n") {
		line = strings.Trim(strings.TrimSpace(line), "【】[] \t\r\n")
		if line == "" {
			continue
		}
		matches := alertFieldRe.FindStringSubmatch(line)
		if len(matches) == alertFieldMatchCount {
			fields[matches[1]] = strings.Trim(strings.TrimSpace(matches[2]), "【】[] \t\r\n")
		}
	}
	if fields["标题"] == "" || fields["时间"] == "" {
		return nil
	}

	pubTime, err := parseAlertTime(fields["时间"])
	if err != nil {
		return nil
	}
	keywords := make([]string, 0)
	if value := fields["涉及关键词"]; value != "" {
		for _, keyword := range keywordRe.Split(value, -1) {
			if keyword = strings.TrimSpace(keyword); keyword != "" {
				keywords = append(keywords, keyword)
			}
		}
	}

	return &ParsedAlert{
		Title:    fields["标题"],
		PubTime:  pubTime,
		Source:   fields["来源"],
		Author:   fields["作者"],
		Summary:  fields["摘要"],
		URL:      fields["链接"],
		Keywords: keywords,
	}
}

func parseAlertTime(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	layouts := []string{
		"2006-01-02 15:04:05",
		"2006/01/02 15:04:05",
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04",
		"2006/01/02 15:04",
		"2006-01-02",
		"2006/01/02",
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid alert time %q", value)
}

func BuildNegativePRRecord(parsed ParsedAlert, msg feishuopen.Message, chatName string) map[string]any {
	msgTime := messageCreateTime(msg)
	deltaText := formatDurationHMS(msgTime.Sub(parsed.PubTime))
	return map[string]any{
		"标题":            parsed.Title,
		"发文时间":          parsed.PubTime.Format("2006-01-02 15:04:05"),
		"来源":            parsed.Source,
		"作者":            parsed.Author,
		"摘要":            parsed.Summary,
		"链接":            parsed.URL,
		"关键词":           strings.Join(parsed.Keywords, "、"),
		"群聊名称":          chatName,
		"消息时间":          msgTime.Format("2006-01-02 15:04:05"),
		"时间差":           deltaText,
		"message_id":    msg.MessageID,
		"sender_app_id": msg.Sender.ID,
	}
}

func formatDurationHMS(duration time.Duration) string {
	sign := ""
	if duration < 0 {
		sign = "-"
		duration = -duration
	}
	totalSeconds := int64(duration.Seconds())
	hours := totalSeconds / secondsPerHour
	minutes := (totalSeconds % secondsPerHour) / secondsPerMinute
	seconds := totalSeconds % secondsPerMinute
	return fmt.Sprintf("%s%02d:%02d:%02d", sign, hours, minutes, seconds)
}

func messageCreateTime(msg feishuopen.Message) time.Time {
	ms, err := strconv.ParseInt(strings.TrimSpace(msg.CreateTime), 10, 64)
	if err != nil || ms <= 0 {
		return time.Unix(0, 0)
	}
	return time.UnixMilli(ms)
}

func messageCreateTimeSeconds(msg feishuopen.Message) int64 {
	ms, err := strconv.ParseInt(strings.TrimSpace(msg.CreateTime), 10, 64)
	if err != nil || ms <= 0 {
		return 0
	}
	return ms / millisecondsPerSecond
}

func stringValue(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	return ""
}
