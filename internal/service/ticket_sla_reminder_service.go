package service

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	ticketSlaReminderProcessingTimeout = 5 * time.Minute
	ticketSlaReminderDeliveryTimeout   = 5 * time.Minute
	ticketSlaReminderDeliveryMaxRetry  = 3
	ticketSlaReminderMessageType       = "sla_reminder"
	ticketSlaReminderRetryDelaySecond  = 5 * time.Minute
	ticketSlaReminderRetryDelayLater   = 15 * time.Minute
	ticketSlaReminderErrorMaxLen       = 1024
	ticketSlaReminderTargetTypeCap     = 2
)

type TicketSlaReminderService interface {
	SyncPlansForMatch(ctx context.Context, matchID uint64, operatorID uint64) error
	SyncPlansForTicket(ctx context.Context, ticketID uint64, operatorID uint64) error
	PauseOpenPlansForMatch(ctx context.Context, matchID uint64, pausedAt time.Time) error
	ResumePausedPlansForMatch(ctx context.Context, matchID uint64, resumedAt time.Time) error
	CancelOpenPlansForMatch(ctx context.Context, matchID uint64, reason string) error
	CancelOpenPlansForMetric(ctx context.Context, matchID uint64, metricType string, reason string) error
	ReleaseStale(ctx context.Context, now time.Time, limit int) error
	CompensateMissingPlans(ctx context.Context, limit int) error
	ProcessRunnablePlans(ctx context.Context, now time.Time, limit int, worker string) error
}

type ticketSlaReminderTicketRepository interface {
	FindByID(ctx context.Context, id uint64) (*model.Ticket, error)
}

type ticketSlaReminderMatchRepository interface {
	FindByID(ctx context.Context, id uint64) (*model.TicketSlaMatch, error)
	FindCurrentByTicketID(ctx context.Context, ticketID uint64) (*model.TicketSlaMatch, error)
	ListCurrentMatchedForReminderCompensation(ctx context.Context, afterID uint64, limit int) ([]model.TicketSlaMatch, error)
}

type ticketSlaReminderUserRepository interface {
	FindByIDs(ctx context.Context, ids []uint) ([]model.User, error)
}

type ticketSlaReminderInternalMessageRepository interface {
	CreateMessageWithDeliveries(ctx context.Context, message *model.InternalMessage, deliveries []model.InternalMessageDelivery) error
}

type ticketSlaReminderService struct {
	db                   *gorm.DB
	ticketRepo           ticketSlaReminderTicketRepository
	matchRepo            ticketSlaReminderMatchRepository
	planRepo             dao.TicketSlaReminderPlanRepository
	deliveryRepo         dao.TicketSlaReminderDeliveryRepository
	userRepo             ticketSlaReminderUserRepository
	internalMessageRepo  ticketSlaReminderInternalMessageRepository
	once                 sync.Once
	compensationCursor   uint64
	compensationCursorMu sync.Mutex
}

var (
	ticketSlaReminderServiceInstance TicketSlaReminderService
	ticketSlaReminderServiceOnce     sync.Once
)

func GetTicketSlaReminderService() TicketSlaReminderService {
	ticketSlaReminderServiceOnce.Do(func() {
		ticketSlaReminderServiceInstance = &ticketSlaReminderService{}
	})
	return ticketSlaReminderServiceInstance
}

func (s *ticketSlaReminderService) initRepos() {
	s.once.Do(func() {
		db := s.db
		if db == nil {
			db = database.GetDB()
			s.db = db
		}
		if db == nil {
			return
		}
		if s.ticketRepo == nil {
			s.ticketRepo = dao.NewTicketRepository(db)
		}
		if s.matchRepo == nil {
			s.matchRepo = dao.NewTicketSlaMatchRepository(db)
		}
		if s.planRepo == nil {
			s.planRepo = dao.NewTicketSlaReminderPlanRepository(db)
		}
		if s.deliveryRepo == nil {
			s.deliveryRepo = dao.NewTicketSlaReminderDeliveryRepository(db)
		}
		if s.userRepo == nil {
			s.userRepo = dao.NewUserRepository(db)
		}
		if s.internalMessageRepo == nil {
			s.internalMessageRepo = dao.NewInternalMessageRepository(db)
		}
	})
}

func (s *ticketSlaReminderService) SyncPlansForMatch(ctx context.Context, matchID uint64, operatorID uint64) error {
	if matchID == 0 {
		return nil
	}
	s.initRepos()
	match, err := s.matchRepo.FindByID(ctx, matchID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	return s.syncPlansForLoadedMatch(ctx, match, operatorID)
}

func (s *ticketSlaReminderService) SyncPlansForTicket(ctx context.Context, ticketID uint64, operatorID uint64) error {
	if ticketID == 0 {
		return nil
	}
	s.initRepos()
	match, err := s.matchRepo.FindCurrentByTicketID(ctx, ticketID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	return s.syncPlansForLoadedMatch(ctx, match, operatorID)
}

func (s *ticketSlaReminderService) PauseOpenPlansForMatch(ctx context.Context, matchID uint64, pausedAt time.Time) error {
	if matchID == 0 {
		return nil
	}
	s.initRepos()
	return s.planRepo.PauseOpenByMatchID(ctx, matchID, pausedAt)
}

func (s *ticketSlaReminderService) ResumePausedPlansForMatch(ctx context.Context, matchID uint64, resumedAt time.Time) error {
	if matchID == 0 {
		return nil
	}
	s.initRepos()
	return s.planRepo.ResumePausedByMatchID(ctx, matchID, resumedAt)
}

func (s *ticketSlaReminderService) CancelOpenPlansForMatch(ctx context.Context, matchID uint64, reason string) error {
	if matchID == 0 {
		return nil
	}
	s.initRepos()
	plans, err := s.planRepo.FindOpenByMatchID(ctx, matchID)
	if err != nil {
		return err
	}
	for _, plan := range plans {
		if err := s.deliveryRepo.CancelOpenByPlanID(ctx, plan.ID, reason); err != nil {
			return err
		}
	}
	return s.planRepo.CancelOpenByMatchID(ctx, matchID, reason)
}

func (s *ticketSlaReminderService) CancelOpenPlansForMetric(ctx context.Context, matchID uint64, metricType string, reason string) error {
	if matchID == 0 || strings.TrimSpace(metricType) == "" {
		return nil
	}
	s.initRepos()
	plans, err := s.planRepo.FindOpenByMatchMetric(ctx, matchID, metricType)
	if err != nil {
		return err
	}
	for _, plan := range plans {
		if err := s.deliveryRepo.CancelOpenByPlanID(ctx, plan.ID, reason); err != nil {
			return err
		}
	}
	return s.planRepo.CancelOpenByMatchMetric(ctx, matchID, metricType, reason)
}

func (s *ticketSlaReminderService) ReleaseStale(ctx context.Context, now time.Time, limit int) error {
	if limit <= 0 {
		return nil
	}
	s.initRepos()
	if _, err := s.planRepo.ReleaseStaleProcessing(ctx, now.Add(-ticketSlaReminderProcessingTimeout), limit); err != nil {
		return err
	}
	_, err := s.deliveryRepo.ReleaseStaleSending(ctx, now.Add(-ticketSlaReminderDeliveryTimeout), limit)
	return err
}

func (s *ticketSlaReminderService) CompensateMissingPlans(ctx context.Context, limit int) error {
	if limit <= 0 {
		return nil
	}
	s.initRepos()
	matches, err := s.matchRepo.ListCurrentMatchedForReminderCompensation(ctx, s.getCompensationCursor(), limit)
	if err != nil {
		return err
	}
	if len(matches) == 0 {
		s.setCompensationCursor(0)
		return nil
	}
	for i := range matches {
		match := matches[i]
		if err := s.syncPlansForLoadedMatch(ctx, &match, 0); err != nil {
			logger.Errorf(nil, "补偿SLA提醒计划失败: match_id=%d ticket_id=%d err=%v", match.ID, match.TicketID, err)
			s.setCompensationCursor(match.ID)
			continue
		}
		s.setCompensationCursor(match.ID)
	}
	return nil
}

func (s *ticketSlaReminderService) getCompensationCursor() uint64 {
	s.compensationCursorMu.Lock()
	defer s.compensationCursorMu.Unlock()
	return s.compensationCursor
}

func (s *ticketSlaReminderService) setCompensationCursor(cursor uint64) {
	s.compensationCursorMu.Lock()
	defer s.compensationCursorMu.Unlock()
	s.compensationCursor = cursor
}

func (s *ticketSlaReminderService) ProcessRunnablePlans(ctx context.Context, now time.Time, limit int, worker string) error {
	if limit <= 0 {
		return nil
	}
	s.initRepos()
	if worker == "" {
		worker = "sla-reminder"
	}
	plans, err := s.planRepo.ClaimRunnable(ctx, limit, worker, now)
	if err != nil {
		return err
	}
	for i := range plans {
		plan := plans[i]
		if err := s.processClaimedPlan(ctx, &plan, now, worker); err != nil {
			if errors.Is(err, dao.ErrConcurrentStateChanged) {
				continue
			}
			logger.Errorf(nil, "处理SLA提醒计划失败: plan_id=%d ticket_id=%d err=%v", plan.ID, plan.TicketID, err)
			nextRunAt := now.Add(time.Duration(plan.Attempts+1) * time.Minute)
			if markErr := s.planRepo.MarkRetry(ctx, plan.ID, truncateReminderError(err), nextRunAt); markErr != nil {
				logger.Errorf(nil, "标记SLA提醒计划重试失败: plan_id=%d err=%v", plan.ID, markErr)
			}
		}
	}
	return nil
}

func (s *ticketSlaReminderService) syncPlansForLoadedMatch(ctx context.Context, match *model.TicketSlaMatch, operatorID uint64) error {
	if match == nil {
		return nil
	}
	if !isCurrentMatchedTicketSla(match) {
		reason := model.TicketSlaReminderCancelReasonMatchUnmatched
		if match.RoundStatus != model.TicketSlaRoundStatusActive || match.CurrentTicketKey == nil || *match.CurrentTicketKey != match.TicketID {
			reason = model.TicketSlaReminderCancelReasonMatchSuperseded
		}
		return s.CancelOpenPlansForMatch(ctx, match.ID, reason)
	}

	var ruleSnapshot ticketSlaRuleSnapshot
	if len(match.RuleSnapshotJSON) > 0 {
		if err := json.Unmarshal(match.RuleSnapshotJSON, &ruleSnapshot); err != nil {
			return fmt.Errorf("解析SLA规则快照失败: %w", err)
		}
	}
	var reminderConfig dto.SlaReminderConfigDTO
	if len(ruleSnapshot.ReminderConfigJSON) > 0 {
		if err := json.Unmarshal(ruleSnapshot.ReminderConfigJSON, &reminderConfig); err != nil {
			return fmt.Errorf("解析SLA提醒配置失败: %w", err)
		}
	}

	now := time.Now()
	plans := make([]model.TicketSlaReminderPlan, 0, len(reminderConfig.FirstResponse)+len(reminderConfig.Handling))
	firstPlans, err := s.buildPlansForMetric(
		ctx,
		match,
		model.TicketSlaReminderMetricFirstResponse,
		match.FirstResponseStartAt,
		match.FirstResponseDueAt,
		match.FirstResponseFinishedAt,
		match.FirstResponseFinalStatus,
		match.FirstResponsePausedSeconds,
		match.FirstResponsePausedAt,
		reminderConfig.FirstResponse,
		operatorID,
		now,
	)
	if err != nil {
		return err
	}
	handlingPlans, err := s.buildPlansForMetric(
		ctx,
		match,
		model.TicketSlaReminderMetricHandling,
		match.HandlingStartAt,
		match.HandlingDueAt,
		match.HandlingFinishedAt,
		match.HandlingFinalStatus,
		match.HandlingPausedSeconds,
		match.HandlingPausedAt,
		reminderConfig.Handling,
		operatorID,
		now,
	)
	if err != nil {
		return err
	}
	plans = append(plans, firstPlans...)
	plans = append(plans, handlingPlans...)
	return s.planRepo.CreateBatchIgnoreDuplicate(ctx, plans)
}

func (s *ticketSlaReminderService) buildPlansForMetric(
	ctx context.Context,
	match *model.TicketSlaMatch,
	metricType string,
	startAt *time.Time,
	dueAt *time.Time,
	finishedAt *time.Time,
	finalStatus *string,
	pausedSeconds int,
	pausedAt *time.Time,
	nodes []dto.SlaReminderNodeDTO,
	operatorID uint64,
	now time.Time,
) ([]model.TicketSlaReminderPlan, error) {
	if finishedAt != nil || finalStatus != nil {
		return nil, s.CancelOpenPlansForMetric(ctx, match.ID, metricType, model.TicketSlaReminderCancelReasonMetricFinished)
	}
	if startAt == nil || dueAt == nil {
		openPlans, err := s.planRepo.FindOpenByMatchMetric(ctx, match.ID, metricType)
		if err != nil {
			return nil, err
		}
		if len(openPlans) > 0 {
			return nil, s.CancelOpenPlansForMetric(ctx, match.ID, metricType, model.TicketSlaReminderCancelReasonMetricNotStarted)
		}
		return nil, nil
	}

	plans := make([]model.TicketSlaReminderPlan, 0, len(nodes))
	for i, node := range nodes {
		offsetSeconds, scheduledAt, ok := reminderScheduleFromNode(*dueAt, node)
		if !ok {
			continue
		}
		effectiveScheduledAt := scheduledAt.Add(time.Duration(pausedSeconds) * time.Second)
		status := model.TicketSlaReminderPlanStatusPending
		nextRunAt := effectiveScheduledAt
		var planPausedAt *time.Time
		if pausedAt != nil {
			status = model.TicketSlaReminderPlanStatusPaused
			pausedCopy := *pausedAt
			planPausedAt = &pausedCopy
		}
		plan := model.TicketSlaReminderPlan{
			TicketID:             match.TicketID,
			TicketNo:             match.TicketNo,
			SlaMatchID:           match.ID,
			SlaRuleID:            match.SlaRuleID,
			SlaRuleVersion:       match.SlaRuleVersion,
			MetricType:           metricType,
			ReminderIndex:        i,
			RemindType:           node.RemindType,
			OffsetSeconds:        offsetSeconds,
			BaseDueAt:            *dueAt,
			BaseScheduledAt:      scheduledAt,
			ScheduledAt:          effectiveScheduledAt,
			TargetTypesJSON:      marshalReminderRaw(node.TargetTypes),
			SpecifiedUserIDsJSON: marshalReminderRaw(node.SpecifiedUserIDs),
			ChannelsJSON:         marshalReminderRaw(node.Channels),
			Status:               status,
			PausedAt:             planPausedAt,
			NextRunAt:            nextRunAt,
			CreatedBy:            ptrUint64(operatorID),
			UpdatedBy:            ptrUint64(operatorID),
			CreatedAt:            now,
			UpdatedAt:            now,
		}
		plans = append(plans, plan)
	}
	return plans, nil
}

func (s *ticketSlaReminderService) processClaimedPlan(ctx context.Context, plan *model.TicketSlaReminderPlan, now time.Time, worker string) error {
	ticket, err := s.ticketRepo.FindByID(ctx, plan.TicketID)
	if err != nil {
		return err
	}
	currentMatch, err := s.matchRepo.FindCurrentByTicketID(ctx, plan.TicketID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return s.cancelPlan(ctx, plan.ID, model.TicketSlaReminderCancelReasonMatchSuperseded)
		}
		return err
	}
	if ticket.Status == model.TicketStatusClosed {
		return s.cancelPlan(ctx, plan.ID, model.TicketSlaReminderCancelReasonTicketClosed)
	}
	if currentMatch.ID != plan.SlaMatchID {
		return s.cancelPlan(ctx, plan.ID, model.TicketSlaReminderCancelReasonMatchSuperseded)
	}
	if !isCurrentMatchedTicketSla(currentMatch) {
		return s.cancelPlan(ctx, plan.ID, model.TicketSlaReminderCancelReasonMatchUnmatched)
	}
	if isMetricFinished(currentMatch, plan.MetricType) {
		return s.cancelPlan(ctx, plan.ID, model.TicketSlaReminderCancelReasonMetricFinished)
	}
	latestPlan, err := s.planRepo.FindByID(ctx, plan.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	if latestPlan == nil || latestPlan.Status != model.TicketSlaReminderPlanStatusProcessing {
		return nil
	}
	if latestPlan.ScheduledAt.After(now) {
		return s.planRepo.MarkRetry(ctx, latestPlan.ID, "scheduled_at changed", latestPlan.ScheduledAt)
	}
	plan = latestPlan

	if pausedAt := currentMetricPausedAt(currentMatch, plan.MetricType); pausedAt != nil || ticket.Status == model.TicketStatusSuspended {
		if pausedAt == nil {
			pausedCopy := now
			pausedAt = &pausedCopy
		}
		return s.planRepo.MarkPaused(ctx, plan.ID, *pausedAt)
	}
	if plan.RemindType == dto.SlaReminderTypeBeforeDue && !now.Before(reminderEffectiveDueAt(plan)) {
		return s.cancelPlan(ctx, plan.ID, model.TicketSlaReminderCancelReasonReminderExpired)
	}

	deliveries, err := s.ensureDeliveries(ctx, plan, ticket)
	if err != nil {
		return err
	}
	if len(deliveries) == 0 {
		return s.cancelPlan(ctx, plan.ID, model.TicketSlaReminderCancelReasonNoReceivers)
	}

	nextRetryAt, allSent, err := s.processDeliveries(ctx, plan, deliveries, now, worker)
	if err != nil {
		if errors.Is(err, dao.ErrConcurrentStateChanged) {
			return nil
		}
		return err
	}
	if allSent {
		return ignoreConcurrentStateChanged(s.planRepo.MarkSent(ctx, plan.ID, now))
	}
	if !nextRetryAt.IsZero() {
		return ignoreConcurrentStateChanged(s.planRepo.MarkRetry(ctx, plan.ID, "delivery pending retry", nextRetryAt))
	}
	return ignoreConcurrentStateChanged(s.planRepo.MarkFailed(ctx, plan.ID, "all deliveries failed"))
}

func (s *ticketSlaReminderService) ensureDeliveries(ctx context.Context, plan *model.TicketSlaReminderPlan, ticket *model.Ticket) ([]model.TicketSlaReminderDelivery, error) {
	existing, err := s.deliveryRepo.ListByPlanID(ctx, plan.ID)
	if err != nil {
		return nil, err
	}

	channels, err := decodeReminderStringSlice(plan.ChannelsJSON)
	if err != nil {
		return nil, err
	}
	if !containsReminderString(channels, dto.SlaReminderChannelInternalMessage) {
		return nil, nil
	}
	receivers, err := s.resolveReminderReceivers(ctx, plan, ticket)
	if err != nil {
		return nil, err
	}
	if len(receivers) == 0 {
		if err := s.cancelObsoleteCurrentHandlerDeliveries(ctx, existing, nil); err != nil {
			return nil, err
		}
		return nil, nil
	}

	now := time.Now()
	desiredRows := make(map[string]model.TicketSlaReminderDelivery, len(receivers))
	desiredReceiverIDs := make(map[uint64]struct{}, len(receivers))
	for _, receiver := range receivers {
		row := buildReminderDeliveryRow(plan, receiver, now)
		desiredRows[row.IdempotencyKey] = row
		desiredReceiverIDs[receiver.UserID] = struct{}{}
	}
	if err := s.cancelObsoleteCurrentHandlerDeliveries(ctx, existing, desiredReceiverIDs); err != nil {
		return nil, err
	}

	existingActiveKeys := make(map[string]struct{}, len(existing))
	for _, delivery := range existing {
		if delivery.Channel != dto.SlaReminderChannelInternalMessage || delivery.Status == model.TicketSlaReminderDeliveryStatusCanceled {
			continue
		}
		existingActiveKeys[delivery.IdempotencyKey] = struct{}{}
	}

	rows := make([]model.TicketSlaReminderDelivery, 0, len(desiredRows))
	for key, row := range desiredRows {
		if _, ok := existingActiveKeys[key]; ok {
			continue
		}
		rows = append(rows, row)
	}
	if err := s.deliveryRepo.CreateBatchIgnoreDuplicate(ctx, rows); err != nil {
		return nil, err
	}
	created, err := s.deliveryRepo.ListByPlanID(ctx, plan.ID)
	if err != nil {
		return nil, err
	}
	return filterActiveReminderDeliveries(created), nil
}

func (s *ticketSlaReminderService) cancelObsoleteCurrentHandlerDeliveries(ctx context.Context, existing []model.TicketSlaReminderDelivery, desiredReceiverIDs map[uint64]struct{}) error {
	for _, delivery := range existing {
		if delivery.Channel != dto.SlaReminderChannelInternalMessage {
			continue
		}
		if !isOpenReminderDeliveryStatus(delivery.Status) {
			continue
		}
		if !containsReminderTargetType(delivery.TargetType, dto.SlaReminderTargetCurrentHandler) {
			continue
		}
		if _, ok := desiredReceiverIDs[delivery.ReceiverID]; ok {
			continue
		}
		if err := s.deliveryRepo.MarkCanceled(ctx, delivery.ID, model.TicketSlaReminderDeliveryCancelReasonReceiverChanged); err != nil {
			if errors.Is(err, dao.ErrConcurrentStateChanged) {
				continue
			}
			return err
		}
	}
	return nil
}

func (s *ticketSlaReminderService) resolveReminderReceivers(ctx context.Context, plan *model.TicketSlaReminderPlan, ticket *model.Ticket) ([]ticketSlaReminderReceiver, error) {
	targetTypes, err := decodeReminderStringSlice(plan.TargetTypesJSON)
	if err != nil {
		return nil, err
	}
	specifiedUserIDs, err := decodeReminderUint64Slice(plan.SpecifiedUserIDsJSON)
	if err != nil {
		return nil, err
	}

	receiverTargets := make(map[uint64]map[string]struct{})
	addReceiverTarget := func(userID uint64, targetType string) {
		if userID == 0 || targetType == "" {
			return
		}
		if receiverTargets[userID] == nil {
			receiverTargets[userID] = make(map[string]struct{})
		}
		receiverTargets[userID][targetType] = struct{}{}
	}
	if containsReminderString(targetTypes, dto.SlaReminderTargetCurrentHandler) && ticket != nil {
		addReceiverTarget(ticket.AssigneeID, dto.SlaReminderTargetCurrentHandler)
	}
	if containsReminderString(targetTypes, dto.SlaReminderTargetSpecifiedUser) {
		for _, userID := range specifiedUserIDs {
			addReceiverTarget(userID, dto.SlaReminderTargetSpecifiedUser)
		}
	}
	if len(receiverTargets) == 0 {
		return nil, nil
	}

	userIDs := make([]uint, 0, len(receiverTargets))
	for userID := range receiverTargets {
		if userID > uint64(^uint(0)) {
			continue
		}
		userIDs = append(userIDs, uint(userID))
	}
	users, err := s.userRepo.FindByIDs(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	userNames := make(map[uint64]string, len(users))
	for _, user := range users {
		name := strings.TrimSpace(user.Nickname)
		if name == "" {
			name = strings.TrimSpace(user.Username)
		}
		userNames[uint64(user.ID)] = name
	}

	ids := make([]uint64, 0, len(receiverTargets))
	for userID := range receiverTargets {
		if _, ok := userNames[userID]; ok || hasTarget(receiverTargets[userID], dto.SlaReminderTargetCurrentHandler) {
			ids = append(ids, userID)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	receivers := make([]ticketSlaReminderReceiver, 0, len(ids))
	for _, userID := range ids {
		name := userNames[userID]
		if name == "" && ticket != nil && userID == ticket.AssigneeID {
			name = ticket.AssigneeName
		}
		receivers = append(receivers, ticketSlaReminderReceiver{
			UserID:     userID,
			UserName:   name,
			TargetType: joinReminderTargetTypes(receiverTargets[userID]),
		})
	}
	return receivers, nil
}

func (s *ticketSlaReminderService) processDeliveries(ctx context.Context, plan *model.TicketSlaReminderPlan, deliveries []model.TicketSlaReminderDelivery, now time.Time, worker string) (time.Time, bool, error) {
	allSent := true
	var nextRetryAt time.Time
	for i := range deliveries {
		delivery := deliveries[i]
		switch delivery.Status {
		case model.TicketSlaReminderDeliveryStatusSent:
			continue
		case model.TicketSlaReminderDeliveryStatusCanceled:
			continue
		case model.TicketSlaReminderDeliveryStatusFailed:
			allSent = false
			continue
		}

		if delivery.NextRetryAt != nil && delivery.NextRetryAt.After(now) {
			allSent = false
			nextRetryAt = minNonZeroTime(nextRetryAt, *delivery.NextRetryAt)
			continue
		}
		if err := s.deliveryRepo.MarkSending(ctx, delivery.ID, worker, now); err != nil {
			if errors.Is(err, dao.ErrConcurrentStateChanged) {
				return time.Time{}, false, dao.ErrConcurrentStateChanged
			}
			return time.Time{}, false, err
		}
		if err := s.sendInternalMessageDelivery(ctx, plan, &delivery, now); err != nil {
			if errors.Is(err, dao.ErrConcurrentStateChanged) {
				return time.Time{}, false, dao.ErrConcurrentStateChanged
			}
			allSent = false
			if delivery.RetryCount >= ticketSlaReminderDeliveryMaxRetry {
				if markErr := s.deliveryRepo.MarkFailed(ctx, delivery.ID, truncateReminderError(err)); markErr != nil {
					if errors.Is(markErr, dao.ErrConcurrentStateChanged) {
						return time.Time{}, false, dao.ErrConcurrentStateChanged
					}
					return time.Time{}, false, markErr
				}
				continue
			}
			retryAt := s.nextDeliveryRetryAt(now, delivery.RetryCount)
			nextRetryAt = minNonZeroTime(nextRetryAt, retryAt)
			if markErr := s.deliveryRepo.MarkRetry(ctx, delivery.ID, truncateReminderError(err), retryAt); markErr != nil {
				if errors.Is(markErr, dao.ErrConcurrentStateChanged) {
					return time.Time{}, false, dao.ErrConcurrentStateChanged
				}
				return time.Time{}, false, markErr
			}
			continue
		}
	}
	return nextRetryAt, allSent, nil
}

func (s *ticketSlaReminderService) sendInternalMessageDelivery(ctx context.Context, plan *model.TicketSlaReminderPlan, delivery *model.TicketSlaReminderDelivery, now time.Time) error {
	message, internalDelivery := buildTicketSlaInternalMessage(plan, delivery, now)
	if s.db != nil {
		return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := lockProcessingReminderPlanForSend(ctx, tx, plan.ID); err != nil {
				return err
			}
			messageRepo := dao.NewInternalMessageRepository(tx)
			deliveryRepo := dao.NewTicketSlaReminderDeliveryRepository(tx)
			if err := messageRepo.CreateMessageWithDeliveries(ctx, message, []model.InternalMessageDelivery{internalDelivery}); err != nil {
				return err
			}
			return deliveryRepo.MarkSent(ctx, delivery.ID, now)
		})
	}
	if s.internalMessageRepo == nil {
		return errors.New("internal message repository is nil")
	}
	if err := s.internalMessageRepo.CreateMessageWithDeliveries(ctx, message, []model.InternalMessageDelivery{internalDelivery}); err != nil {
		return err
	}
	return s.deliveryRepo.MarkSent(ctx, delivery.ID, now)
}

func lockProcessingReminderPlanForSend(ctx context.Context, tx *gorm.DB, planID uint64) error {
	var plan model.TicketSlaReminderPlan
	err := tx.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Select("id").
		Where("id = ? AND status = ? AND is_deleted = 0", planID, model.TicketSlaReminderPlanStatusProcessing).
		First(&plan).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dao.ErrConcurrentStateChanged
	}
	return err
}

func (s *ticketSlaReminderService) cancelPlan(ctx context.Context, planID uint64, reason string) error {
	if err := s.deliveryRepo.CancelOpenByPlanID(ctx, planID, reason); err != nil {
		return err
	}
	return ignoreConcurrentStateChanged(s.planRepo.MarkCanceled(ctx, planID, reason))
}

func ignoreConcurrentStateChanged(err error) error {
	if errors.Is(err, dao.ErrConcurrentStateChanged) {
		return nil
	}
	return err
}

func (s *ticketSlaReminderService) nextDeliveryRetryAt(now time.Time, retryCount int) time.Time {
	switch retryCount {
	case 0:
		return now.Add(1 * time.Minute)
	case 1:
		return now.Add(ticketSlaReminderRetryDelaySecond)
	default:
		return now.Add(ticketSlaReminderRetryDelayLater)
	}
}

type ticketSlaReminderReceiver struct {
	UserID     uint64
	UserName   string
	TargetType string
}

func buildReminderDeliveryRow(plan *model.TicketSlaReminderPlan, receiver ticketSlaReminderReceiver, now time.Time) model.TicketSlaReminderDelivery {
	return model.TicketSlaReminderDelivery{
		TicketID:       plan.TicketID,
		TicketNo:       plan.TicketNo,
		SlaMatchID:     plan.SlaMatchID,
		ReminderPlanID: plan.ID,
		MetricType:     plan.MetricType,
		ReminderIndex:  plan.ReminderIndex,
		Channel:        dto.SlaReminderChannelInternalMessage,
		TargetType:     receiver.TargetType,
		ReceiverID:     receiver.UserID,
		ReceiverName:   receiver.UserName,
		IdempotencyKey: reminderDeliveryIdempotencyKey(plan, receiver.UserID),
		Status:         model.TicketSlaReminderDeliveryStatusPending,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

func reminderDeliveryIdempotencyKey(plan *model.TicketSlaReminderPlan, receiverID uint64) string {
	return fmt.Sprintf("sla:%d:%s:%d:%s:%d", plan.SlaMatchID, plan.MetricType, plan.ReminderIndex, dto.SlaReminderChannelInternalMessage, receiverID)
}

func reminderEffectiveDueAt(plan *model.TicketSlaReminderPlan) time.Time {
	if plan == nil {
		return time.Time{}
	}
	if !plan.ScheduledAt.IsZero() {
		return plan.ScheduledAt.Add(-time.Duration(plan.OffsetSeconds) * time.Second)
	}
	return plan.BaseDueAt
}

func filterActiveReminderDeliveries(deliveries []model.TicketSlaReminderDelivery) []model.TicketSlaReminderDelivery {
	rows := make([]model.TicketSlaReminderDelivery, 0, len(deliveries))
	for _, delivery := range deliveries {
		if delivery.Status == model.TicketSlaReminderDeliveryStatusCanceled {
			continue
		}
		rows = append(rows, delivery)
	}
	return rows
}

func isOpenReminderDeliveryStatus(status string) bool {
	return status == model.TicketSlaReminderDeliveryStatusPending ||
		status == model.TicketSlaReminderDeliveryStatusSending
}

func reminderScheduleFromNode(dueAt time.Time, node dto.SlaReminderNodeDTO) (int, time.Time, bool) {
	totalSeconds := reminderOffsetSeconds(node.Offset)
	switch node.RemindType {
	case dto.SlaReminderTypeBeforeDue:
		if totalSeconds <= 0 {
			return 0, time.Time{}, false
		}
		offsetSeconds := -totalSeconds
		return offsetSeconds, dueAt.Add(time.Duration(offsetSeconds) * time.Second), true
	case dto.SlaReminderTypeAtDue:
		if totalSeconds != 0 {
			return 0, time.Time{}, false
		}
		return 0, dueAt, true
	case dto.SlaReminderTypeAfterDue:
		if totalSeconds <= 0 {
			return 0, time.Time{}, false
		}
		return totalSeconds, dueAt.Add(time.Duration(totalSeconds) * time.Second), true
	default:
		return 0, time.Time{}, false
	}
}

func reminderOffsetSeconds(offset dto.SlaReminderOffsetDTO) int {
	return offset.Days*24*3600 + offset.Hours*3600 + offset.Minutes*60
}

func isCurrentMatchedTicketSla(match *model.TicketSlaMatch) bool {
	return match != nil &&
		match.CurrentTicketKey != nil &&
		*match.CurrentTicketKey == match.TicketID &&
		match.RoundStatus == model.TicketSlaRoundStatusActive &&
		match.MatchStatus == model.TicketSlaMatchStatusMatched
}

func isMetricFinished(match *model.TicketSlaMatch, metricType string) bool {
	if match == nil {
		return false
	}
	switch metricType {
	case model.TicketSlaReminderMetricFirstResponse:
		return match.FirstResponseFinishedAt != nil || match.FirstResponseFinalStatus != nil
	case model.TicketSlaReminderMetricHandling:
		return match.HandlingFinishedAt != nil || match.HandlingFinalStatus != nil
	default:
		return false
	}
}

func currentMetricPausedAt(match *model.TicketSlaMatch, metricType string) *time.Time {
	if match == nil {
		return nil
	}
	switch metricType {
	case model.TicketSlaReminderMetricFirstResponse:
		return match.FirstResponsePausedAt
	case model.TicketSlaReminderMetricHandling:
		return match.HandlingPausedAt
	default:
		return nil
	}
}

func buildTicketSlaInternalMessage(plan *model.TicketSlaReminderPlan, delivery *model.TicketSlaReminderDelivery, now time.Time) (*model.InternalMessage, model.InternalMessageDelivery) {
	messageID := "sla_" + sha1Hex(delivery.IdempotencyKey)[:32]
	deliveryID := "sla_d_" + sha1Hex(delivery.IdempotencyKey)[:30]
	title := "SLA提醒"
	content := buildTicketSlaReminderContent(plan)
	message := &model.InternalMessage{
		MessageID:   messageID,
		Title:       title,
		Content:     content,
		MessageType: ticketSlaReminderMessageType,
		Priority:    1,
		BizKey:      delivery.IdempotencyKey,
		CreatedBy:   "0",
		UpdatedBy:   "0",
		IsEnabled:   1,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	internalDelivery := model.InternalMessageDelivery{
		DeliveryID: deliveryID,
		MessageID:  messageID,
		UserID:     delivery.ReceiverID,
		Status:     model.InternalMessageStatusPending,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	return message, internalDelivery
}

func buildTicketSlaReminderContent(plan *model.TicketSlaReminderPlan) string {
	metricName := "处理SLA"
	if plan.MetricType == model.TicketSlaReminderMetricFirstResponse {
		metricName = "首响SLA"
	}
	action := "已到期"
	switch plan.RemindType {
	case dto.SlaReminderTypeBeforeDue:
		action = "即将到期"
	case dto.SlaReminderTypeAfterDue:
		action = "已超时"
	}
	return fmt.Sprintf("工单 %s 的%s%s，请及时处理。", plan.TicketNo, metricName, action)
}

func marshalReminderRaw(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage("[]")
	}
	return b
}

func decodeReminderStringSlice(raw json.RawMessage) ([]string, error) {
	if len(raw) == 0 {
		return []string{}, nil
	}
	var values []string
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, err
	}
	return values, nil
}

func decodeReminderUint64Slice(raw json.RawMessage) ([]uint64, error) {
	if len(raw) == 0 {
		return []uint64{}, nil
	}
	var values []uint64
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, err
	}
	return values, nil
}

func containsReminderString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func containsReminderTargetType(value string, target string) bool {
	for _, item := range strings.Split(value, ",") {
		if strings.TrimSpace(item) == target {
			return true
		}
	}
	return false
}

func hasTarget(values map[string]struct{}, target string) bool {
	_, ok := values[target]
	return ok
}

func joinReminderTargetTypes(values map[string]struct{}) string {
	ordered := make([]string, 0, ticketSlaReminderTargetTypeCap)
	for _, target := range []string{dto.SlaReminderTargetCurrentHandler, dto.SlaReminderTargetSpecifiedUser} {
		if _, ok := values[target]; ok {
			ordered = append(ordered, target)
		}
	}
	return strings.Join(ordered, ",")
}

func minNonZeroTime(current time.Time, candidate time.Time) time.Time {
	if candidate.IsZero() {
		return current
	}
	if current.IsZero() || candidate.Before(current) {
		return candidate
	}
	return current
}

func sha1Hex(value string) string {
	sum := sha1.Sum([]byte(value))
	return hex.EncodeToString(sum[:])
}

func truncateReminderError(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if len(msg) <= ticketSlaReminderErrorMaxLen {
		return msg
	}
	return msg[:ticketSlaReminderErrorMaxLen]
}
