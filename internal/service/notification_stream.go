package service

import (
	"sync"
	"time"
)

const notificationStreamChannelSize = 16

// NotificationStreamEvent 是推给前端流式连接的通知事件。
type NotificationStreamEvent struct {
	Type      string `json:"type"`
	Data      any    `json:"data"`
	CreatedAt string `json:"createdAt"`
}

type NotificationStreamHub struct {
	mu          sync.RWMutex
	subscribers map[uint64]map[chan NotificationStreamEvent]struct{}
}

var notificationStreamHub = &NotificationStreamHub{
	subscribers: make(map[uint64]map[chan NotificationStreamEvent]struct{}),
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
	if userID == 0 {
		return 0
	}

	event := NotificationStreamEvent{
		Type:      eventType,
		Data:      data,
		CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}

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
