package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"
)

const (
	notificationStreamChannelSize = 16
	notificationStreamRedisTopic  = "notification_stream:events"
)

// NotificationStreamEvent 是推给前端流式连接的通知事件。
type NotificationStreamEvent struct {
	Type      string `json:"type"`
	Data      any    `json:"data"`
	CreatedAt string `json:"createdAt"`
}

type notificationStreamRedisMessage struct {
	OriginID string                  `json:"originId"`
	UserID   uint64                  `json:"userId"`
	Event    NotificationStreamEvent `json:"event"`
}

type NotificationStreamHub struct {
	mu            sync.RWMutex
	subscribers   map[uint64]map[chan NotificationStreamEvent]struct{}
	redisOnce     sync.Once
	redisOriginID string
}

var notificationStreamHub = &NotificationStreamHub{
	subscribers:   make(map[uint64]map[chan NotificationStreamEvent]struct{}),
	redisOriginID: buildNotificationStreamOriginID(),
}

func GetNotificationStreamHub() *NotificationStreamHub {
	return notificationStreamHub
}

func (h *NotificationStreamHub) Subscribe(userID uint64) (<-chan NotificationStreamEvent, func()) {
	ch := make(chan NotificationStreamEvent, notificationStreamChannelSize)

	h.mu.Lock()
	if h.subscribers[userID] == nil {
		h.subscribers[userID] = make(map[chan NotificationStreamEvent]struct{})
	}
	h.subscribers[userID][ch] = struct{}{}
	h.mu.Unlock()

	unsubscribe := func() {
		h.mu.Lock()
		if subscribers, ok := h.subscribers[userID]; ok {
			delete(subscribers, ch)
			if len(subscribers) == 0 {
				delete(h.subscribers, userID)
			}
		}
		close(ch)
		h.mu.Unlock()
	}

	return ch, unsubscribe
}

func (h *NotificationStreamHub) PublishToUser(userID uint64, eventType string, data any) int {
	return h.PublishToUserContext(context.Background(), userID, eventType, data)
}

// PublishToUserContext 向指定用户推送通知，并将调用方上下文传递给 Redis 发布操作。
func (h *NotificationStreamHub) PublishToUserContext(ctx context.Context, userID uint64, eventType string, data any) int {
	if userID == 0 {
		return 0
	}

	event := NotificationStreamEvent{
		Type:      eventType,
		Data:      data,
		CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}

	count := h.publishEventToLocal(userID, event)
	h.publishEventToRedis(ctx, userID, event)
	return count
}

func (h *NotificationStreamHub) StartRedisBridge(ctx context.Context) {
	h.redisOnce.Do(func() {
		go h.runRedisBridge(ctx)
	})
}

func (h *NotificationStreamHub) publishEventToLocal(userID uint64, event NotificationStreamEvent) int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	subscribers := h.subscribers[userID]
	for ch := range subscribers {
		select {
		case ch <- event:
		default:
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- event:
			default:
			}
		}
	}
	return len(subscribers)
}

func (h *NotificationStreamHub) publishEventToRedis(ctx context.Context, userID uint64, event NotificationStreamEvent) {
	redisClient := database.GetRedis()
	if redisClient == nil {
		return
	}

	payload, err := json.Marshal(notificationStreamRedisMessage{
		OriginID: h.redisOriginID,
		UserID:   userID,
		Event:    event,
	})
	if err != nil {
		logger.Errorf(nil, "notification stream marshal redis message failed: user_id=%d err=%v", userID, err)
		return
	}
	if err := redisClient.Publish(ctx, notificationStreamRedisTopic, payload).Err(); err != nil {
		logger.Errorf(nil, "notification stream publish redis message failed: user_id=%d err=%v", userID, err)
	}
}

func (h *NotificationStreamHub) runRedisBridge(ctx context.Context) {
	for {
		if err := h.consumeRedisBridge(ctx); err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return
			}
			logger.Errorf(nil, "notification stream redis bridge interrupted: %v", err)
			time.Sleep(time.Second)
			continue
		}
		return
	}
}

func (h *NotificationStreamHub) consumeRedisBridge(ctx context.Context) error {
	redisClient := database.GetRedis()
	if redisClient == nil {
		return nil
	}

	pubsub := redisClient.Subscribe(ctx, notificationStreamRedisTopic)
	defer pubsub.Close() //nolint:errcheck

	if _, err := pubsub.Receive(ctx); err != nil {
		return fmt.Errorf("subscribe redis topic failed: %w", err)
	}
	logger.Infof(nil, "notification stream redis bridge started: topic=%s origin_id=%s", notificationStreamRedisTopic, h.redisOriginID)

	for {
		msg, err := pubsub.ReceiveMessage(ctx)
		if err != nil {
			return fmt.Errorf("receive redis message failed: %w", err)
		}

		var payload notificationStreamRedisMessage
		if err := json.Unmarshal([]byte(msg.Payload), &payload); err != nil {
			logger.Errorf(nil, "notification stream unmarshal redis message failed: err=%v", err)
			continue
		}
		if payload.UserID == 0 || payload.OriginID == h.redisOriginID {
			continue
		}

		count := h.publishEventToLocal(payload.UserID, payload.Event)
		logger.Infof(nil, "notification stream redis message delivered: user_id=%d type=%s connections=%d", payload.UserID, payload.Event.Type, count)
	}
}

func buildNotificationStreamOriginID() string {
	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "unknown"
	}
	return fmt.Sprintf("%s-%d-%d", hostname, os.Getpid(), time.Now().UnixNano())
}
