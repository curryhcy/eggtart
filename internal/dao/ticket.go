package dao

import (
	"context"
	"eggtart-backend/internal/model"
	"time"

	"gorm.io/gorm"
)

// TicketRepository 工单数据访问接口
type TicketRepository interface {
	Create(ctx context.Context, ticket *model.Ticket) error
	Update(ctx context.Context, ticket *model.Ticket) error
	FindByID(ctx context.Context, id uint64) (*model.Ticket, error)
	FindByTicketNo(ctx context.Context, ticketNo string) (*model.Ticket, error)
	FindByComplaintPhone(ctx context.Context, phone string) (*model.Ticket, error)
	FindByPolicyholderPhone(ctx context.Context, phone string) (*model.Ticket, error)
	FindByIDs(ctx context.Context, ids []uint64) ([]*model.Ticket, error)
	// FindLatestOpenByPhones 用一组手机号交叉匹配 complaint_phone / policyholder_phone，
	// 返回最新一条「未删除且未关闭」的工单；未命中返回 gorm.ErrRecordNotFound（与 FindBy* 一致）。
	// phones 由调用方保证非空。
	FindLatestOpenByPhones(ctx context.Context, phones []string) (*model.Ticket, error)
	List(ctx context.Context, req TicketListQuery) ([]*model.Ticket, int64, error)
	// ListDistinctCategories 在列表相同筛选条件下 SQL 去重 category_1/category_2；Page>0 且 PageSize>0 时仅统计当前页
	ListDistinctCategories(ctx context.Context, req TicketListQuery) ([]TicketCategoryPair, error)
	UpdateStatus(ctx context.Context, id uint64, status model.TicketStatus, updatedBy uint) error
	UpdateCollection(ctx context.Context, id uint64, collection int, updatedBy uint) error
	MarkSlaApplicable(ctx context.Context, id uint64, updatedBy uint) error
	UpdateFirstHandleTimeIfEmpty(ctx context.Context, id uint64, firstHandleTime time.Time, updatedBy uint) (bool, error)
	Assign(ctx context.Context, ticket *model.Ticket, assigneeID uint64, assigneeName, departCode string, updatedBy uint) error
	Suspend(ctx context.Context, ticket *model.Ticket, suspendType model.SuspendType, reason string, updatedBy uint) error
	Unsuspend(ctx context.Context, ticket *model.Ticket, updatedBy uint) error
	Resume(ctx context.Context, ticket *model.Ticket, updatedBy uint) error
	Activate(ctx context.Context, ticket *model.Ticket, activatedAt time.Time, updatedBy uint) error
	Close(ctx context.Context, ticket *model.Ticket, reason string, satisfaction int, updatedBy uint) error
	CountPendingByAssignee(ctx context.Context, assigneeID uint64) (int64, error)
	CountUnfinishedByAssignees(ctx context.Context, assigneeIDs []uint64) (map[uint64]int64, error)
	ListPendingAssign(ctx context.Context) ([]*model.Ticket, error)
	ListSlaApplicableWithoutTaskOrMatch(ctx context.Context, limit int) ([]*model.Ticket, error)
}

// TicketListQuery 工单列表查询条件
type TicketListQuery struct {
	TicketNo                       string
	ComplaintPhone                 string
	Status                         int
	StatusList                     []int
	SourceList                     []int
	ComplaintSource                string   // 投诉来源（字典value）
	ComplaintSourceList            []string // 投诉来源数组
	Initiator                      int      // 发起方:1-内部,2-外部
	InitiatorList                  []int    // 发起方数组
	PriorityLevel                  int      // 优先级:1-普通,2-紧急,3-特急
	PriorityLevelList              []int    // 优先级数组，支持多选
	ComplaintTime                  string   // 格式：2006-01-02 15:04:05
	AssigneeID                     uint64
	AssigneeIDList                 []uint64
	CreatorIDList                  []uint64
	Category1                      string
	Category2                      string
	Category1List                  []string
	Category2List                  []string
	StartTime                      *time.Time
	EndTime                        *time.Time
	UpdatedAtStartTime             *time.Time
	UpdatedAtEndTime               *time.Time
	Page                           int
	PageSize                       int
	Keyword                        string
	PolicyholderPhone              string
	PolicyholderName               string
	IsLinked                       *int
	BusinessType                   string     // 业务主体
	Source                         int        // 工单来源
	DepartCodeList                 []string   // 由 departmentIds 转换而来
	ResolveTimelinessCreatedBefore *time.Time // 解决时效：created_at 上限（代码层按 48h/72h 计算）
	ScopeDenyAll                   bool       // 数据权限：无可见范围时为 true
	IsCollection                   int        // 是否只返回收藏工单：1-是 0-否
	IsWorkbench                    int        // 是否工作台场景：1-是，排序规则为 优先级>收藏>时间
}

// TicketCategoryPair 工单列表筛选结果中出现的一级、二级分类 value 组合（SQL DISTINCT）
type TicketCategoryPair struct {
	Category1 string `gorm:"column:category_1"`
	Category2 string `gorm:"column:category_2"`
}

// ticketRepository 工单数据访问实现
type ticketRepository struct {
	db *gorm.DB
}

// NewTicketRepository 创建工单数据访问实例
func NewTicketRepository(db *gorm.DB) TicketRepository {
	return &ticketRepository{db: db}
}

// Create 创建工单
func (r *ticketRepository) Create(ctx context.Context, ticket *model.Ticket) error {
	return r.db.WithContext(ctx).Create(ticket).Error
}

// Update 更新工单
func (r *ticketRepository) Update(ctx context.Context, ticket *model.Ticket) error {
	return r.db.WithContext(ctx).Save(ticket).Error
}

// FindByID 根据ID查询工单
func (r *ticketRepository) FindByID(ctx context.Context, id uint64) (*model.Ticket, error) {
	var ticket model.Ticket
	err := r.db.WithContext(ctx).First(&ticket, id).Error
	if err != nil {
		return nil, err
	}
	return &ticket, nil
}

// FindByTicketNo 根据工单编号查询
func (r *ticketRepository) FindByTicketNo(ctx context.Context, ticketNo string) (*model.Ticket, error) {
	var ticket model.Ticket
	err := r.db.WithContext(ctx).Where("ticket_no = ?", ticketNo).First(&ticket).Error
	if err != nil {
		return nil, err
	}
	return &ticket, nil
}

// FindByComplaintPhone 根据投诉电话查询未完结工单
func (r *ticketRepository) FindByComplaintPhone(ctx context.Context, phone string) (*model.Ticket, error) {
	var ticket model.Ticket
	err := r.db.WithContext(ctx).
		Where("complaint_phone = ?", phone).
		Where("status != ?", model.TicketStatusClosed).
		Order("created_at DESC").
		First(&ticket).Error
	if err != nil {
		return nil, err
	}
	return &ticket, nil
}

// FindByPolicyholderPhone 根据投保人手机号查询未完结工单
func (r *ticketRepository) FindByPolicyholderPhone(ctx context.Context, phone string) (*model.Ticket, error) {
	var ticket model.Ticket
	err := r.db.WithContext(ctx).
		Where("policyholder_phone = ?", phone).
		Where("status != ?", model.TicketStatusClosed).
		Order("created_at DESC").
		First(&ticket).Error
	if err != nil {
		return nil, err
	}
	return &ticket, nil
}

// FindLatestOpenByPhones 用一组手机号交叉匹配 complaint_phone / policyholder_phone，
// 返回最新一条「未删除且未关闭」的工单；未命中返回 gorm.ErrRecordNotFound（与 FindBy* 一致）。
// 注意：BaseModel 为手写软删除（IsDeleted），GORM 不会自动过滤，需显式排除 is_deleted。
func (r *ticketRepository) FindLatestOpenByPhones(ctx context.Context, phones []string) (*model.Ticket, error) {
	var ticket model.Ticket
	err := r.db.WithContext(ctx).
		Where("is_deleted = ?", 0).
		Where("status <> ?", model.TicketStatusClosed).
		Where("complaint_phone IN ? OR policyholder_phone IN ?", phones, phones).
		Order("created_at DESC").
		First(&ticket).Error
	if err != nil {
		return nil, err
	}
	return &ticket, nil
}

// FindByIDs 根据ID列表批量查询工单
func (r *ticketRepository) FindByIDs(ctx context.Context, ids []uint64) ([]*model.Ticket, error) {
	if len(ids) == 0 {
		return []*model.Ticket{}, nil
	}

	var tickets []*model.Ticket
	err := r.db.WithContext(ctx).
		Where("id IN ? AND is_deleted = 0", ids).
		Find(&tickets).Error
	if err != nil {
		return nil, err
	}
	return tickets, nil
}

//nolint:maintidx // 列表筛选条件较多，属历史复杂度；拆分需单独评估回归风险
func (r *ticketRepository) applyTicketListFilters(db *gorm.DB, req TicketListQuery) *gorm.DB {
	if req.TicketNo != "" {
		db = db.Where("ticket_no = ?", req.TicketNo)
	}
	if req.ComplaintPhone != "" {
		db = db.Where("complaint_phone = ?", req.ComplaintPhone)
	}
	if req.ComplaintTime != "" {
		db = db.Where("complaint_time = ?", req.ComplaintTime)
	}
	if len(req.StatusList) > 0 {
		db = db.Where("status IN ?", req.StatusList)
	} else if req.Status > 0 {
		db = db.Where("status = ?", req.Status)
	}
	if len(req.AssigneeIDList) > 0 {
		db = db.Where("assignee_id IN ?", req.AssigneeIDList)
	} else if req.AssigneeID > 0 {
		db = db.Where("assignee_id = ?", req.AssigneeID)
	}
	if len(req.CreatorIDList) > 0 {
		db = db.Where("created_by IN ?", req.CreatorIDList)
	}
	if len(req.Category1List) > 0 {
		db = db.Where("category_1 IN ?", req.Category1List)
	} else if req.Category1 != "" {
		db = db.Where("category_1 = ?", req.Category1)
	}
	if len(req.Category2List) > 0 {
		db = db.Where("category_2 IN ?", req.Category2List)
	} else if req.Category2 != "" {
		db = db.Where("category_2 = ?", req.Category2)
	}
	if len(req.PriorityLevelList) > 0 {
		db = db.Where("priority_level IN ?", req.PriorityLevelList)
	} else if req.PriorityLevel > 0 {
		db = db.Where("priority_level = ?", req.PriorityLevel)
	}
	if req.StartTime != nil {
		db = db.Where("created_at >= ?", req.StartTime)
	}
	if req.EndTime != nil {
		db = db.Where("created_at <= ?", req.EndTime)
	}
	if req.UpdatedAtStartTime != nil {
		db = db.Where("updated_at >= ?", req.UpdatedAtStartTime)
	}
	if req.UpdatedAtEndTime != nil {
		db = db.Where("updated_at <= ?", req.UpdatedAtEndTime)
	}
	if req.PolicyholderPhone != "" {
		db = db.Where("policyholder_phone = ?", req.PolicyholderPhone)
	}
	if req.PolicyholderName != "" {
		db = db.Where("policyholder_name = ?", req.PolicyholderName)
	}
	if req.Keyword != "" {
		db = db.Where("policyholder_phone = ? OR complaint_phone = ? OR policyholder_name = ?",
			req.Keyword, req.Keyword, req.Keyword)
	}
	if req.IsLinked != nil {
		linkExistsSQL := `EXISTS (SELECT 1 FROM t_ticket_policyholder_link tpl WHERE tpl.ticket_id = t_ticket.id AND tpl.is_deleted = 0)`
		switch *req.IsLinked {
		case 1:
			db = db.Where(linkExistsSQL)
		case 0:
			db = db.Where("NOT " + linkExistsSQL)
		}
	}
	if req.BusinessType != "" {
		db = db.Where("business_type = ?", req.BusinessType)
	}
	if len(req.SourceList) > 0 {
		db = db.Where("source IN ?", req.SourceList)
	} else if req.Source > 0 {
		db = db.Where("source = ?", req.Source)
	}
	if len(req.ComplaintSourceList) > 0 {
		db = db.Where("complaint_source IN ?", req.ComplaintSourceList)
	} else if req.ComplaintSource != "" {
		db = db.Where("complaint_source = ?", req.ComplaintSource)
	}
	if len(req.InitiatorList) > 0 {
		db = db.Where("initiator IN ?", req.InitiatorList)
	} else if req.Initiator > 0 {
		db = db.Where("initiator = ?", req.Initiator)
	}
	if req.ScopeDenyAll {
		db = db.Where("1 = 0")
	} else if len(req.DepartCodeList) > 0 {
		db = db.Where("depart_code IN ? OR creator_depart_code IN ?", req.DepartCodeList, req.DepartCodeList)
	}
	if req.ResolveTimelinessCreatedBefore != nil {
		db = db.Where("status IN ?", model.ResolveTimelinessStatuses).
			Where("created_at <= ?", *req.ResolveTimelinessCreatedBefore)
	}
	if req.IsCollection == 1 {
		db = db.Where("collection = ?", 1)
	}
	return db
}

// ListDistinctCategories 在列表相同筛选条件下用 SQL 去重分类；带分页时仅统计当前页
func (r *ticketRepository) ListDistinctCategories(ctx context.Context, req TicketListQuery) ([]TicketCategoryPair, error) {
	sub := r.applyTicketListFilters(r.db.WithContext(ctx).Model(&model.Ticket{}), req).
		Select("category_1", "category_2").
		Where("category_1 <> '' AND category_1 IS NOT NULL").
		Order("created_at DESC")
	if req.Page > 0 && req.PageSize > 0 {
		offset := (req.Page - 1) * req.PageSize
		sub = sub.Offset(offset).Limit(req.PageSize)
	}
	var pairs []TicketCategoryPair
	err := r.db.WithContext(ctx).
		Table("(?) AS ticket_categories", sub).
		Select("DISTINCT category_1, category_2").
		Find(&pairs).Error
	if err != nil {
		return nil, err
	}
	return pairs, nil
}

// List 查询工单列表
func (r *ticketRepository) List(ctx context.Context, req TicketListQuery) ([]*model.Ticket, int64, error) {
	var tickets []*model.Ticket
	var total int64

	db := r.applyTicketListFilters(r.db.WithContext(ctx).Model(&model.Ticket{}), req)

	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (req.Page - 1) * req.PageSize
	orderBy := "priority_level DESC, created_at DESC"
	if req.IsWorkbench == 1 {
		orderBy = "priority_level DESC, collection DESC, created_at DESC"
	}
	err = db.Order(orderBy).Offset(offset).Limit(req.PageSize).Find(&tickets).Error
	if err != nil {
		return nil, 0, err
	}

	return tickets, total, nil
}

// UpdateCollection 更新工单收藏状态
func (r *ticketRepository) UpdateCollection(ctx context.Context, id uint64, collection int, updatedBy uint) error {
	return r.db.WithContext(ctx).
		Model(&model.Ticket{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"collection": collection,
			"updated_by": updatedBy,
		}).Error
}

// UpdateStatus 更新工单状态
func (r *ticketRepository) UpdateStatus(ctx context.Context, id uint64, status model.TicketStatus, updatedBy uint) error {
	return r.db.WithContext(ctx).
		Model(&model.Ticket{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_by": updatedBy,
		}).Error
}

func (r *ticketRepository) MarkSlaApplicable(ctx context.Context, id uint64, updatedBy uint) error {
	return r.db.WithContext(ctx).
		Model(&model.Ticket{}).
		Where("id = ? AND is_deleted = 0", id).
		Updates(map[string]interface{}{
			"sla_applicable": true,
			"updated_by":     updatedBy,
		}).Error
}

func (r *ticketRepository) UpdateFirstHandleTimeIfEmpty(ctx context.Context, id uint64, firstHandleTime time.Time, updatedBy uint) (bool, error) {
	result := r.db.WithContext(ctx).
		Model(&model.Ticket{}).
		Where("id = ? AND first_handle_time IS NULL AND is_deleted = 0", id).
		Updates(map[string]interface{}{
			"first_handle_time": firstHandleTime,
			"updated_by":        updatedBy,
		})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

// Assign 分配工单
func (r *ticketRepository) Assign(ctx context.Context, ticket *model.Ticket, assigneeID uint64, assigneeName, departCode string, updatedBy uint) error {
	// 更新字段
	ticket.AssigneeID = assigneeID
	ticket.AssigneeName = assigneeName
	ticket.DepartCode = departCode
	ticket.UpdatedBy = updatedBy

	// 首次分配时更新首次分配时间
	if ticket.FirstAssignTime == nil {
		now := time.Now()
		ticket.FirstAssignTime = &now
	}

	// 使用 Save 触发 GORM 钩子（用于记录操作日志）
	return r.db.WithContext(ctx).Save(ticket).Error
}

// Suspend 挂起工单
func (r *ticketRepository) Suspend(ctx context.Context, ticket *model.Ticket, suspendType model.SuspendType, reason string, updatedBy uint) error {
	now := time.Now()
	ticket.Status = model.TicketStatusSuspended
	ticket.SuspendType = suspendType
	ticket.SuspendReason = reason
	ticket.SuspendTime = &now
	ticket.UpdatedBy = updatedBy

	return r.db.WithContext(ctx).Save(ticket).Error
}

// Unsuspend 解除挂起
func (r *ticketRepository) Unsuspend(ctx context.Context, ticket *model.Ticket, updatedBy uint) error {
	ticket.Status = model.TicketStatusProcessing
	ticket.SuspendType = 0
	ticket.SuspendReason = ""
	ticket.UpdatedBy = updatedBy

	return r.db.WithContext(ctx).Save(ticket).Error
}

// Resume 恢复工单
func (r *ticketRepository) Resume(ctx context.Context, ticket *model.Ticket, updatedBy uint) error {
	now := time.Now()
	ticket.Status = model.TicketStatusProcessing
	ticket.ResumeTime = &now
	ticket.UpdatedBy = updatedBy

	return r.db.WithContext(ctx).Save(ticket).Error
}

// Activate 激活工单（已关闭 → 待处理）
func prepareActivatedTicket(ticket *model.Ticket, activatedAt time.Time, updatedBy uint) {
	ticket.Status = model.TicketStatusPending
	ticket.CloseReason = ""
	ticket.CloseTime = nil
	ticket.Satisfaction = 0
	ticket.FirstAssignTime = &activatedAt
	ticket.FirstHandleTime = nil
	ticket.HandleDuration = 0
	ticket.SuspendDuration = 0
	ticket.SuspendType = 0
	ticket.SuspendReason = ""
	ticket.SuspendTime = nil
	ticket.ResumeTime = nil
	ticket.UpdatedBy = updatedBy
}

func (r *ticketRepository) Activate(ctx context.Context, ticket *model.Ticket, activatedAt time.Time, updatedBy uint) error {
	prepareActivatedTicket(ticket, activatedAt, updatedBy)
	return r.db.WithContext(ctx).Save(ticket).Error
}

// Close 关闭工单
func (r *ticketRepository) Close(ctx context.Context, ticket *model.Ticket, reason string, satisfaction int, updatedBy uint) error {
	// 更新字段
	now := time.Now()
	ticket.Status = model.TicketStatusClosed
	ticket.CloseReason = reason
	ticket.CloseTime = &now
	ticket.Satisfaction = satisfaction
	ticket.UpdatedBy = updatedBy

	// 使用 Save 触发 GORM 钩子（用于记录操作日志）
	return r.db.WithContext(ctx).Save(ticket).Error
}

// CountPendingByAssignee 统计处理人待处理工单数量
func (r *ticketRepository) CountPendingByAssignee(ctx context.Context, assigneeID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.Ticket{}).
		Where("assignee_id = ?", assigneeID).
		Where("status IN ?", []model.TicketStatus{model.TicketStatusPending, model.TicketStatusProcessing}).
		Count(&count).Error
	return count, err
}

// CountUnfinishedByAssignees 批量统计处理人未完结工单数量（status != 已关闭）
func (r *ticketRepository) CountUnfinishedByAssignees(ctx context.Context, assigneeIDs []uint64) (map[uint64]int64, error) {
	result := make(map[uint64]int64, len(assigneeIDs))
	if len(assigneeIDs) == 0 {
		return result, nil
	}

	type countRow struct {
		AssigneeID uint64 `gorm:"column:assignee_id"`
		Count      int64  `gorm:"column:count"`
	}
	var rows []countRow
	err := r.db.WithContext(ctx).
		Model(&model.Ticket{}).
		Select("assignee_id, COUNT(*) AS count").
		Where("assignee_id IN ?", assigneeIDs).
		Where("status != ?", model.TicketStatusClosed).
		Group("assignee_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.AssigneeID] = row.Count
	}
	return result, nil
}

// ListPendingAssign 查询待分配工单列表
func (r *ticketRepository) ListPendingAssign(ctx context.Context) ([]*model.Ticket, error) {
	var tickets []*model.Ticket
	err := r.db.WithContext(ctx).
		Where("status = ?", model.TicketStatusPendingAssign).
		Where("assignee_id = ?", 0).
		Find(&tickets).Error
	return tickets, err
}

func (r *ticketRepository) ListSlaApplicableWithoutTaskOrMatch(ctx context.Context, limit int) ([]*model.Ticket, error) {
	if limit <= 0 {
		return []*model.Ticket{}, nil
	}
	var tickets []*model.Ticket
	err := r.db.WithContext(ctx).
		Where("is_deleted = ? AND sla_applicable = ?", 0, 1).
		Where(`NOT EXISTS (
			SELECT 1
			FROM t_ticket_sla_match_task task
			WHERE task.ticket_id = t_ticket.id
			  AND task.task_type = ?
		)`, model.TicketSlaTaskTypeInitialMatch).
		Where(`NOT EXISTS (
			SELECT 1
			FROM t_ticket_sla_match m
			WHERE m.ticket_id = t_ticket.id
			  AND m.current_ticket_key = t_ticket.id
			  AND m.is_deleted = 0
		)`).
		Order("id ASC").
		Limit(limit).
		Find(&tickets).Error
	return tickets, err
}
