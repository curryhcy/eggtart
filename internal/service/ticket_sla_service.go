package service

import (
	"context"
	"encoding/json"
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

	"gorm.io/gorm"
)

const (
	ticketSlaRoundInitial      = 1
	ticketSlaTaskMaxAttempts   = 3
	ticketSlaProcessingTimeout = 5 * time.Minute
	ticketSlaJSONNullLiteral   = "null"
)

type TicketSlaService interface {
	EnqueueInitialMatch(ctx context.Context, ticket *model.Ticket, taskSource string, operatorID uint64) error
	EnqueuePriorityUpgradeRematch(ctx context.Context, ticket *model.Ticket, fromPriority int, toPriority int, taskSource string, operatorID uint64) error
	EnqueueReactivationMatch(ctx context.Context, ticket *model.Ticket, activatedAt time.Time, taskSource string, operatorID uint64) error
	EnqueueReactivationMatchInTx(ctx context.Context, tx *gorm.DB, ticket *model.Ticket, activatedAt time.Time, taskSource string, operatorID uint64) (uint64, error)
	CancelSupersededMatchReminders(ctx context.Context, matchID uint64)
	ProcessPendingTasks(ctx context.Context, limit int, worker string) error
	CompensateMissingInitialTasks(ctx context.Context, limit int) error
	CompensateMissingRematchTasks(ctx context.Context, limit int) error
	RefreshTimelineForTicket(ctx context.Context, ticket *model.Ticket, operatorID uint64) error
	MarkSuspended(ctx context.Context, ticket *model.Ticket, at time.Time, operatorID uint64) error
	MarkResumed(ctx context.Context, ticket *model.Ticket, at time.Time, operatorID uint64) error
	MarkClosed(ctx context.Context, ticket *model.Ticket, at time.Time, operatorID uint64) error
	LoadCurrentMatchesByTicketIDs(ctx context.Context, ticketIDs []uint64) (map[uint64]*model.TicketSlaMatch, error)
	LoadLatestTasksByTicketIDs(ctx context.Context, ticketIDs []uint64) (map[uint64]*model.TicketSlaMatchTask, error)
	BuildDisplayStatuses(ticket *model.Ticket, match *model.TicketSlaMatch, task *model.TicketSlaMatchTask, now time.Time) (current string, overall string)
}

type ticketSlaService struct {
	db            *gorm.DB
	ticketRepo    dao.TicketRepository
	ruleRepo      dao.SlaRuleRepository
	matchTaskRepo dao.TicketSlaMatchTaskRepository
	matchRepo     dao.TicketSlaMatchRepository
	reminderSvc   TicketSlaReminderService
	once          sync.Once
}

var (
	ticketSlaServiceInstance TicketSlaService
	ticketSlaServiceOnce     sync.Once
)

func GetTicketSlaService() TicketSlaService {
	ticketSlaServiceOnce.Do(func() {
		ticketSlaServiceInstance = &ticketSlaService{}
	})
	return ticketSlaServiceInstance
}

func (s *ticketSlaService) initRepos() {
	s.once.Do(func() {
		db := database.GetDB()
		s.db = db
		s.ticketRepo = dao.NewTicketRepository(db)
		s.ruleRepo = dao.NewSlaRuleRepository(db)
		s.matchTaskRepo = dao.NewTicketSlaMatchTaskRepository(db)
		s.matchRepo = dao.NewTicketSlaMatchRepository(db)
		s.reminderSvc = GetTicketSlaReminderService()
	})
}

type ticketSlaTicketSnapshot struct {
	ID              uint64     `json:"id"`
	TicketNo        string     `json:"ticket_no"`
	RoundStartedAt  *time.Time `json:"round_started_at,omitempty"`
	BusinessType    string     `json:"business_type"`
	Source          int        `json:"source"`
	Category1       string     `json:"category_1"`
	Category2       string     `json:"category_2"`
	ComplaintSource string     `json:"complaint_source"`
	Initiator       int        `json:"initiator"`
	PriorityLevel   int        `json:"priority_level"`
	Status          int        `json:"status"`
	CreatedAt       time.Time  `json:"created_at"`
	FirstAssignTime *time.Time `json:"first_assign_time,omitempty"`
	FirstHandleTime *time.Time `json:"first_handle_time,omitempty"`
	CloseTime       *time.Time `json:"close_time,omitempty"`
}

type ticketSlaRuleSnapshot struct {
	ID                           uint64          `json:"id"`
	RuleName                     string          `json:"rule_name"`
	Priority                     int             `json:"priority"`
	Urgency                      int8            `json:"urgency"`
	Version                      int             `json:"version"`
	ConditionsJSON               json.RawMessage `json:"conditions_json,omitempty"`
	OverallDurationSeconds       int             `json:"overall_duration_seconds"`
	FirstResponseDurationSeconds int             `json:"first_response_duration_seconds"`
	HandlingDurationSeconds      int             `json:"handling_duration_seconds"`
	ReminderConfigJSON           json.RawMessage `json:"reminder_config_json,omitempty"`
}

func (s *ticketSlaService) EnqueueInitialMatch(ctx context.Context, ticket *model.Ticket, taskSource string, operatorID uint64) error {
	if ticket == nil || !ticket.SlaApplicable {
		return nil
	}
	s.initRepos()

	ticketSnapshotJSON, candidateRulesJSON, err := s.buildMatchTaskSnapshots(ctx, ticket, nil)
	if err != nil {
		return err
	}

	now := time.Now()
	toPriority := int8(ticket.PriorityLevel)
	task := &model.TicketSlaMatchTask{
		TicketID:                   uint64(ticket.ID),
		TicketNo:                   ticket.TicketNo,
		TaskType:                   model.TicketSlaTaskTypeInitialMatch,
		Status:                     model.TicketSlaTaskStatusPending,
		TaskSource:                 taskSource,
		IdempotencyKey:             fmt.Sprintf("ticket:%d:%s:round:%d", ticket.ID, model.TicketSlaTaskTypeInitialMatch, ticketSlaRoundInitial),
		SlaRound:                   ticketSlaRoundInitial,
		MatchPriority:              int8(ticket.PriorityLevel),
		TicketSnapshotJSON:         ticketSnapshotJSON,
		CandidateRulesSnapshotJSON: candidateRulesJSON,
		ToPriorityLevel:            &toPriority,
		NextRunAt:                  now,
		CreatedAt:                  now,
		UpdatedAt:                  now,
	}
	if err := s.matchTaskRepo.Create(ctx, task); err != nil {
		if isDuplicateKeyError(err) {
			// A duplicate non-failed task is already a valid idempotent result.
			_, reviveErr := s.matchTaskRepo.ReviveFailedByIdempotencyKey(ctx, task.IdempotencyKey, now)
			return reviveErr
		}
		return err
	}
	return nil
}

func (s *ticketSlaService) EnqueuePriorityUpgradeRematch(ctx context.Context, ticket *model.Ticket, fromPriority int, toPriority int, taskSource string, operatorID uint64) error {
	if ticket == nil || !ticket.SlaApplicable {
		return nil
	}
	if taskSource == "" {
		taskSource = "normal"
	}
	if toPriority <= fromPriority {
		return nil
	}
	if ticket.Status == model.TicketStatusClosed {
		return nil
	}
	s.initRepos()

	current, err := s.matchRepo.FindCurrentByTicketID(ctx, uint64(ticket.ID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}

	roundStartedAt := current.RoundStartedAt
	ticketSnapshotJSON, candidateRulesJSON, err := s.buildMatchTaskSnapshots(ctx, ticket, &roundStartedAt)
	if err != nil {
		return err
	}

	now := time.Now()
	from := int8(fromPriority)
	to := int8(toPriority)
	currentMatchID := current.ID
	task := &model.TicketSlaMatchTask{
		TicketID:                   uint64(ticket.ID),
		TicketNo:                   ticket.TicketNo,
		TaskType:                   model.TicketSlaTaskTypePriorityUpgradeRematch,
		Status:                     model.TicketSlaTaskStatusPending,
		TaskSource:                 taskSource,
		IdempotencyKey:             fmt.Sprintf("ticket:%d:%s:match:%d:to:%d", ticket.ID, model.TicketSlaTaskTypePriorityUpgradeRematch, current.ID, toPriority),
		SlaRound:                   current.SlaRound + 1,
		MatchPriority:              int8(ticket.PriorityLevel),
		TicketSnapshotJSON:         ticketSnapshotJSON,
		CandidateRulesSnapshotJSON: candidateRulesJSON,
		FromPriorityLevel:          &from,
		ToPriorityLevel:            &to,
		CurrentMatchID:             &currentMatchID,
		NextRunAt:                  now,
		CreatedAt:                  now,
		UpdatedAt:                  now,
	}
	if err := s.matchTaskRepo.Create(ctx, task); err != nil {
		if isDuplicateKeyError(err) {
			// A duplicate non-failed task is already a valid idempotent result.
			_, reviveErr := s.matchTaskRepo.ReviveFailedByIdempotencyKey(ctx, task.IdempotencyKey, now)
			return reviveErr
		}
		return err
	}
	return nil
}

func (s *ticketSlaService) EnqueueReactivationMatch(ctx context.Context, ticket *model.Ticket, activatedAt time.Time, taskSource string, operatorID uint64) error {
	s.initRepos()
	db := s.db
	if db == nil {
		db = database.GetDB()
	}
	var oldMatchID uint64
	var err error
	if db == nil {
		oldMatchID, err = s.enqueueReactivationMatchWithRepos(ctx, s.matchRepo, s.matchTaskRepo, ticket, activatedAt, taskSource, operatorID)
	} else {
		err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var txErr error
			oldMatchID, txErr = s.EnqueueReactivationMatchInTx(ctx, tx, ticket, activatedAt, taskSource, operatorID)
			return txErr
		})
	}
	if err != nil {
		return err
	}
	if oldMatchID != 0 {
		s.cancelReminderPlansForMatch(ctx, oldMatchID, model.TicketSlaReminderCancelReasonMatchSuperseded)
	}
	return nil
}

func (s *ticketSlaService) EnqueueReactivationMatchInTx(ctx context.Context, tx *gorm.DB, ticket *model.Ticket, activatedAt time.Time, taskSource string, operatorID uint64) (uint64, error) {
	s.initRepos()
	if tx == nil {
		return s.enqueueReactivationMatchWithRepos(ctx, s.matchRepo, s.matchTaskRepo, ticket, activatedAt, taskSource, operatorID)
	}
	return s.enqueueReactivationMatchWithRepos(
		ctx,
		dao.NewTicketSlaMatchRepository(tx),
		dao.NewTicketSlaMatchTaskRepository(tx),
		ticket,
		activatedAt,
		taskSource,
		operatorID,
	)
}

func (s *ticketSlaService) enqueueReactivationMatchWithRepos(
	ctx context.Context,
	matchRepo dao.TicketSlaMatchRepository,
	taskRepo dao.TicketSlaMatchTaskRepository,
	ticket *model.Ticket,
	activatedAt time.Time,
	taskSource string,
	operatorID uint64,
) (uint64, error) {
	if ticket == nil || !ticket.SlaApplicable {
		return 0, nil
	}
	if taskSource == "" {
		taskSource = "normal"
	}
	var previousMatchID *uint64
	var oldMatchID uint64
	newRound := ticketSlaRoundInitial

	current, err := matchRepo.FindCurrentByTicketIDForUpdate(ctx, uint64(ticket.ID))
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, err
		}
		latest, latestErr := matchRepo.FindLatestByTicketID(ctx, uint64(ticket.ID))
		if latestErr != nil {
			if !errors.Is(latestErr, gorm.ErrRecordNotFound) {
				return 0, latestErr
			}
		} else if latest != nil {
			prevID := latest.ID
			previousMatchID = &prevID
			newRound = latest.SlaRound + 1
			if latest.SupersededAt != nil {
				activatedAt = *latest.SupersededAt
			} else if ticket.FirstAssignTime != nil {
				activatedAt = *ticket.FirstAssignTime
			}
		}
	} else {
		prevID := current.ID
		previousMatchID = &prevID
		oldMatchID = current.ID
		newRound = current.SlaRound + 1
	}
	if activatedAt.IsZero() {
		return 0, fmt.Errorf("reactivation activatedAt missing: ticket_id=%d", ticket.ID)
	}
	activatedAtKey := reactivationActivatedAtKey(activatedAt)

	ticketSnapshotJSON, candidateRulesJSON, err := s.buildMatchTaskSnapshots(ctx, ticket, &activatedAt)
	if err != nil {
		return 0, err
	}
	now := time.Now()
	to := int8(ticket.PriorityLevel)
	task := &model.TicketSlaMatchTask{
		TicketID:                   uint64(ticket.ID),
		TicketNo:                   ticket.TicketNo,
		TaskType:                   model.TicketSlaTaskTypeReactivateRematch,
		Status:                     model.TicketSlaTaskStatusPending,
		TaskSource:                 taskSource,
		IdempotencyKey:             fmt.Sprintf("ticket:%d:%s:round:%d:activated:%s", ticket.ID, model.TicketSlaTaskTypeReactivateRematch, newRound, activatedAtKey),
		SlaRound:                   newRound,
		MatchPriority:              int8(ticket.PriorityLevel),
		TicketSnapshotJSON:         ticketSnapshotJSON,
		CandidateRulesSnapshotJSON: candidateRulesJSON,
		ToPriorityLevel:            &to,
		CurrentMatchID:             previousMatchID,
		NextRunAt:                  now,
		CreatedAt:                  now,
		UpdatedAt:                  now,
	}
	if oldMatchID != 0 {
		ok, err := matchRepo.SupersedeCurrentByID(ctx, oldMatchID, activatedAt, operatorID)
		if err != nil {
			return 0, err
		}
		if !ok {
			return 0, dao.ErrConcurrentStateChanged
		}
	}
	if err := taskRepo.Create(ctx, task); err != nil {
		if isDuplicateKeyError(err) {
			// A duplicate non-failed task is already a valid idempotent result.
			if _, reviveErr := taskRepo.ReviveFailedByIdempotencyKey(ctx, task.IdempotencyKey, now); reviveErr != nil {
				return 0, reviveErr
			}
			return oldMatchID, nil
		}
		return 0, err
	}
	return oldMatchID, nil
}

func (s *ticketSlaService) ProcessPendingTasks(ctx context.Context, limit int, worker string) error {
	if limit <= 0 {
		return nil
	}
	s.initRepos()
	now := time.Now()
	if _, err := s.matchTaskRepo.ReleaseStaleProcessing(ctx, now.Add(-ticketSlaProcessingTimeout), limit); err != nil {
		return err
	}
	tasks, err := s.matchTaskRepo.ClaimRunnable(ctx, limit, worker, now)
	if err != nil {
		return err
	}
	for i := range tasks {
		task := tasks[i]
		if err := s.processClaimedTask(ctx, &task, now); err != nil {
			nextRunAt := now.Add(time.Duration(task.Attempts) * time.Minute)
			if task.Attempts >= ticketSlaTaskMaxAttempts {
				if markErr := s.matchTaskRepo.MarkFailed(ctx, task.ID, err.Error(), nextRunAt); markErr != nil {
					logger.Errorf(nil, "SLA匹配任务标记失败失败: task_id=%d err=%v", task.ID, markErr)
				}
				logger.Errorf(nil, "SLA匹配任务失败: task_id=%d ticket_id=%d err=%v", task.ID, task.TicketID, err)
				continue
			}
			if markErr := s.matchTaskRepo.MarkRetry(ctx, task.ID, err.Error(), nextRunAt); markErr != nil {
				logger.Errorf(nil, "SLA匹配任务标记重试失败: task_id=%d err=%v", task.ID, markErr)
			}
		}
	}
	return nil
}

func (s *ticketSlaService) processClaimedTask(ctx context.Context, task *model.TicketSlaMatchTask, now time.Time) error {
	switch task.TaskType {
	case model.TicketSlaTaskTypeInitialMatch:
		return s.processInitialMatchTask(ctx, task, now)
	case model.TicketSlaTaskTypePriorityUpgradeRematch:
		return s.processPriorityUpgradeRematchTask(ctx, task, now)
	case model.TicketSlaTaskTypeReactivateRematch:
		return s.processReactivateRematchTask(ctx, task, now)
	default:
		return s.matchTaskRepo.MarkCanceled(ctx, task.ID, "unknown task type: "+task.TaskType)
	}
}

func (s *ticketSlaService) processInitialMatchTask(ctx context.Context, task *model.TicketSlaMatchTask, now time.Time) error {
	var ticketSnapshot ticketSlaTicketSnapshot
	if err := json.Unmarshal(task.TicketSnapshotJSON, &ticketSnapshot); err != nil {
		return fmt.Errorf("解析工单SLA快照失败: %w", err)
	}
	var ruleSnapshots []ticketSlaRuleSnapshot
	if len(task.CandidateRulesSnapshotJSON) > 0 {
		if err := json.Unmarshal(task.CandidateRulesSnapshotJSON, &ruleSnapshots); err != nil {
			return fmt.Errorf("解析候选SLA规则快照失败: %w", err)
		}
	}

	currentTicket, err := s.ticketRepo.FindByID(ctx, task.TicketID)
	if err != nil {
		return err
	}

	rule, matched := matchTicketSlaRuleSnapshot(ticketSnapshot, ruleSnapshots)
	match := buildTicketSlaMatchFromTask(task, currentTicket, ticketSnapshot, rule, matched, now)
	return s.createMatchAndCompleteTask(ctx, task, match)
}

func (s *ticketSlaService) processPriorityUpgradeRematchTask(ctx context.Context, task *model.TicketSlaMatchTask, now time.Time) error {
	currentTicket, err := s.ticketRepo.FindByID(ctx, task.TicketID)
	if err != nil {
		return err
	}
	if currentTicket.Status == model.TicketStatusClosed {
		return s.matchTaskRepo.MarkCanceled(ctx, task.ID, "ticket closed")
	}
	currentMatch, err := s.matchRepo.FindCurrentByTicketID(ctx, task.TicketID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return s.matchTaskRepo.MarkCanceled(ctx, task.ID, "current match missing")
		}
		return err
	}
	if task.CurrentMatchID != nil && *task.CurrentMatchID != currentMatch.ID {
		return s.matchTaskRepo.MarkCanceled(ctx, task.ID, "current match changed")
	}
	if task.ToPriorityLevel == nil {
		return s.matchTaskRepo.MarkCanceled(ctx, task.ID, "missing target priority")
	}
	if int(*task.ToPriorityLevel) != currentTicket.PriorityLevel {
		return s.matchTaskRepo.MarkCanceled(ctx, task.ID, "target priority stale")
	}
	if matchTargetPriority(currentMatch) >= currentTicket.PriorityLevel {
		return s.matchTaskRepo.MarkCanceled(ctx, task.ID, "current match already up to date")
	}

	roundStartedAt := currentMatch.RoundStartedAt
	ticketSnapshotJSON, candidateRulesJSON, err := s.buildMatchTaskSnapshots(ctx, currentTicket, &roundStartedAt)
	if err != nil {
		return err
	}
	task.TicketSnapshotJSON = ticketSnapshotJSON
	task.CandidateRulesSnapshotJSON = candidateRulesJSON
	from := int8(matchTargetPriority(currentMatch))
	to := *task.ToPriorityLevel
	task.FromPriorityLevel = &from
	task.ToPriorityLevel = &to

	var ticketSnapshot ticketSlaTicketSnapshot
	if err := json.Unmarshal(task.TicketSnapshotJSON, &ticketSnapshot); err != nil {
		return fmt.Errorf("解析工单SLA快照失败: %w", err)
	}
	var ruleSnapshots []ticketSlaRuleSnapshot
	if len(task.CandidateRulesSnapshotJSON) > 0 {
		if err := json.Unmarshal(task.CandidateRulesSnapshotJSON, &ruleSnapshots); err != nil {
			return fmt.Errorf("解析候选SLA规则快照失败: %w", err)
		}
	}
	rule, matched := matchTicketSlaRuleSnapshot(ticketSnapshot, ruleSnapshots)
	if !matched {
		if err := s.matchTaskRepo.MarkNoRuleKeepOriginal(ctx, task.ID, currentMatch.ID); err != nil {
			return err
		}
		s.syncReminderPlansForMatch(ctx, currentMatch, currentMatch.UpdatedBy)
		return nil
	}
	match := buildTicketSlaMatchFromTask(task, currentTicket, ticketSnapshot, rule, matched, now)
	inheritTicketSlaPausedState(match, currentMatch)
	return s.replaceCurrentMatchAndCompleteTask(ctx, task, currentMatch.ID, match)
}

func (s *ticketSlaService) processReactivateRematchTask(ctx context.Context, task *model.TicketSlaMatchTask, now time.Time) error {
	currentTicket, err := s.ticketRepo.FindByID(ctx, task.TicketID)
	if err != nil {
		return err
	}
	if currentTicket.Status == model.TicketStatusClosed {
		return s.matchTaskRepo.MarkCanceled(ctx, task.ID, "ticket closed again")
	}
	current, err := s.matchRepo.FindCurrentByTicketID(ctx, task.TicketID)
	if err == nil && current != nil {
		return s.matchTaskRepo.MarkCanceled(ctx, task.ID, "current match already exists")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	var ticketSnapshot ticketSlaTicketSnapshot
	if err := json.Unmarshal(task.TicketSnapshotJSON, &ticketSnapshot); err != nil {
		return fmt.Errorf("解析工单SLA快照失败: %w", err)
	}
	var ruleSnapshots []ticketSlaRuleSnapshot
	if len(task.CandidateRulesSnapshotJSON) > 0 {
		if err := json.Unmarshal(task.CandidateRulesSnapshotJSON, &ruleSnapshots); err != nil {
			return fmt.Errorf("解析候选SLA规则快照失败: %w", err)
		}
	}
	rule, matched := matchTicketSlaRuleSnapshot(ticketSnapshot, ruleSnapshots)
	match := buildTicketSlaMatchFromTask(task, currentTicket, ticketSnapshot, rule, matched, now)
	return s.createMatchAndCompleteTask(ctx, task, match)
}

func (s *ticketSlaService) createMatchAndCompleteTask(ctx context.Context, task *model.TicketSlaMatchTask, match *model.TicketSlaMatch) error {
	db := s.db
	if db == nil {
		db = database.GetDB()
	}
	var persistedMatch *model.TicketSlaMatch
	var err error
	if db == nil {
		persistedMatch, err = s.createMatchAndCompleteTaskWithRepos(ctx, s.matchRepo, s.matchTaskRepo, task, match)
	} else {
		err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var txErr error
			persistedMatch, txErr = s.createMatchAndCompleteTaskWithRepos(
				ctx,
				dao.NewTicketSlaMatchRepository(tx),
				dao.NewTicketSlaMatchTaskRepository(tx),
				task,
				match,
			)
			return txErr
		})
	}
	if err != nil {
		return err
	}
	operatorID := uint64(0)
	if persistedMatch != nil {
		operatorID = persistedMatch.UpdatedBy
	}
	s.syncReminderPlansForMatch(ctx, persistedMatch, operatorID)
	return nil
}

func (s *ticketSlaService) createMatchAndCompleteTaskWithRepos(
	ctx context.Context,
	matchRepo dao.TicketSlaMatchRepository,
	taskRepo dao.TicketSlaMatchTaskRepository,
	task *model.TicketSlaMatchTask,
	match *model.TicketSlaMatch,
) (*model.TicketSlaMatch, error) {
	if err := matchRepo.Create(ctx, match); err != nil {
		if !isDuplicateKeyError(err) {
			return nil, err
		}
		existing, findErr := matchRepo.FindBySourceTaskID(ctx, task.ID)
		if findErr != nil {
			existing, findErr = matchRepo.FindByTicketRound(ctx, task.TicketID, task.SlaRound)
		}
		if findErr != nil {
			return nil, err
		}
		match = existing
	}
	if match.MatchStatus == model.TicketSlaMatchStatusUnmatched {
		return match, taskRepo.MarkUnmatched(ctx, task.ID, match.ID)
	}
	return match, taskRepo.MarkMatched(ctx, task.ID, match.ID)
}

func (s *ticketSlaService) replaceCurrentMatchAndCompleteTask(ctx context.Context, task *model.TicketSlaMatchTask, oldMatchID uint64, match *model.TicketSlaMatch) error {
	db := s.db
	if db == nil {
		db = database.GetDB()
	}
	var persistedMatch *model.TicketSlaMatch
	var err error
	if db == nil {
		persistedMatch, err = s.replaceCurrentMatchAndCompleteTaskWithRepos(ctx, s.matchRepo, s.matchTaskRepo, task, oldMatchID, match)
	} else {
		err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var txErr error
			persistedMatch, txErr = s.replaceCurrentMatchAndCompleteTaskWithRepos(
				ctx,
				dao.NewTicketSlaMatchRepository(tx),
				dao.NewTicketSlaMatchTaskRepository(tx),
				task,
				oldMatchID,
				match,
			)
			return txErr
		})
	}
	if err != nil {
		return err
	}
	s.cancelReminderPlansForMatch(ctx, oldMatchID, model.TicketSlaReminderCancelReasonMatchSuperseded)
	operatorID := uint64(0)
	if persistedMatch != nil {
		operatorID = persistedMatch.UpdatedBy
	}
	s.syncReminderPlansForMatch(ctx, persistedMatch, operatorID)
	return nil
}

func (s *ticketSlaService) replaceCurrentMatchAndCompleteTaskWithRepos(
	ctx context.Context,
	matchRepo dao.TicketSlaMatchRepository,
	taskRepo dao.TicketSlaMatchTaskRepository,
	task *model.TicketSlaMatchTask,
	oldMatchID uint64,
	match *model.TicketSlaMatch,
) (*model.TicketSlaMatch, error) {
	locked, err := matchRepo.FindCurrentByTicketIDForUpdate(ctx, task.TicketID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, taskRepo.MarkCanceled(ctx, task.ID, "current match missing")
		}
		return nil, err
	}
	if locked.ID != oldMatchID {
		return nil, taskRepo.MarkCanceled(ctx, task.ID, "current match changed")
	}
	ok, err := matchRepo.SupersedeCurrentByID(ctx, oldMatchID, match.MatchedAt, match.UpdatedBy)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, dao.ErrConcurrentStateChanged
	}
	if err := matchRepo.Create(ctx, match); err != nil {
		if !isDuplicateKeyError(err) {
			return nil, err
		}
		existing, findErr := matchRepo.FindBySourceTaskID(ctx, task.ID)
		if findErr != nil {
			existing, findErr = matchRepo.FindByTicketRound(ctx, task.TicketID, task.SlaRound)
		}
		if findErr != nil {
			return nil, err
		}
		match = existing
	}
	if match.MatchStatus == model.TicketSlaMatchStatusUnmatched {
		return match, taskRepo.MarkUnmatched(ctx, task.ID, match.ID)
	}
	return match, taskRepo.MarkMatched(ctx, task.ID, match.ID)
}

func (s *ticketSlaService) CompensateMissingInitialTasks(ctx context.Context, limit int) error {
	if limit <= 0 {
		return nil
	}
	s.initRepos()

	tickets, err := s.ticketRepo.ListSlaApplicableWithoutTaskOrMatch(ctx, limit)
	if err != nil {
		return err
	}
	for _, ticket := range tickets {
		if ticket == nil {
			continue
		}
		logger.Infof(nil, "补偿SLA初次匹配任务: ticket_id=%d ticket_no=%s task_source=compensated", ticket.ID, ticket.TicketNo)
		if err := s.EnqueueInitialMatch(ctx, ticket, "compensated", 0); err != nil {
			return err
		}
	}
	return nil
}

func (s *ticketSlaService) CompensateMissingRematchTasks(ctx context.Context, limit int) error {
	if limit <= 0 {
		return nil
	}
	s.initRepos()

	priorityTickets, err := s.matchRepo.ListPriorityRematchCompensationCandidates(ctx, limit)
	if err != nil {
		return err
	}
	for i := range priorityTickets {
		ticket := priorityTickets[i]
		current, err := s.matchRepo.FindCurrentByTicketID(ctx, uint64(ticket.ID))
		if err != nil {
			logger.Errorf(nil, "补偿SLA优先级升级重匹配读取当前match失败: ticket_id=%d err=%v", ticket.ID, err)
			continue
		}
		fromPriority := matchTargetPriority(current)
		if err := s.EnqueuePriorityUpgradeRematch(ctx, &ticket, fromPriority, ticket.PriorityLevel, "compensated", 0); err != nil {
			logger.Errorf(nil, "补偿SLA优先级升级重匹配任务失败: ticket_id=%d from=%d to=%d err=%v", ticket.ID, fromPriority, ticket.PriorityLevel, err)
			continue
		}
	}

	reactivatedTickets, err := s.matchRepo.ListReactivationCompensationCandidates(ctx, limit)
	if err != nil {
		return err
	}
	for i := range reactivatedTickets {
		ticket := reactivatedTickets[i]
		if err := s.EnqueueReactivationMatch(ctx, &ticket, time.Time{}, "compensated", 0); err != nil {
			logger.Errorf(nil, "补偿SLA重新激活重匹配任务失败: ticket_id=%d err=%v", ticket.ID, err)
			continue
		}
	}
	return nil
}

func (s *ticketSlaService) RefreshTimelineForTicket(ctx context.Context, ticket *model.Ticket, operatorID uint64) error {
	if ticket == nil {
		return nil
	}
	s.initRepos()
	match, err := s.matchRepo.FindCurrentByTicketID(ctx, uint64(ticket.ID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	refreshTicketSlaTimeline(match, ticket)
	if err := s.matchRepo.UpdateByID(ctx, match.ID, buildTicketSlaTimelineUpdates(match, operatorID)); err != nil {
		return err
	}
	s.syncReminderPlansForMatch(ctx, match, operatorID)
	return nil
}

func (s *ticketSlaService) MarkSuspended(ctx context.Context, ticket *model.Ticket, at time.Time, operatorID uint64) error {
	if ticket == nil {
		return nil
	}
	s.initRepos()
	match, err := s.matchRepo.FindCurrentByTicketID(ctx, uint64(ticket.ID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	markTicketSlaPaused(match, at)
	if err := s.matchRepo.UpdateByID(ctx, match.ID, buildTicketSlaTimelineUpdates(match, operatorID)); err != nil {
		return err
	}
	s.pauseReminderPlansForMatch(ctx, match.ID, at)
	return nil
}

func (s *ticketSlaService) MarkResumed(ctx context.Context, ticket *model.Ticket, at time.Time, operatorID uint64) error {
	if ticket == nil {
		return nil
	}
	s.initRepos()
	match, err := s.matchRepo.FindCurrentByTicketID(ctx, uint64(ticket.ID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	settleTicketSlaPaused(match, at)
	refreshTicketSlaTimeline(match, ticket)
	if err := s.matchRepo.UpdateByID(ctx, match.ID, buildTicketSlaTimelineUpdates(match, operatorID)); err != nil {
		return err
	}
	s.resumeReminderPlansForMatch(ctx, match.ID, at)
	s.syncReminderPlansForMatch(ctx, match, operatorID)
	return nil
}

func (s *ticketSlaService) MarkClosed(ctx context.Context, ticket *model.Ticket, at time.Time, operatorID uint64) error {
	if ticket == nil {
		return nil
	}
	s.initRepos()
	match, err := s.matchRepo.FindCurrentByTicketID(ctx, uint64(ticket.ID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	settleTicketSlaPaused(match, at)
	refreshTicketSlaTimeline(match, ticket)
	if err := s.matchRepo.UpdateByID(ctx, match.ID, buildTicketSlaTimelineUpdates(match, operatorID)); err != nil {
		return err
	}
	s.cancelReminderPlansForMatch(ctx, match.ID, model.TicketSlaReminderCancelReasonTicketClosed)
	return nil
}

func (s *ticketSlaService) LoadCurrentMatchesByTicketIDs(ctx context.Context, ticketIDs []uint64) (map[uint64]*model.TicketSlaMatch, error) {
	s.initRepos()
	return s.matchRepo.FindCurrentByTicketIDs(ctx, ticketIDs)
}

func (s *ticketSlaService) syncReminderPlansForMatch(ctx context.Context, match *model.TicketSlaMatch, operatorID uint64) {
	if match == nil || match.ID == 0 || s.reminderSvc == nil {
		return
	}
	if err := s.reminderSvc.SyncPlansForMatch(ctx, match.ID, operatorID); err != nil {
		logger.Errorf(nil, "同步SLA提醒计划失败: match_id=%d ticket_id=%d err=%v", match.ID, match.TicketID, err)
	}
}

func (s *ticketSlaService) pauseReminderPlansForMatch(ctx context.Context, matchID uint64, pausedAt time.Time) {
	if matchID == 0 || s.reminderSvc == nil {
		return
	}
	if err := s.reminderSvc.PauseOpenPlansForMatch(ctx, matchID, pausedAt); err != nil {
		logger.Errorf(nil, "暂停SLA提醒计划失败: match_id=%d err=%v", matchID, err)
	}
}

func (s *ticketSlaService) resumeReminderPlansForMatch(ctx context.Context, matchID uint64, resumedAt time.Time) {
	if matchID == 0 || s.reminderSvc == nil {
		return
	}
	if err := s.reminderSvc.ResumePausedPlansForMatch(ctx, matchID, resumedAt); err != nil {
		logger.Errorf(nil, "恢复SLA提醒计划失败: match_id=%d err=%v", matchID, err)
	}
}

func (s *ticketSlaService) cancelReminderPlansForMatch(ctx context.Context, matchID uint64, reason string) {
	if matchID == 0 || s.reminderSvc == nil {
		return
	}
	if err := s.reminderSvc.CancelOpenPlansForMatch(ctx, matchID, reason); err != nil {
		logger.Errorf(nil, "取消SLA提醒计划失败: match_id=%d reason=%s err=%v", matchID, reason, err)
	}
}

func (s *ticketSlaService) CancelSupersededMatchReminders(ctx context.Context, matchID uint64) {
	s.cancelReminderPlansForMatch(ctx, matchID, model.TicketSlaReminderCancelReasonMatchSuperseded)
}

func (s *ticketSlaService) LoadLatestTasksByTicketIDs(ctx context.Context, ticketIDs []uint64) (map[uint64]*model.TicketSlaMatchTask, error) {
	s.initRepos()
	return s.matchTaskRepo.FindLatestByTicketIDs(ctx, ticketIDs)
}

func (s *ticketSlaService) BuildDisplayStatuses(ticket *model.Ticket, match *model.TicketSlaMatch, task *model.TicketSlaMatchTask, now time.Time) (current string, overall string) {
	if ticket == nil || !ticket.SlaApplicable {
		return model.TicketSlaDisplayStatusUnmatched, model.TicketSlaDisplayStatusUnmatched
	}
	if match == nil {
		return model.TicketSlaDisplayStatusMatching, model.TicketSlaDisplayStatusMatching
	}
	if match.MatchStatus == model.TicketSlaMatchStatusUnmatched {
		return model.TicketSlaDisplayStatusUnmatched, model.TicketSlaDisplayStatusUnmatched
	}

	current = buildSlaMetricDisplayStatus(
		match.HandlingStartAt,
		match.HandlingDueAt,
		match.HandlingFinishedAt,
		match.HandlingPausedSeconds,
		match.HandlingPausedAt,
		now,
		true,
	)
	overall = buildSlaMetricDisplayStatus(
		match.OverallStartAt,
		match.OverallDueAt,
		match.OverallFinishedAt,
		match.OverallPausedSeconds,
		match.OverallPausedAt,
		now,
		false,
	)
	return current, overall
}

func buildTicketSlaTicketSnapshot(ticket *model.Ticket) ticketSlaTicketSnapshot {
	if ticket == nil {
		return ticketSlaTicketSnapshot{}
	}
	return ticketSlaTicketSnapshot{
		ID:              uint64(ticket.ID),
		TicketNo:        ticket.TicketNo,
		BusinessType:    ticket.BusinessType,
		Source:          int(ticket.Source),
		Category1:       ticket.Category1,
		Category2:       ticket.Category2,
		ComplaintSource: ticket.ComplaintSource,
		Initiator:       int(ticket.Initiator),
		PriorityLevel:   ticket.PriorityLevel,
		Status:          int(ticket.Status),
		CreatedAt:       ticket.CreatedAt,
		FirstAssignTime: ticket.FirstAssignTime,
		FirstHandleTime: ticket.FirstHandleTime,
		CloseTime:       ticket.CloseTime,
	}
}

func (s *ticketSlaService) buildMatchTaskSnapshots(ctx context.Context, ticket *model.Ticket, roundStartedAt *time.Time) (json.RawMessage, json.RawMessage, error) {
	rules, err := s.ruleRepo.ListEnabledByUrgencyOrdered(ctx, ticket.PriorityLevel)
	if err != nil {
		return nil, nil, err
	}
	ticketSnapshot := buildTicketSlaTicketSnapshot(ticket)
	ticketSnapshot.RoundStartedAt = roundStartedAt
	ticketSnapshotJSON, err := json.Marshal(ticketSnapshot)
	if err != nil {
		return nil, nil, err
	}
	ruleSnapshots := buildTicketSlaRuleSnapshots(rules)
	candidateRulesJSON, err := json.Marshal(ruleSnapshots)
	if err != nil {
		return nil, nil, err
	}
	return ticketSnapshotJSON, candidateRulesJSON, nil
}

func buildTicketSlaRuleSnapshots(rules []model.SlaRule) []ticketSlaRuleSnapshot {
	out := make([]ticketSlaRuleSnapshot, 0, len(rules))
	for _, rule := range rules {
		out = append(out, ticketSlaRuleSnapshot{
			ID:                           uint64(rule.ID),
			RuleName:                     rule.RuleName,
			Priority:                     rule.Priority,
			Urgency:                      rule.Urgency,
			Version:                      rule.Version,
			ConditionsJSON:               rule.ConditionsJSON,
			OverallDurationSeconds:       rule.OverallDurationSeconds,
			FirstResponseDurationSeconds: rule.FirstResponseDurationSeconds,
			HandlingDurationSeconds:      rule.HandlingDurationSeconds,
			ReminderConfigJSON:           rule.ReminderConfigJSON,
		})
	}
	return out
}

func matchTicketSlaRuleSnapshot(ticket ticketSlaTicketSnapshot, rules []ticketSlaRuleSnapshot) (ticketSlaRuleSnapshot, bool) {
	sortedRules := append([]ticketSlaRuleSnapshot(nil), rules...)
	sort.SliceStable(sortedRules, func(i, j int) bool {
		if sortedRules[i].Priority == sortedRules[j].Priority {
			return sortedRules[i].ID < sortedRules[j].ID
		}
		return sortedRules[i].Priority < sortedRules[j].Priority
	})
	for _, rule := range sortedRules {
		if int(rule.Urgency) != ticket.PriorityLevel {
			continue
		}
		matched, err := evaluateTicketSlaConditions(ticket, rule.ConditionsJSON)
		if err != nil {
			logger.Errorf(nil, "SLA规则条件异常，跳过规则: rule_id=%d err=%v", rule.ID, err)
			continue
		}
		if matched {
			return rule, true
		}
	}
	return ticketSlaRuleSnapshot{}, false
}

func evaluateTicketSlaConditions(ticket ticketSlaTicketSnapshot, raw json.RawMessage) (bool, error) {
	if len(raw) == 0 || string(raw) == ticketSlaJSONNullLiteral {
		return true, nil
	}
	var expr dto.SlaConditionExpression
	if err := json.Unmarshal(raw, &expr); err != nil {
		return false, err
	}
	if len(expr.Groups) == 0 {
		return true, nil
	}
	for _, group := range expr.Groups {
		if len(group.Conditions) == 0 {
			return true, nil
		}
		groupMatched := true
		for _, cond := range group.Conditions {
			matched, err := evaluateTicketSlaCondition(ticket, cond)
			if err != nil {
				return false, err
			}
			if !matched {
				groupMatched = false
				break
			}
		}
		if groupMatched {
			return true, nil
		}
	}
	return false, nil
}

func evaluateTicketSlaCondition(ticket ticketSlaTicketSnapshot, cond dto.SlaConditionItemDTO) (bool, error) {
	actual, err := ticketSlaConditionActualValue(ticket, strings.TrimSpace(cond.Field))
	if err != nil {
		return false, err
	}
	values := nonEmptyStrings(cond.Values)
	operator := strings.TrimSpace(cond.Operator)
	switch operator {
	case dto.SlaConditionOperatorEq:
		if len(values) != 1 {
			return false, fmt.Errorf("eq 运算符只能配置一个值")
		}
		return actual == values[0], nil
	case dto.SlaConditionOperatorNeq:
		if len(values) != 1 {
			return false, fmt.Errorf("neq 运算符只能配置一个值")
		}
		return actual != values[0], nil
	case dto.SlaConditionOperatorIn:
		if len(values) == 0 {
			return false, fmt.Errorf("in 运算符至少配置一个值")
		}
		return containsSlaString(values, actual), nil
	case dto.SlaConditionOperatorNotIn:
		if len(values) == 0 {
			return false, fmt.Errorf("not_in 运算符至少配置一个值")
		}
		return !containsSlaString(values, actual), nil
	default:
		return false, fmt.Errorf("未知 SLA 条件运算符: %s", operator)
	}
}

func ticketSlaConditionActualValue(ticket ticketSlaTicketSnapshot, field string) (string, error) {
	switch field {
	case dto.SlaConditionFieldBusinessType:
		return ticket.BusinessType, nil
	case dto.SlaConditionFieldSource:
		return strconv.Itoa(ticket.Source), nil
	case dto.SlaConditionFieldCategory1:
		return ticket.Category1, nil
	case dto.SlaConditionFieldCategory2:
		return ticket.Category2, nil
	case dto.SlaConditionFieldComplaintSource:
		return ticket.ComplaintSource, nil
	case dto.SlaConditionFieldInitiator:
		return strconv.Itoa(ticket.Initiator), nil
	default:
		return "", fmt.Errorf("未知 SLA 条件字段: %s", field)
	}
}

func containsSlaString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func snapshotRoundStartedAt(snapshot ticketSlaTicketSnapshot, fallback time.Time) time.Time {
	if snapshot.RoundStartedAt != nil && !snapshot.RoundStartedAt.IsZero() {
		return *snapshot.RoundStartedAt
	}
	if !fallback.IsZero() {
		return fallback
	}
	return snapshot.CreatedAt
}

func matchTargetPriority(match *model.TicketSlaMatch) int {
	if match == nil {
		return 0
	}
	if match.ToPriorityLevel != nil {
		return int(*match.ToPriorityLevel)
	}
	if match.SlaRuleUrgency != nil {
		return int(*match.SlaRuleUrgency)
	}
	return 0
}

func buildTicketSlaMatchFromTask(
	task *model.TicketSlaMatchTask,
	currentTicket *model.Ticket,
	ticketSnapshot ticketSlaTicketSnapshot,
	rule ticketSlaRuleSnapshot,
	matched bool,
	now time.Time,
) *model.TicketSlaMatch {
	ticketID := task.TicketID
	ticketNo := task.TicketNo
	if currentTicket != nil {
		ticketID = uint64(currentTicket.ID)
		ticketNo = currentTicket.TicketNo
	}
	sourceTaskID := task.ID
	match := &model.TicketSlaMatch{
		TicketID:           ticketID,
		TicketNo:           ticketNo,
		CurrentTicketKey:   ptrUint64(ticketID),
		SlaRound:           task.SlaRound,
		RoundStatus:        model.TicketSlaRoundStatusActive,
		RoundStartReason:   model.TicketSlaRoundStartReasonInitialCreated,
		RoundStartedAt:     ticketSnapshot.CreatedAt,
		MatchStatus:        model.TicketSlaMatchStatusUnmatched,
		MatchReason:        model.TicketSlaMatchReasonNoRuleMatched,
		MatchedAt:          now,
		SourceTaskID:       &sourceTaskID,
		FromPriorityLevel:  task.FromPriorityLevel,
		ToPriorityLevel:    task.ToPriorityLevel,
		TicketSnapshotJSON: task.TicketSnapshotJSON,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	fallbackRoundStartedAt := ticketSnapshot.CreatedAt
	if currentTicket != nil && !currentTicket.CreatedAt.IsZero() {
		fallbackRoundStartedAt = currentTicket.CreatedAt
	}
	match.RoundStartedAt = snapshotRoundStartedAt(ticketSnapshot, fallbackRoundStartedAt)
	switch task.TaskType {
	case model.TicketSlaTaskTypePriorityUpgradeRematch:
		match.RoundStartReason = model.TicketSlaRoundStartReasonPriorityUpgrade
		match.PreviousMatchID = task.CurrentMatchID
	case model.TicketSlaTaskTypeReactivateRematch:
		match.RoundStartReason = model.TicketSlaRoundStartReasonReactivated
		match.MatchReason = model.TicketSlaMatchReasonReactivatedNoRuleMatched
		match.PreviousMatchID = task.CurrentMatchID
	}
	if !matched {
		return match
	}

	ruleID := rule.ID
	ruleName := rule.RuleName
	rulePriority := rule.Priority
	ruleUrgency := rule.Urgency
	ruleVersion := rule.Version
	ruleSnapshotJSON, _ := json.Marshal(rule)
	match.MatchStatus = model.TicketSlaMatchStatusMatched
	match.MatchReason = model.TicketSlaMatchReasonRuleMatched
	match.SlaRuleID = &ruleID
	match.SlaRuleName = &ruleName
	match.SlaRulePriority = &rulePriority
	match.SlaRuleUrgency = &ruleUrgency
	match.SlaRuleVersion = &ruleVersion
	match.RuleSnapshotJSON = ruleSnapshotJSON
	match.OverallDurationSeconds = ptrInt(rule.OverallDurationSeconds)
	match.FirstResponseDurationSeconds = ptrInt(rule.FirstResponseDurationSeconds)
	match.HandlingDurationSeconds = ptrInt(rule.HandlingDurationSeconds)
	if task.TaskType == model.TicketSlaTaskTypeReactivateRematch {
		match.MatchReason = model.TicketSlaMatchReasonReactivatedRuleMatched
	}
	refreshTicketSlaTimeline(match, currentTicket)
	return match
}

func refreshTicketSlaTimeline(match *model.TicketSlaMatch, ticket *model.Ticket) {
	if match == nil || ticket == nil || match.MatchStatus != model.TicketSlaMatchStatusMatched {
		return
	}
	overallStartAt := match.RoundStartedAt
	if overallStartAt.IsZero() {
		overallStartAt = ticket.CreatedAt
	}
	if match.OverallStartAt == nil || !match.OverallStartAt.Equal(overallStartAt) {
		match.OverallStartAt = &overallStartAt
	}
	if match.OverallDurationSeconds != nil && *match.OverallDurationSeconds > 0 {
		due := overallStartAt.Add(time.Duration(*match.OverallDurationSeconds) * time.Second)
		match.OverallDueAt = &due
	}

	if ticket.FirstAssignTime != nil {
		firstAssignAt := *ticket.FirstAssignTime
		if match.FirstResponseStartAt == nil || !match.FirstResponseStartAt.Equal(firstAssignAt) {
			match.FirstResponseStartAt = &firstAssignAt
		}
		if match.FirstResponseDurationSeconds != nil && *match.FirstResponseDurationSeconds > 0 {
			due := firstAssignAt.Add(time.Duration(*match.FirstResponseDurationSeconds) * time.Second)
			match.FirstResponseDueAt = &due
		}
		if match.HandlingStartAt == nil || !match.HandlingStartAt.Equal(firstAssignAt) {
			match.HandlingStartAt = &firstAssignAt
		}
		if match.HandlingDurationSeconds != nil && *match.HandlingDurationSeconds > 0 {
			due := firstAssignAt.Add(time.Duration(*match.HandlingDurationSeconds) * time.Second)
			match.HandlingDueAt = &due
		}
	}

	if ticket.FirstHandleTime != nil && match.FirstResponseStartAt != nil {
		firstHandleAt := *ticket.FirstHandleTime
		match.FirstResponseFinishedAt = &firstHandleAt
	}

	if ticket.Status == model.TicketStatusSuspended && ticket.SuspendTime != nil {
		markTicketSlaPaused(match, *ticket.SuspendTime)
	}

	if ticket.CloseTime != nil {
		closeAt := *ticket.CloseTime
		match.OverallFinishedAt = &closeAt
		if ticket.FirstAssignTime != nil && match.HandlingStartAt != nil {
			match.HandlingFinishedAt = &closeAt
		}
		if ticket.FirstAssignTime != nil && ticket.FirstHandleTime == nil && match.FirstResponseStartAt != nil {
			skipped := model.TicketSlaFinalStatusSkipped
			match.FirstResponseFinalStatus = &skipped
		}
	}

	refreshTicketSlaFinalStatuses(match)
}

func inheritTicketSlaPausedState(match *model.TicketSlaMatch, previous *model.TicketSlaMatch) {
	if match == nil || previous == nil {
		return
	}
	match.OverallPausedSeconds = previous.OverallPausedSeconds
	match.OverallPausedAt = previous.OverallPausedAt
	match.FirstResponsePausedSeconds = previous.FirstResponsePausedSeconds
	match.FirstResponsePausedAt = previous.FirstResponsePausedAt
	match.HandlingPausedSeconds = previous.HandlingPausedSeconds
	match.HandlingPausedAt = previous.HandlingPausedAt
	refreshTicketSlaFinalStatuses(match)
}

func refreshTicketSlaFinalStatuses(match *model.TicketSlaMatch) {
	if match.OverallFinishedAt != nil && match.OverallDueAt != nil {
		status, overdue := finalStatusAndOverdue(match.OverallDueAt, match.OverallFinishedAt, match.OverallPausedSeconds)
		match.OverallFinalStatus = &status
		match.OverallOverdueSeconds = &overdue
	}
	if match.FirstResponseFinishedAt != nil && match.FirstResponseDueAt != nil {
		status, overdue := finalStatusAndOverdue(match.FirstResponseDueAt, match.FirstResponseFinishedAt, match.FirstResponsePausedSeconds)
		match.FirstResponseFinalStatus = &status
		match.FirstResponseOverdueSeconds = &overdue
	}
	if match.HandlingFinishedAt != nil && match.HandlingDueAt != nil {
		status, overdue := finalStatusAndOverdue(match.HandlingDueAt, match.HandlingFinishedAt, match.HandlingPausedSeconds)
		match.HandlingFinalStatus = &status
		match.HandlingOverdueSeconds = &overdue
	}
}

func finalStatusAndOverdue(dueAt *time.Time, finishedAt *time.Time, pausedSeconds int) (string, int) {
	effectiveDueAt := dueAt.Add(time.Duration(pausedSeconds) * time.Second)
	if !finishedAt.After(effectiveDueAt) {
		return model.TicketSlaFinalStatusNormal, 0
	}
	return model.TicketSlaFinalStatusTimeout, int(finishedAt.Sub(effectiveDueAt).Seconds())
}

func markTicketSlaPaused(match *model.TicketSlaMatch, at time.Time) {
	if match.OverallStartAt != nil && match.OverallFinishedAt == nil && match.OverallPausedAt == nil {
		pausedAt := at
		match.OverallPausedAt = &pausedAt
	}
	if match.FirstResponseStartAt != nil && match.FirstResponseFinishedAt == nil && match.FirstResponsePausedAt == nil {
		pausedAt := at
		match.FirstResponsePausedAt = &pausedAt
	}
	if match.HandlingStartAt != nil && match.HandlingFinishedAt == nil && match.HandlingPausedAt == nil {
		pausedAt := at
		match.HandlingPausedAt = &pausedAt
	}
}

func settleTicketSlaPaused(match *model.TicketSlaMatch, at time.Time) {
	if match.OverallPausedAt != nil {
		match.OverallPausedSeconds += positiveSeconds(at.Sub(*match.OverallPausedAt))
		match.OverallPausedAt = nil
	}
	if match.FirstResponsePausedAt != nil {
		match.FirstResponsePausedSeconds += positiveSeconds(at.Sub(*match.FirstResponsePausedAt))
		match.FirstResponsePausedAt = nil
	}
	if match.HandlingPausedAt != nil {
		match.HandlingPausedSeconds += positiveSeconds(at.Sub(*match.HandlingPausedAt))
		match.HandlingPausedAt = nil
	}
}

func positiveSeconds(d time.Duration) int {
	if d <= 0 {
		return 0
	}
	return int(d.Seconds())
}

func buildTicketSlaTimelineUpdates(match *model.TicketSlaMatch, operatorID uint64) map[string]any {
	return map[string]any{
		"overall_start_at":               match.OverallStartAt,
		"overall_due_at":                 match.OverallDueAt,
		"overall_finished_at":            match.OverallFinishedAt,
		"overall_paused_seconds":         match.OverallPausedSeconds,
		"overall_paused_at":              match.OverallPausedAt,
		"overall_final_status":           match.OverallFinalStatus,
		"overall_overdue_seconds":        match.OverallOverdueSeconds,
		"first_response_start_at":        match.FirstResponseStartAt,
		"first_response_due_at":          match.FirstResponseDueAt,
		"first_response_finished_at":     match.FirstResponseFinishedAt,
		"first_response_paused_seconds":  match.FirstResponsePausedSeconds,
		"first_response_paused_at":       match.FirstResponsePausedAt,
		"first_response_final_status":    match.FirstResponseFinalStatus,
		"first_response_overdue_seconds": match.FirstResponseOverdueSeconds,
		"handling_start_at":              match.HandlingStartAt,
		"handling_due_at":                match.HandlingDueAt,
		"handling_finished_at":           match.HandlingFinishedAt,
		"handling_paused_seconds":        match.HandlingPausedSeconds,
		"handling_paused_at":             match.HandlingPausedAt,
		"handling_final_status":          match.HandlingFinalStatus,
		"handling_overdue_seconds":       match.HandlingOverdueSeconds,
		"updated_by":                     operatorID,
	}
}

func buildSlaMetricDisplayStatus(
	startAt *time.Time,
	dueAt *time.Time,
	finishedAt *time.Time,
	pausedSeconds int,
	pausedAt *time.Time,
	now time.Time,
	allowNotStarted bool,
) string {
	if startAt == nil {
		if allowNotStarted {
			return model.TicketSlaDisplayStatusNotStarted
		}
		return model.TicketSlaDisplayStatusMatching
	}
	if dueAt == nil {
		if allowNotStarted {
			return model.TicketSlaDisplayStatusNotStarted
		}
		return model.TicketSlaDisplayStatusMatching
	}
	referenceAt := now
	if finishedAt != nil {
		referenceAt = *finishedAt
	}
	effectiveDueAt := dueAt.Add(time.Duration(pausedSeconds) * time.Second)
	if pausedAt != nil && referenceAt.After(*pausedAt) {
		effectiveDueAt = effectiveDueAt.Add(referenceAt.Sub(*pausedAt))
	}
	if referenceAt.After(effectiveDueAt) {
		return model.TicketSlaDisplayStatusTimeout
	}
	return model.TicketSlaDisplayStatusNormal
}

func shouldWriteFirstHandleTime(oldStatus model.TicketStatus, newStatus model.TicketStatus, existingFirstHandleTime *time.Time) bool {
	return oldStatus == model.TicketStatusPending &&
		newStatus == model.TicketStatusProcessing &&
		existingFirstHandleTime == nil
}

func ptrUint64(v uint64) *uint64 {
	return &v
}

func reactivationActivatedAtKey(activatedAt time.Time) string {
	return activatedAt.UTC().Truncate(time.Second).Format("20060102150405")
}

func isDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate") || strings.Contains(msg, "error 1062")
}
