package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"
)

const (
	internalMsgOnlineTTL      = 35 * time.Second
	internalMsgAckTimeout     = 90 * time.Second
	internalMsgMaxRetry       = 3
	internalMsgPollCount      = 10
	internalMsgDefaultType    = "broadcast"
	internalMsgDefaultTitle   = "测试广播消息"
	internalMsgDefaultContent = "这是一条用于联调的 mock 广播消息"
)

type InternalMessageService interface {
	Poll(ctx context.Context, userID uint64, req dto.InternalMessagePollReq) (*dto.InternalMessagePollResp, error)
	Ack(ctx context.Context, userID uint64, deliveryID string) error
	MockBroadcast(ctx context.Context, userID uint64, username string, req dto.InternalMessageMockBroadcastReq) (*dto.InternalMessageMockBroadcastResp, error)
}

type internalMessageService struct {
	repo dao.InternalMessageRepository
	once sync.Once
}

var (
	internalMessageServiceInstance InternalMessageService
	internalMessageServiceOnce     sync.Once
)

func GetInternalMessageService() InternalMessageService {
	internalMessageServiceOnce.Do(func() {
		internalMessageServiceInstance = &internalMessageService{}
	})
	return internalMessageServiceInstance
}

func (s *internalMessageService) initRepo() {
	s.once.Do(func() {
		s.repo = dao.NewInternalMessageRepository(database.GetDB())
	})
}

func (s *internalMessageService) Poll(ctx context.Context, userID uint64, _ dto.InternalMessagePollReq) (*dto.InternalMessagePollResp, error) {
	s.initRepo()
	if userID == 0 {
		return nil, errors.New("userID is required")
	}

	if err := markUserOnline(ctx, userID); err != nil {
		logger.Errorf(nil, "internal message mark online failed: user_id=%d err=%v", userID, err)
	}

	now := time.Now()
	if err := s.repo.RecycleTimeoutClaims(ctx, userID, now, internalMsgMaxRetry); err != nil {
		return nil, err
	}

	rows, err := s.repo.ClaimPendingForUser(ctx, userID, internalMsgPollCount, now, internalMsgAckTimeout)
	if err != nil {
		return nil, err
	}

	items := make([]dto.InternalMessageItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, dto.InternalMessageItem{
			DeliveryID:    r.DeliveryID,
			MessageID:     r.MessageID,
			Title:         r.Title,
			Content:       r.Content,
			MessageType:   r.Type,
			Priority:      r.Priority,
			AckDeadlineAt: r.DeadlineAt.Format("2006-01-02 15:04:05"),
		})
	}
	return &dto.InternalMessagePollResp{Online: true, Items: items}, nil
}

func (s *internalMessageService) Ack(ctx context.Context, userID uint64, deliveryID string) error {
	s.initRepo()
	if userID == 0 {
		return errors.New("userID is required")
	}
	deliveryID = strings.TrimSpace(deliveryID)
	if deliveryID == "" {
		return errors.New("deliveryId is required")
	}
	ok, err := s.repo.AckDelivery(ctx, userID, deliveryID, time.Now())
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("消息不存在或不可确认")
	}
	return nil
}

func (s *internalMessageService) MockBroadcast(ctx context.Context, userID uint64, username string, req dto.InternalMessageMockBroadcastReq) (*dto.InternalMessageMockBroadcastResp, error) {
	s.initRepo()
	if userID == 0 {
		return nil, errors.New("userID is required")
	}

	targetUserIDs := dedupeUint64(req.TargetUserIDs)
	if len(targetUserIDs) == 0 {
		targetUserIDs = listOnlineUserIDs(ctx)
	}
	if len(targetUserIDs) == 0 {
		targetUserIDs = []uint64{userID}
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = internalMsgDefaultTitle
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		content = internalMsgDefaultContent
	}
	msgType := strings.TrimSpace(req.MessageType)
	if msgType == "" {
		msgType = internalMsgDefaultType
	}

	now := time.Now()
	messageID := fmt.Sprintf("IM%d", now.UnixNano())
	message := &model.InternalMessage{
		MessageID:   messageID,
		Title:       title,
		Content:     content,
		MessageType: msgType,
		Priority:    req.Priority,
		CreatedBy:   username,
		UpdatedBy:   username,
	}

	deliveryIDs := make([]string, 0, len(targetUserIDs))
	deliveries := make([]model.InternalMessageDelivery, 0, len(targetUserIDs))
	for i, targetUserID := range targetUserIDs {
		deliveryID := fmt.Sprintf("D%s_%d", messageID, i+1)
		deliveryIDs = append(deliveryIDs, deliveryID)
		deliveries = append(deliveries, model.InternalMessageDelivery{
			DeliveryID: deliveryID,
			MessageID:  messageID,
			UserID:     targetUserID,
			Status:     model.InternalMessageStatusPending,
		})
	}

	if err := s.repo.CreateMessageWithDeliveries(ctx, message, deliveries); err != nil {
		return nil, err
	}

	return &dto.InternalMessageMockBroadcastResp{
		MessageID:     messageID,
		DeliveryCount: len(deliveries),
		TargetUserIDs: targetUserIDs,
		DeliveryIDs:   deliveryIDs,
	}, nil
}

func dedupeUint64(ids []uint64) []uint64 {
	if len(ids) == 0 {
		return nil
	}
	set := make(map[uint64]struct{}, len(ids))
	out := make([]uint64, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if _, ok := set[id]; ok {
			continue
		}
		set[id] = struct{}{}
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func listOnlineUserIDs(ctx context.Context) []uint64 {
	redisClient := database.GetRedis()
	if redisClient == nil {
		return nil
	}
	iter := redisClient.Scan(ctx, 0, "im:online:*", 200).Iterator()
	ids := make([]uint64, 0, 16)
	for iter.Next(ctx) {
		key := iter.Val()
		uidStr := strings.TrimPrefix(key, "im:online:")
		uid, err := strconv.ParseUint(uidStr, 10, 64)
		if err != nil || uid == 0 {
			continue
		}
		ids = append(ids, uid)
	}
	if err := iter.Err(); err != nil {
		logger.Errorf(nil, "scan online users failed: %v", err)
	}
	return dedupeUint64(ids)
}

func markUserOnline(ctx context.Context, userID uint64) error {
	redisClient := database.GetRedis()
	if redisClient == nil {
		return nil
	}
	key := fmt.Sprintf("im:online:%d", userID)
	logger.Infof(nil, "internal message online key: %s", key)
	return redisClient.Set(ctx, key, "1", internalMsgOnlineTTL).Err()
}
