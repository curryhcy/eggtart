package dao

import (
	"context"
	"strings"
	"time"

	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"

	"gorm.io/gorm"
)

type ClaimedInternalMessage struct {
	DeliveryID string
	MessageID  string
	Title      string
	Content    string
	Type       string
	Priority   int
	DeadlineAt time.Time
}

type InternalMessageAdminFilter struct {
	MessageType   string
	StartAt       *time.Time
	EndAt         *time.Time
	OperatorName  string
	DepartmentIDs []uint
	Offset        int
	Limit         int
}

type InternalMessageUserListFilter struct {
	UserID     uint64
	UnreadOnly bool
	Offset     int
	Limit      int
}

type InternalMessageUserListRow struct {
	DeliveryID    string
	MessageID     string
	Title         string
	Content       string
	Type          string
	Priority      int
	Status        int8
	ClaimAt       *time.Time
	AckAt         *time.Time
	AckDeadlineAt *time.Time
	CreatedAt     time.Time
}

type InternalMessageRepository interface {
	RecycleTimeoutClaims(ctx context.Context, userID uint64, now time.Time, maxRetry int) error
	ClaimPendingForUser(ctx context.Context, userID uint64, maxCount int, now time.Time, ackTimeout time.Duration) ([]ClaimedInternalMessage, error)
	AckDelivery(ctx context.Context, userID uint64, deliveryID string, now time.Time) (bool, error)
	AckAllDeliveries(ctx context.Context, userID uint64, now time.Time) (int64, error)
	ListUserMessages(ctx context.Context, filter InternalMessageUserListFilter) ([]InternalMessageUserListRow, int64, error)
	CreateMessageWithDeliveries(ctx context.Context, message *model.InternalMessage, deliveries []model.InternalMessageDelivery) error
	ListAdminMessages(ctx context.Context, filter InternalMessageAdminFilter) ([]model.InternalMessage, int64, error)
	GetAdminMessageByID(ctx context.Context, id uint64, messageType string) (*model.InternalMessage, error)
	ListScopeDepartmentsByMessageIDs(ctx context.Context, messageIDs []string) ([]model.InternalMessageScopeDepartment, error)
	ListAllDepartments(ctx context.Context) ([]model.Department, error)
	ListUsersByDepartmentIDs(ctx context.Context, departmentIDs []uint) ([]model.User, error)
	CreateAdminMessage(ctx context.Context, message *model.InternalMessage, scopes []model.InternalMessageScopeDepartment, deliveries []model.InternalMessageDelivery) error
	UpdateAdminMessage(ctx context.Context, id uint64, messageType string, updates map[string]any, scopes []model.InternalMessageScopeDepartment, deliveries []model.InternalMessageDelivery) error
	UpdateAdminMessageEnabled(ctx context.Context, id uint64, messageType string, isEnabled int8, updatedBy string) error
	DeleteAdminMessage(ctx context.Context, id uint64, messageType string, updatedBy string) error
}

type internalMessageRepository struct {
	db      *gorm.DB
	dorisDB *gorm.DB
}

func NewInternalMessageRepository(db *gorm.DB) InternalMessageRepository {
	return &internalMessageRepository{
		db:      db,
		dorisDB: database.GetDorisDB(),
	}
}

func (r *internalMessageRepository) RecycleTimeoutClaims(ctx context.Context, userID uint64, now time.Time, maxRetry int) error {
	return r.db.WithContext(ctx).
		Model(&model.InternalMessageDelivery{}).
		Where("user_id = ? AND is_deleted = 0 AND status = ? AND ack_deadline_at IS NOT NULL AND ack_deadline_at < ?",
			userID, model.InternalMessageStatusClaimed, now).
		Updates(map[string]any{
			"status": gorm.Expr("CASE WHEN retry_count < ? THEN ? ELSE ? END",
				maxRetry, model.InternalMessageStatusPending, model.InternalMessageStatusFailed),
			"retry_count": gorm.Expr("CASE WHEN retry_count < ? THEN retry_count + 1 ELSE retry_count END", maxRetry),
			"last_error": gorm.Expr("CASE WHEN retry_count < ? THEN ? ELSE ? END",
				maxRetry, "ack timeout", "ack timeout max retries reached"),
		}).Error
}

func (r *internalMessageRepository) ClaimPendingForUser(ctx context.Context, userID uint64, maxCount int, now time.Time, ackTimeout time.Duration) ([]ClaimedInternalMessage, error) {
	if maxCount <= 0 {
		return []ClaimedInternalMessage{}, nil
	}
	type candidate struct {
		ID            uint64
		DeliveryID    string
		MessageID     string
		Title         string
		Content       string
		Type          string
		Priority      int
		Status        int8
		AckDeadlineAt *time.Time
	}

	deadline := now.Add(ackTimeout)
	claimed := make([]ClaimedInternalMessage, 0, maxCount)
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		candidates := make([]candidate, 0, maxCount)
		err := tx.Table("t_internal_message_delivery d").
			Select("d.id, d.delivery_id, d.message_id, d.status, d.ack_deadline_at, m.title, m.content, m.message_type as type, m.priority").
			Joins("JOIN t_internal_message m ON m.message_id = d.message_id AND m.is_deleted = 0").
			Where("d.user_id = ? AND d.is_deleted = 0 AND d.status IN (?, ?)", userID, model.InternalMessageStatusPending, model.InternalMessageStatusClaimed).
			Where("(m.message_type <> ? OR m.is_enabled = 1)", "custom_broadcast").
			Where("(m.start_at IS NULL OR m.start_at <= ?)", now).
			Where("(m.end_at IS NULL OR m.end_at >= ?)", now).
			Order("m.priority DESC, m.created_at ASC, d.id ASC").
			Limit(maxCount).
			Find(&candidates).Error
		if err != nil {
			return err
		}

		for _, c := range candidates {
			currentDeadline := deadline
			if c.AckDeadlineAt != nil && !c.AckDeadlineAt.IsZero() {
				currentDeadline = *c.AckDeadlineAt
			}

			if c.Status == model.InternalMessageStatusPending {
				res := tx.Model(&model.InternalMessageDelivery{}).
					Where("id = ? AND status = ?", c.ID, model.InternalMessageStatusPending).
					Updates(map[string]any{
						"status":          model.InternalMessageStatusClaimed,
						"claim_at":        now,
						"ack_deadline_at": deadline,
					})
				if res.Error != nil {
					return res.Error
				}
				if res.RowsAffected == 0 {
					continue
				}
			}

			claimed = append(claimed, ClaimedInternalMessage{
				DeliveryID: c.DeliveryID,
				MessageID:  c.MessageID,
				Title:      c.Title,
				Content:    c.Content,
				Type:       c.Type,
				Priority:   c.Priority,
				DeadlineAt: currentDeadline,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return claimed, nil
}

func (r *internalMessageRepository) AckDelivery(ctx context.Context, userID uint64, deliveryID string, now time.Time) (bool, error) {
	result := r.db.WithContext(ctx).
		Model(&model.InternalMessageDelivery{}).
		Where("delivery_id = ? AND user_id = ? AND is_deleted = 0 AND status IN (?, ?)",
			deliveryID, userID, model.InternalMessageStatusClaimed, model.InternalMessageStatusDone).
		Updates(map[string]any{
			"status": model.InternalMessageStatusDone,
			"ack_at": gorm.Expr("COALESCE(ack_at, ?)", now),
		})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (r *internalMessageRepository) AckAllDeliveries(ctx context.Context, userID uint64, now time.Time) (int64, error) {
	result := r.db.WithContext(ctx).
		Model(&model.InternalMessageDelivery{}).
		Where("user_id = ? AND is_deleted = 0 AND status IN (?, ?)",
			userID, model.InternalMessageStatusPending, model.InternalMessageStatusClaimed).
		Updates(map[string]any{
			"status": model.InternalMessageStatusDone,
			"ack_at": now,
		})
	return result.RowsAffected, result.Error
}

func (r *internalMessageRepository) ListUserMessages(ctx context.Context, filter InternalMessageUserListFilter) ([]InternalMessageUserListRow, int64, error) {
	rows := make([]InternalMessageUserListRow, 0)
	if filter.UserID == 0 {
		return rows, 0, nil
	}
	// 联调用：异步查询新数据源 users 表，不影响原有站内信查询结果。
	//go r.mockQueryNewUsers(context.Background())

	now := time.Now()
	query := r.db.WithContext(ctx).Table("t_internal_message_delivery d").
		Joins("JOIN t_internal_message m ON m.message_id = d.message_id AND m.is_deleted = 0").
		Where("d.user_id = ? AND d.is_deleted = 0", filter.UserID).
		Where("(m.message_type <> ? OR m.is_enabled = 1)", "custom_broadcast").
		Where("(m.start_at IS NULL OR m.start_at <= ?)", now).
		Where("(m.end_at IS NULL OR m.end_at >= ?)", now)
	if filter.UnreadOnly {
		query = query.Where("d.status IN (?, ?)", model.InternalMessageStatusPending, model.InternalMessageStatusClaimed)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if filter.Limit > 0 {
		query = query.Offset(filter.Offset).Limit(filter.Limit)
	}
	err := query.
		Select("d.delivery_id, d.message_id, m.title, m.content, m.message_type as type, m.priority, d.status, d.claim_at, d.ack_at, d.ack_deadline_at, d.created_at").
		Order("d.created_at DESC, d.id DESC").
		Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

//func (r *internalMessageRepository) mockQueryNewUsers(ctx context.Context) {
//	if r.dorisDB == nil {
//		return
//	}
//
//	rows := make([]map[string]any, 0)
//	if err := r.dorisDB.WithContext(ctx).
//		Raw("select * from pay_cycle_payments order by id desc limit 1").
//		Scan(&rows).Error; err != nil {
//		logger.Errorf(nil, "ListUserMessages mock query new datasource users failed: %v", err)
//		return
//	}
//	logger.Infof(nil, "ListUserMessages mock query new datasource users success, data=%+v", rows)
//}

func (r *internalMessageRepository) CreateMessageWithDeliveries(ctx context.Context, message *model.InternalMessage, deliveries []model.InternalMessageDelivery) error {
	if message == nil || len(deliveries) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(message).Error; err != nil {
			return err
		}
		if err := tx.Create(&deliveries).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *internalMessageRepository) ListAdminMessages(ctx context.Context, filter InternalMessageAdminFilter) ([]model.InternalMessage, int64, error) {
	rows := make([]model.InternalMessage, 0)
	query := r.db.WithContext(ctx).Model(&model.InternalMessage{}).Where("is_deleted = 0")
	if filter.MessageType != "" {
		query = query.Where("message_type = ?", filter.MessageType)
	}
	if filter.StartAt != nil {
		query = query.Where("created_at >= ?", *filter.StartAt)
	}
	if filter.EndAt != nil {
		query = query.Where("created_at <= ?", *filter.EndAt)
	}
	if operatorID := strings.TrimSpace(filter.OperatorName); operatorID != "" {
		query = query.Where("(created_by = ? OR updated_by = ?)", operatorID, operatorID)
	}
	if len(filter.DepartmentIDs) > 0 {
		subQuery := r.db.Table("t_internal_message_scope_department sd").
			Select("1").
			Where("sd.message_id = t_internal_message.message_id").
			Where("sd.is_deleted = 0").
			Where("sd.department_id IN ?", filter.DepartmentIDs)
		query = query.Where("EXISTS (?)", subQuery)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if filter.Limit > 0 {
		query = query.Offset(filter.Offset).Limit(filter.Limit)
	}
	if err := query.Order("start_at DESC, id DESC").Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (r *internalMessageRepository) GetAdminMessageByID(ctx context.Context, id uint64, messageType string) (*model.InternalMessage, error) {
	var row model.InternalMessage
	query := r.db.WithContext(ctx).Where("id = ? AND is_deleted = 0", id)
	if strings.TrimSpace(messageType) != "" {
		query = query.Where("message_type = ?", messageType)
	}
	if err := query.First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *internalMessageRepository) ListScopeDepartmentsByMessageIDs(ctx context.Context, messageIDs []string) ([]model.InternalMessageScopeDepartment, error) {
	rows := make([]model.InternalMessageScopeDepartment, 0)
	if len(messageIDs) == 0 {
		return rows, nil
	}
	err := r.db.WithContext(ctx).
		Where("message_id IN ? AND is_deleted = 0", messageIDs).
		Order("id ASC").
		Find(&rows).Error
	return rows, err
}

func (r *internalMessageRepository) ListAllDepartments(ctx context.Context) ([]model.Department, error) {
	rows := make([]model.Department, 0)
	err := r.db.WithContext(ctx).
		Where("is_deleted = 0").
		Order("id ASC").
		Find(&rows).Error
	return rows, err
}

func (r *internalMessageRepository) ListUsersByDepartmentIDs(ctx context.Context, departmentIDs []uint) ([]model.User, error) {
	rows := make([]model.User, 0)
	if len(departmentIDs) == 0 {
		return rows, nil
	}
	err := r.db.WithContext(ctx).
		Where("is_deleted = 0 AND status = 1 AND department_id IN ?", departmentIDs).
		Order("id ASC").
		Find(&rows).Error
	return rows, err
}

func (r *internalMessageRepository) CreateAdminMessage(ctx context.Context, message *model.InternalMessage, scopes []model.InternalMessageScopeDepartment, deliveries []model.InternalMessageDelivery) error {
	if message == nil {
		return nil
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(message).Error; err != nil {
			return err
		}
		if len(scopes) > 0 {
			if err := tx.Create(&scopes).Error; err != nil {
				return err
			}
		}
		if len(deliveries) > 0 {
			if err := tx.Create(&deliveries).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// UpdateAdminMessage 更新管理员消息
//
//nolint:lll
func (r *internalMessageRepository) UpdateAdminMessage(ctx context.Context, id uint64, messageType string, updates map[string]any, scopes []model.InternalMessageScopeDepartment, deliveries []model.InternalMessageDelivery) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current model.InternalMessage
		query := tx.Where("id = ? AND is_deleted = 0", id)
		if strings.TrimSpace(messageType) != "" {
			query = query.Where("message_type = ?", messageType)
		}
		if err := query.First(&current).Error; err != nil {
			return err
		}

		if err := tx.Model(&model.InternalMessage{}).Where("id = ?", id).Updates(updates).Error; err != nil {
			return err
		}

		now := time.Now()
		if err := tx.Model(&model.InternalMessageScopeDepartment{}).
			Where("message_id = ? AND is_deleted = 0", current.MessageID).
			Updates(map[string]any{"is_deleted": 1, "updated_at": now}).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.InternalMessageDelivery{}).
			Where("message_id = ? AND is_deleted = 0", current.MessageID).
			Updates(map[string]any{"is_deleted": 1, "updated_at": now}).Error; err != nil {
			return err
		}

		if len(scopes) > 0 {
			if err := tx.Create(&scopes).Error; err != nil {
				return err
			}
		}
		if len(deliveries) > 0 {
			if err := tx.Create(&deliveries).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *internalMessageRepository) UpdateAdminMessageEnabled(ctx context.Context, id uint64, messageType string, isEnabled int8, updatedBy string) error {
	query := r.db.WithContext(ctx).Model(&model.InternalMessage{}).Where("id = ? AND is_deleted = 0", id)
	if strings.TrimSpace(messageType) != "" {
		query = query.Where("message_type = ?", messageType)
	}
	res := query.Updates(map[string]any{
		"is_enabled": isEnabled,
		"updated_by": updatedBy,
		"updated_at": time.Now(),
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *internalMessageRepository) DeleteAdminMessage(ctx context.Context, id uint64, messageType string, updatedBy string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current model.InternalMessage
		query := tx.Where("id = ? AND is_deleted = 0", id)
		if strings.TrimSpace(messageType) != "" {
			query = query.Where("message_type = ?", messageType)
		}
		if err := query.First(&current).Error; err != nil {
			return err
		}

		now := time.Now()
		if err := tx.Model(&model.InternalMessage{}).Where("id = ?", id).Updates(map[string]any{
			"is_deleted": 1,
			"updated_by": updatedBy,
			"updated_at": now,
		}).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.InternalMessageScopeDepartment{}).
			Where("message_id = ? AND is_deleted = 0", current.MessageID).
			Updates(map[string]any{"is_deleted": 1, "updated_at": now}).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.InternalMessageDelivery{}).
			Where("message_id = ? AND is_deleted = 0", current.MessageID).
			Updates(map[string]any{"is_deleted": 1, "updated_at": now}).Error; err != nil {
			return err
		}
		return nil
	})
}
