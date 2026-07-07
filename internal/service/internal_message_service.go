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
	internalMsgOnlineTTL         = 35 * time.Second
	internalMsgAckTimeout        = 168 * time.Hour
	internalMsgMaxRetry          = 3
	internalMsgPollCount         = 10
	internalMsgDefaultType       = "broadcast"
	internalMsgDefaultTitle      = "测试广播消息"
	internalMsgDefaultContent    = "这是一条用于联调的 mock 广播消息"
	internalMsgConfigType        = "custom_broadcast"
	internalMsgAsyncWriteTimeout = 3 * time.Second
	// 同IP心跳最小落库间隔，降低高频 poll 的写放大。
	internalMsgLoginPersistInterval = 2 * time.Minute
	internalMsgLoginCacheTTL        = 24 * time.Hour
	internalMsgDeptCacheTTL         = 30 * time.Minute
)

type InternalMessageService interface {
	Poll(ctx context.Context, userID uint64, req dto.InternalMessagePollReq) (*dto.InternalMessagePollResp, error)
	Ack(ctx context.Context, userID uint64, deliveryID string) error
	AckAll(ctx context.Context, userID uint64) (int64, error)
	ListUserMessages(ctx context.Context, userID uint64, req dto.InternalMessageListReq) (*dto.PageResp[dto.InternalMessageListItem], error)
	MockBroadcast(ctx context.Context, userID uint64, req dto.InternalMessageMockBroadcastReq) (*dto.InternalMessageMockBroadcastResp, error)
	OpenNotifyByMainID(ctx context.Context, req dto.InternalMessageOpenNotifyReq) error
	ListBroadcastConfigs(ctx context.Context, req dto.InternalMessageBroadcastConfigListReq) (*dto.PageResp[dto.InternalMessageBroadcastConfigItem], error)
	GetBroadcastConfigByID(ctx context.Context, id uint64) (*dto.InternalMessageBroadcastConfigDetailResp, error)
	CreateBroadcastConfig(ctx context.Context, operatorID uint64, req dto.InternalMessageBroadcastConfigUpsertReq) (*dto.InternalMessageBroadcastConfigDetailResp, error)
	UpdateBroadcastConfig(ctx context.Context, id uint64, operatorID uint64, req dto.InternalMessageBroadcastConfigUpsertReq) (*dto.InternalMessageBroadcastConfigDetailResp, error)
	UpdateBroadcastConfigStatus(ctx context.Context, id uint64, operatorID uint64, isEnabled int8) error
	DeleteBroadcastConfig(ctx context.Context, id uint64, operatorID uint64) error
	RecordPollLoginAsync(userID uint64, username, ip string, pollAt time.Time)
}

type internalMessageService struct {
	repo           dao.InternalMessageRepository
	userLoginRepo  dao.UserLoginInfoRepository
	userRepo       dao.UserRepository
	readUserRepo   dao.UserRepository
	taskCallRepo   dao.TaskCallRepository
	departmentRepo dao.DepartmentRepository
	readDeptRepo   dao.DepartmentRepository
	once           sync.Once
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
		db := database.GetDB()
		readDB := database.GetReadDB()
		s.repo = dao.NewInternalMessageRepository(db)
		s.userLoginRepo = dao.NewUserLoginInfoRepository(db)
		s.userRepo = dao.NewUserRepository(db)
		s.readUserRepo = dao.NewUserRepository(readDB)
		s.taskCallRepo = dao.NewTaskCallRepository(db)
		s.departmentRepo = dao.NewDepartmentRepository(db)
		s.readDeptRepo = dao.NewDepartmentRepository(readDB)
	})
}

func (s *internalMessageService) Poll(ctx context.Context, userID uint64, _ dto.InternalMessagePollReq) (*dto.InternalMessagePollResp, error) {
	s.initRepo()
	if userID == 0 {
		return nil, errors.New("userID is required")
	}

	totalStart := time.Now()
	defer func() {
		logger.Infof(nil, "internal message poll timing: user_id=%d total_ms=%d", userID, time.Since(totalStart).Milliseconds())
	}()

	markStart := time.Now()
	if err := markUserOnline(ctx, userID); err != nil {
		logger.Errorf(nil, "internal message mark online failed: user_id=%d err=%v", userID, err)
	}
	markCost := time.Since(markStart)

	now := time.Now()
	recycleStart := time.Now()
	if err := s.repo.RecycleTimeoutClaims(ctx, userID, now, internalMsgMaxRetry); err != nil {
		return nil, err
	}
	recycleCost := time.Since(recycleStart)

	claimStart := time.Now()
	rows, err := s.repo.ClaimPendingForUser(ctx, userID, internalMsgPollCount, now, internalMsgAckTimeout)
	if err != nil {
		return nil, err
	}
	claimCost := time.Since(claimStart)

	buildStart := time.Now()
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
	buildCost := time.Since(buildStart)

	logger.Infof(nil,
		"internal message poll step timing: user_id=%d mark_online_ms=%d recycle_ms=%d claim_ms=%d build_ms=%d items=%d",
		userID, markCost.Milliseconds(), recycleCost.Milliseconds(), claimCost.Milliseconds(), buildCost.Milliseconds(), len(items),
	)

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

func (s *internalMessageService) AckAll(ctx context.Context, userID uint64) (int64, error) {
	s.initRepo()
	if userID == 0 {
		return 0, errors.New("userID is required")
	}
	count, err := s.repo.AckAllDeliveries(ctx, userID, time.Now())
	if err != nil {
		return 0, fmt.Errorf("全部标记已读失败: %w", err)
	}
	return count, nil
}

func (s *internalMessageService) ListUserMessages(ctx context.Context, userID uint64, req dto.InternalMessageListReq) (*dto.PageResp[dto.InternalMessageListItem], error) {
	s.initRepo()
	if userID == 0 {
		return nil, errors.New("userID is required")
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	const maxPageSize = 100
	if req.PageSize > maxPageSize {
		req.PageSize = 100
	}
	unreadOnly := strings.EqualFold(strings.TrimSpace(req.Tab), "unread")

	rows, total, err := s.repo.ListUserMessages(ctx, dao.InternalMessageUserListFilter{
		UserID:     userID,
		UnreadOnly: unreadOnly,
		Offset:     (req.Page - 1) * req.PageSize,
		Limit:      req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	items := make([]dto.InternalMessageListItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, dto.InternalMessageListItem{
			DeliveryID:    row.DeliveryID,
			MessageID:     row.MessageID,
			Title:         row.Title,
			Content:       row.Content,
			MessageType:   row.Type,
			Priority:      row.Priority,
			Status:        row.Status,
			StatusName:    internalMessageStatusName(row.Status),
			ClaimAt:       formatInternalMessageTime(row.ClaimAt),
			AckAt:         formatInternalMessageTime(row.AckAt),
			AckDeadlineAt: formatInternalMessageTime(row.AckDeadlineAt),
			CreatedAt:     row.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return &dto.PageResp[dto.InternalMessageListItem]{
		List:     items,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

func (s *internalMessageService) MockBroadcast(ctx context.Context, userID uint64, req dto.InternalMessageMockBroadcastReq) (*dto.InternalMessageMockBroadcastResp, error) {
	s.initRepo()

	targetUserIDs := dedupeUint64(req.TargetUserIDs)
	var operatorIDStr string
	switch {
	case userID == 0 && len(targetUserIDs) == 0:
		return nil, errors.New("userID is required when target users are empty")
	case userID == 0:
		// 系统自动派单等场景：已指定接收人时可不传操作人
		operatorIDStr = "0"
	default:
		operatorIDStr = strconv.FormatUint(userID, 10)
		if len(targetUserIDs) == 0 {
			targetUserIDs = listOnlineUserIDs(ctx)
		}
		if len(targetUserIDs) == 0 {
			targetUserIDs = []uint64{userID}
		}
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
		CreatedBy:   operatorIDStr,
		UpdatedBy:   operatorIDStr,
		IsEnabled:   1,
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

func (s *internalMessageService) OpenNotifyByMainID(ctx context.Context, req dto.InternalMessageOpenNotifyReq) error {
	s.initRepo()

	title := strings.TrimSpace(req.Title)
	if title == "" {
		return errors.New("title 不能为空")
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		return errors.New("content 不能为空")
	}
	messageType := strings.TrimSpace(req.MessageType)
	if messageType == "" {
		return errors.New("messageType 不能为空")
	}
	mainID := strings.TrimSpace(req.MainID)
	if mainID == "" {
		return errors.New("mainId 不能为空")
	}

	taskCall, exists, err := s.taskCallRepo.FindTaskCallByMainUniqueId(ctx, mainID)
	if err != nil {
		return fmt.Errorf("查询通话记录失败: %w", err)
	}
	if !exists || taskCall == nil {
		return errors.New("mainId 对应通话记录不存在")
	}

	seatIDStr := strings.TrimSpace(taskCall.SeatId)
	if seatIDStr == "" {
		return errors.New("mainId 对应坐席为空")
	}
	seatID, err := strconv.ParseUint(seatIDStr, 10, 64)
	if err != nil || seatID == 0 {
		return fmt.Errorf("mainId 对应 seat_id 非法: %s", seatIDStr)
	}

	now := time.Now()
	messageID := fmt.Sprintf("IM%d", now.UnixNano())
	operatorIDStr := "0"
	message := &model.InternalMessage{
		MessageID:   messageID,
		Title:       title,
		Content:     content,
		MessageType: messageType,
		Priority:    1,
		CreatedBy:   operatorIDStr,
		UpdatedBy:   operatorIDStr,
		IsEnabled:   1,
	}

	delivery := model.InternalMessageDelivery{
		DeliveryID: fmt.Sprintf("D%s_1", messageID),
		MessageID:  messageID,
		UserID:     seatID,
		Status:     model.InternalMessageStatusPending,
	}

	if err := s.repo.CreateMessageWithDeliveries(ctx, message, []model.InternalMessageDelivery{delivery}); err != nil {
		return fmt.Errorf("创建坐席通知失败: %w", err)
	}

	return nil
}

func (s *internalMessageService) ListBroadcastConfigs(ctx context.Context, req dto.InternalMessageBroadcastConfigListReq) (*dto.PageResp[dto.InternalMessageBroadcastConfigItem], error) {
	s.initRepo()
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	const maxPageSize = 100
	if req.PageSize > maxPageSize {
		req.PageSize = 100
	}

	startAt, err := parseInternalMessageTime(req.StartTime)
	if err != nil {
		return nil, fmt.Errorf("开始时间格式错误")
	}
	endAt, err := parseInternalMessageTime(req.EndTime)
	if err != nil {
		return nil, fmt.Errorf("结束时间格式错误")
	}

	filter := dao.InternalMessageAdminFilter{
		MessageType:  internalMsgConfigType,
		StartAt:      startAt,
		EndAt:        endAt,
		OperatorName: strings.TrimSpace(req.OperatorName),
		Offset:       (req.Page - 1) * req.PageSize,
		Limit:        req.PageSize,
	}
	if req.DepartmentID > 0 {
		filter.DepartmentIDs = []uint{req.DepartmentID}
	}

	rows, total, err := s.repo.ListAdminMessages(ctx, filter)
	if err != nil {
		return nil, err
	}
	items, err := s.buildBroadcastConfigItems(ctx, rows)
	if err != nil {
		return nil, err
	}
	return &dto.PageResp[dto.InternalMessageBroadcastConfigItem]{
		List:     items,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

func (s *internalMessageService) GetBroadcastConfigByID(ctx context.Context, id uint64) (*dto.InternalMessageBroadcastConfigDetailResp, error) {
	s.initRepo()
	if id == 0 {
		return nil, errors.New("id is required")
	}
	row, err := s.repo.GetAdminMessageByID(ctx, id, internalMsgConfigType)
	if err != nil {
		return nil, err
	}
	return s.buildBroadcastConfigDetail(ctx, row)
}

func (s *internalMessageService) CreateBroadcastConfig(ctx context.Context, operatorID uint64, req dto.InternalMessageBroadcastConfigUpsertReq) (*dto.InternalMessageBroadcastConfigDetailResp, error) {
	s.initRepo()
	prepared, err := s.prepareBroadcastConfig(ctx, req)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	messageID := fmt.Sprintf("IMC%d", now.UnixNano())
	operatorIDStr := strconv.FormatUint(operatorID, 10)
	message := &model.InternalMessage{
		MessageID:   messageID,
		Title:       prepared.Title,
		Content:     prepared.Content,
		MessageType: internalMsgConfigType,
		Priority:    prepared.Priority,
		StartAt:     prepared.BroadcastAt,
		CreatedBy:   operatorIDStr,
		UpdatedBy:   operatorIDStr,
		IsEnabled:   0,
	}
	scopes := buildInternalMessageScopes(messageID, prepared.SelectedDepartmentIDs)
	deliveries := buildInternalMessageDeliveries(messageID, prepared.TargetUserIDs)
	if err := s.repo.CreateAdminMessage(ctx, message, scopes, deliveries); err != nil {
		return nil, err
	}
	operatorNameMap, err := s.loadInternalMessageOperatorNames(ctx, []model.InternalMessage{*message})
	if err != nil {
		return nil, err
	}
	return buildBroadcastConfigDetailFromData(message, prepared.SelectedDepartmentIDs, prepared.DepartmentMap, operatorNameMap), nil
}

func (s *internalMessageService) UpdateBroadcastConfig(ctx context.Context, id uint64, operatorID uint64, req dto.InternalMessageBroadcastConfigUpsertReq) (*dto.InternalMessageBroadcastConfigDetailResp, error) {
	s.initRepo()
	if id == 0 {
		return nil, errors.New("id is required")
	}
	current, err := s.repo.GetAdminMessageByID(ctx, id, internalMsgConfigType)
	if err != nil {
		return nil, err
	}
	prepared, err := s.prepareBroadcastConfig(ctx, req)
	if err != nil {
		return nil, err
	}

	operatorIDStr := strconv.FormatUint(operatorID, 10)
	updates := map[string]any{
		"title":      prepared.Title,
		"content":    prepared.Content,
		"priority":   prepared.Priority,
		"start_at":   prepared.BroadcastAt,
		"updated_by": operatorIDStr,
		"updated_at": time.Now(),
	}
	scopes := buildInternalMessageScopes(current.MessageID, prepared.SelectedDepartmentIDs)
	deliveries := buildInternalMessageDeliveries(current.MessageID, prepared.TargetUserIDs)
	if err := s.repo.UpdateAdminMessage(ctx, id, internalMsgConfigType, updates, scopes, deliveries); err != nil {
		return nil, err
	}
	current.Title = prepared.Title
	current.Content = prepared.Content
	current.Priority = prepared.Priority
	current.StartAt = prepared.BroadcastAt
	current.UpdatedBy = operatorIDStr
	current.UpdatedAt = time.Now()
	operatorNameMap, err := s.loadInternalMessageOperatorNames(ctx, []model.InternalMessage{*current})
	if err != nil {
		return nil, err
	}
	return buildBroadcastConfigDetailFromData(current, prepared.SelectedDepartmentIDs, prepared.DepartmentMap, operatorNameMap), nil
}

func (s *internalMessageService) UpdateBroadcastConfigStatus(ctx context.Context, id uint64, operatorID uint64, isEnabled int8) error {
	s.initRepo()
	if id == 0 {
		return errors.New("id is required")
	}
	if isEnabled != 0 && isEnabled != 1 {
		return errors.New("isEnabled must be 0 or 1")
	}
	return s.repo.UpdateAdminMessageEnabled(ctx, id, internalMsgConfigType, isEnabled, strconv.FormatUint(operatorID, 10))
}

func (s *internalMessageService) DeleteBroadcastConfig(ctx context.Context, id uint64, operatorID uint64) error {
	s.initRepo()
	if id == 0 {
		return errors.New("id is required")
	}
	return s.repo.DeleteAdminMessage(ctx, id, internalMsgConfigType, strconv.FormatUint(operatorID, 10))
}

func (s *internalMessageService) RecordPollLoginAsync(userID uint64, username, ip string, pollAt time.Time) {
	s.initRepo()
	if userID == 0 || s.userLoginRepo == nil {
		return
	}
	username = strings.TrimSpace(username)
	ip = strings.TrimSpace(ip)
	if pollAt.IsZero() {
		pollAt = time.Now()
	}
	go func(uid uint64, uname, clientIP string, at time.Time) {
		ctx, cancel := context.WithTimeout(context.Background(), internalMsgAsyncWriteTimeout)
		defer cancel()

		shouldPersist := true
		if clientIP != "" {
			persist, cacheErr := shouldPersistPollLogin(ctx, uid, clientIP, at)
			if cacheErr != nil {
				logger.Errorf(nil, "poll login persist decision failed: user_id=%d err=%v", uid, cacheErr)
			}
			shouldPersist = persist
		}
		if !shouldPersist {
			return
		}

		departmentID, departmentName := s.resolveUserDepartment(ctx, uid)
		err := s.userLoginRepo.RecordPollHeartbeat(ctx, dao.UserLoginInfoRecord{
			UserID:         uid,
			Username:       uname,
			DepartmentID:   departmentID,
			DepartmentName: departmentName,
			IP:             clientIP,
			PollAt:         at,
		})
		if err != nil {
			logger.Errorf(nil, "record poll login async failed: user_id=%d ip=%s err=%v", uid, clientIP, err)
		}
	}(userID, username, ip, pollAt)
}

func (s *internalMessageService) resolveUserDepartment(ctx context.Context, userID uint64) (uint, string) {
	cacheKey := fmt.Sprintf("im:poll_login:dept:%d", userID)
	redisClient := database.GetRedis()
	if redisClient != nil {
		if vals, err := redisClient.HMGet(ctx, cacheKey, "id", "name").Result(); err == nil && len(vals) == 2 {
			deptIDStr, _ := vals[0].(string)
			deptName, _ := vals[1].(string)
			if deptIDStr != "" {
				if parsedID, parseErr := strconv.ParseUint(deptIDStr, 10, 64); parseErr == nil {
					return uint(parsedID), deptName
				}
			}
		}
	}

	var departmentID uint
	var departmentName string
	userRepo := s.readUserRepo
	if userRepo == nil {
		userRepo = s.userRepo
	}
	deptRepo := s.readDeptRepo
	if deptRepo == nil {
		deptRepo = s.departmentRepo
	}

	if userRepo != nil {
		if user, err := userRepo.FindByID(ctx, uint(userID)); err == nil && user != nil {
			departmentID = user.DepartmentID
			if deptRepo != nil && departmentID > 0 {
				if department, depErr := deptRepo.FindByID(ctx, departmentID); depErr == nil && department != nil {
					departmentName = department.Name
				}
			}
		}
	}

	if redisClient != nil {
		_ = redisClient.HSet(ctx, cacheKey, map[string]any{
			"id":   departmentID,
			"name": departmentName,
		}).Err()
		_ = redisClient.Expire(ctx, cacheKey, internalMsgDeptCacheTTL).Err()
	}
	return departmentID, departmentName
}

func shouldPersistPollLogin(ctx context.Context, userID uint64, ip string, at time.Time) (bool, error) {
	redisClient := database.GetRedis()
	if redisClient == nil {
		return true, nil
	}
	cacheKey := fmt.Sprintf("im:poll_login:last:%d", userID)
	vals, err := redisClient.HMGet(ctx, cacheKey, "ip", "ts").Result()
	if err != nil {
		return true, err
	}
	lastIP := ""
	lastTs := int64(0)
	if len(vals) > 0 {
		if v, ok := vals[0].(string); ok {
			lastIP = strings.TrimSpace(v)
		}
	}
	if len(vals) > 1 {
		switch v := vals[1].(type) {
		case string:
			if parsed, parseErr := strconv.ParseInt(v, 10, 64); parseErr == nil {
				lastTs = parsed
			}
		case int64:
			lastTs = v
		}
	}
	if lastIP == ip && lastTs > 0 && at.Unix()-lastTs < int64(internalMsgLoginPersistInterval.Seconds()) {
		return false, nil
	}
	if err := redisClient.HSet(ctx, cacheKey, map[string]any{
		"ip": ip,
		"ts": at.Unix(),
	}).Err(); err != nil {
		return true, err
	}
	_ = redisClient.Expire(ctx, cacheKey, internalMsgLoginCacheTTL).Err()
	return true, nil
}

type preparedBroadcastConfig struct {
	Title                 string
	Content               string
	Priority              int
	BroadcastAt           *time.Time
	SelectedDepartmentIDs []uint
	TargetUserIDs         []uint64
	DepartmentMap         map[uint]model.Department
}

func (s *internalMessageService) prepareBroadcastConfig(ctx context.Context, req dto.InternalMessageBroadcastConfigUpsertReq) (*preparedBroadcastConfig, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, errors.New("标题不能为空")
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		return nil, errors.New("播报内容不能为空")
	}
	broadcastAt, err := parseInternalMessageTime(req.BroadcastAt)
	if err != nil {
		return nil, errors.New("播报时间格式错误")
	}
	selectedDepartmentIDs := dedupeUint(req.DepartmentIDs)
	if len(selectedDepartmentIDs) == 0 {
		return nil, errors.New("播报范围部门不能为空")
	}

	departments, err := s.repo.ListAllDepartments(ctx)
	if err != nil {
		return nil, err
	}
	departmentMap := make(map[uint]model.Department, len(departments))
	for _, department := range departments {
		departmentMap[department.ID] = department
	}
	for _, departmentID := range selectedDepartmentIDs {
		if _, ok := departmentMap[departmentID]; !ok {
			return nil, fmt.Errorf("部门不存在: %d", departmentID)
		}
	}

	targetDepartmentIDs := expandDepartmentIDs(selectedDepartmentIDs, departments)
	users, err := s.repo.ListUsersByDepartmentIDs(ctx, targetDepartmentIDs)
	if err != nil {
		return nil, err
	}
	targetUserIDs := make([]uint64, 0, len(users))
	for _, user := range users {
		if user.ID == 0 {
			continue
		}
		targetUserIDs = append(targetUserIDs, uint64(user.ID))
	}

	priority := req.Priority
	if priority <= 0 {
		priority = 1
	}

	return &preparedBroadcastConfig{
		Title:                 title,
		Content:               content,
		Priority:              priority,
		BroadcastAt:           broadcastAt,
		SelectedDepartmentIDs: selectedDepartmentIDs,
		TargetUserIDs:         dedupeUint64(targetUserIDs),
		DepartmentMap:         departmentMap,
	}, nil
}

func (s *internalMessageService) buildBroadcastConfigItems(ctx context.Context, rows []model.InternalMessage) ([]dto.InternalMessageBroadcastConfigItem, error) {
	if len(rows) == 0 {
		return []dto.InternalMessageBroadcastConfigItem{}, nil
	}
	messageIDs := make([]string, 0, len(rows))
	for _, row := range rows {
		messageIDs = append(messageIDs, row.MessageID)
	}
	scopes, err := s.repo.ListScopeDepartmentsByMessageIDs(ctx, messageIDs)
	if err != nil {
		return nil, err
	}
	departments, err := s.repo.ListAllDepartments(ctx)
	if err != nil {
		return nil, err
	}
	operatorNameMap, err := s.loadInternalMessageOperatorNames(ctx, rows)
	if err != nil {
		return nil, err
	}

	scopeMap := make(map[string][]uint, len(messageIDs))
	for _, scope := range scopes {
		scopeMap[scope.MessageID] = append(scopeMap[scope.MessageID], scope.DepartmentID)
	}
	departmentMap := make(map[uint]model.Department, len(departments))
	for _, department := range departments {
		departmentMap[department.ID] = department
	}

	items := make([]dto.InternalMessageBroadcastConfigItem, 0, len(rows))
	for _, row := range rows {
		item := buildBroadcastConfigItemFromData(&row, scopeMap[row.MessageID], departmentMap, operatorNameMap)
		items = append(items, item)
	}
	return items, nil
}

func (s *internalMessageService) buildBroadcastConfigDetail(ctx context.Context, row *model.InternalMessage) (*dto.InternalMessageBroadcastConfigDetailResp, error) {
	if row == nil {
		return nil, errors.New("message not found")
	}
	scopes, err := s.repo.ListScopeDepartmentsByMessageIDs(ctx, []string{row.MessageID})
	if err != nil {
		return nil, err
	}
	departments, err := s.repo.ListAllDepartments(ctx)
	if err != nil {
		return nil, err
	}
	operatorNameMap, err := s.loadInternalMessageOperatorNames(ctx, []model.InternalMessage{*row})
	if err != nil {
		return nil, err
	}
	departmentMap := make(map[uint]model.Department, len(departments))
	for _, department := range departments {
		departmentMap[department.ID] = department
	}
	departmentIDs := make([]uint, 0, len(scopes))
	for _, scope := range scopes {
		departmentIDs = append(departmentIDs, scope.DepartmentID)
	}
	return buildBroadcastConfigDetailFromData(row, departmentIDs, departmentMap, operatorNameMap), nil
}

func (s *internalMessageService) loadInternalMessageOperatorNames(ctx context.Context, rows []model.InternalMessage) (map[string]string, error) {
	result := make(map[string]string)
	if len(rows) == 0 || s.userRepo == nil {
		return result, nil
	}
	userIDs := make([]uint, 0, len(rows))
	seen := make(map[uint]struct{})
	for _, row := range rows {
		for _, raw := range []string{strings.TrimSpace(row.UpdatedBy), strings.TrimSpace(row.CreatedBy)} {
			if raw == "" {
				continue
			}
			parsedID, err := strconv.ParseUint(raw, 10, 64)
			if err != nil || parsedID == 0 {
				continue
			}
			uid := uint(parsedID)
			if _, ok := seen[uid]; ok {
				continue
			}
			seen[uid] = struct{}{}
			userIDs = append(userIDs, uid)
		}
	}
	users, err := s.userRepo.FindByIDs(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	for _, user := range users {
		name := strings.TrimSpace(user.Nickname)
		if name == "" {
			name = strings.TrimSpace(user.Username)
		}
		if name == "" {
			continue
		}
		result[strconv.FormatUint(uint64(user.ID), 10)] = name
	}
	return result, nil
}

func buildBroadcastConfigDetailFromData(row *model.InternalMessage, departmentIDs []uint, departmentMap map[uint]model.Department, operatorNameMap map[string]string) *dto.InternalMessageBroadcastConfigDetailResp {
	departmentIDs = dedupeUint(departmentIDs)
	departmentNames := make([]string, 0, len(departmentIDs))
	for _, departmentID := range departmentIDs {
		if department, ok := departmentMap[departmentID]; ok {
			departmentNames = append(departmentNames, department.Name)
		}
	}
	return &dto.InternalMessageBroadcastConfigDetailResp{
		ID:              row.ID,
		MessageID:       row.MessageID,
		BroadcastAt:     formatInternalMessageTime(row.StartAt),
		Title:           row.Title,
		Content:         row.Content,
		DepartmentIDs:   departmentIDs,
		DepartmentNames: departmentNames,
		IsEnabled:       row.IsEnabled,
		OperatorName:    internalMessageOperatorName(row, operatorNameMap),
		CreatedBy:       row.CreatedBy,
		UpdatedBy:       row.UpdatedBy,
		CreatedAt:       row.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:       row.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func buildBroadcastConfigItemFromData(row *model.InternalMessage, departmentIDs []uint, departmentMap map[uint]model.Department, operatorNameMap map[string]string) dto.InternalMessageBroadcastConfigItem {
	detail := buildBroadcastConfigDetailFromData(row, departmentIDs, departmentMap, operatorNameMap)
	return dto.InternalMessageBroadcastConfigItem{
		ID:              detail.ID,
		MessageID:       detail.MessageID,
		BroadcastAt:     detail.BroadcastAt,
		Title:           detail.Title,
		Content:         detail.Content,
		DepartmentIDs:   detail.DepartmentIDs,
		DepartmentNames: detail.DepartmentNames,
		IsEnabled:       detail.IsEnabled,
		OperatorName:    detail.OperatorName,
		CreatedBy:       detail.CreatedBy,
		UpdatedBy:       detail.UpdatedBy,
		CreatedAt:       detail.CreatedAt,
		UpdatedAt:       detail.UpdatedAt,
	}
}

func buildInternalMessageScopes(messageID string, departmentIDs []uint) []model.InternalMessageScopeDepartment {
	departmentIDs = dedupeUint(departmentIDs)
	scopes := make([]model.InternalMessageScopeDepartment, 0, len(departmentIDs))
	for _, departmentID := range departmentIDs {
		scopes = append(scopes, model.InternalMessageScopeDepartment{
			MessageID:    messageID,
			DepartmentID: departmentID,
		})
	}
	return scopes
}

func buildInternalMessageDeliveries(messageID string, userIDs []uint64) []model.InternalMessageDelivery {
	userIDs = dedupeUint64(userIDs)
	deliveries := make([]model.InternalMessageDelivery, 0, len(userIDs))
	seed := time.Now().UnixNano()
	for idx, userID := range userIDs {
		// Update 会重建投递记录，delivery_id 必须全局唯一，不能复用旧值。
		deliveryID := fmt.Sprintf("D%s_%d_%d", messageID, userID, seed+int64(idx))
		deliveries = append(deliveries, model.InternalMessageDelivery{
			DeliveryID: deliveryID,
			MessageID:  messageID,
			UserID:     userID,
			Status:     model.InternalMessageStatusPending,
		})
	}
	return deliveries
}

func expandDepartmentIDs(selectedIDs []uint, departments []model.Department) []uint {
	selectedIDs = dedupeUint(selectedIDs)
	if len(selectedIDs) == 0 {
		return nil
	}
	childrenMap := make(map[uint][]uint)
	for _, department := range departments {
		childrenMap[department.ParentID] = append(childrenMap[department.ParentID], department.ID)
	}
	result := make([]uint, 0, len(selectedIDs))
	visited := make(map[uint]struct{})
	var dfs func(uint)
	dfs = func(id uint) {
		if id == 0 {
			return
		}
		if _, ok := visited[id]; ok {
			return
		}
		visited[id] = struct{}{}
		result = append(result, id)
		for _, childID := range childrenMap[id] {
			dfs(childID)
		}
	}
	for _, id := range selectedIDs {
		dfs(id)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func dedupeUint(ids []uint) []uint {
	if len(ids) == 0 {
		return nil
	}
	set := make(map[uint]struct{}, len(ids))
	out := make([]uint, 0, len(ids))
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

func parseInternalMessageTime(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil //nolint:nilnil
	}
	layouts := []string{
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
		time.RFC3339,
		"2006-01-02T15:04:05",
	}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return &parsed, nil
		}
	}
	return nil, fmt.Errorf("invalid time format")
}

func formatInternalMessageTime(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format("2006-01-02 15:04:05")
}

func internalMessageOperatorName(row *model.InternalMessage, operatorNameMap map[string]string) string {
	if row == nil {
		return ""
	}
	if raw := strings.TrimSpace(row.UpdatedBy); raw != "" {
		if name, ok := operatorNameMap[raw]; ok && strings.TrimSpace(name) != "" {
			return name
		}
		return raw
	}
	if raw := strings.TrimSpace(row.CreatedBy); raw != "" {
		if name, ok := operatorNameMap[raw]; ok && strings.TrimSpace(name) != "" {
			return name
		}
		return raw
	}
	return ""
}

func internalMessageStatusName(status int8) string {
	switch status {
	case model.InternalMessageStatusPending:
		return "未读"
	case model.InternalMessageStatusClaimed:
		return "待确认"
	case model.InternalMessageStatusDone:
		return "已读"
	case model.InternalMessageStatusFailed:
		return "失败"
	default:
		return model.StringUnknown
	}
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
	const scanCount = 200
	iter := redisClient.Scan(ctx, 0, "im:online:*", scanCount).Iterator()
	const initialCapacity = 16
	ids := make([]uint64, 0, initialCapacity)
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
