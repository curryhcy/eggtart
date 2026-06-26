package service

import (
	"context"
	"errors"
	"fmt"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/logger"
)

// ErrTicketDispatchNoMatch 未命中任何可用分单规则
var ErrTicketDispatchNoMatch = errors.New("ticket dispatch rule not matched")

// ticketDispatchMatchInput 工单分单规则匹配入参（建单请求与待分配工单共用）
type ticketDispatchMatchInput struct {
	BusinessType      string
	Source            int
	CreateType        int
	Category1         string
	Category2         string
	ComplaintPhone    string
	PolicyholderPhone string
	PolicyholderName  string
	PriorityLevel     int
	ComplaintSource   string
}

// TicketDispatchMatchResult 命中的分单规则及候选客服用户 id
type TicketDispatchMatchResult struct {
	Rule          *model.CustomerServiceRule
	TargetUserIDs []uint64
}

func ticketDispatchMatchInputFromTicket(t *model.Ticket) ticketDispatchMatchInput {
	return ticketDispatchMatchInput{
		BusinessType:      t.BusinessType,
		Source:            int(t.Source),
		CreateType:        int(t.CreateType),
		Category1:         t.Category1,
		Category2:         t.Category2,
		ComplaintPhone:    t.ComplaintPhone,
		PolicyholderPhone: t.PolicyholderPhone,
		PolicyholderName:  t.PolicyholderName,
		PriorityLevel:     t.PriorityLevel,
		ComplaintSource:   t.ComplaintSource,
	}
}

// ResolveTicketDispatchMatch 按启用规则优先级匹配，返回候选客服（不含接单开关过滤）
func ResolveTicketDispatchMatch(
	ctx context.Context,
	ruleRepo dao.CustomerServiceRuleRepository,
	input ticketDispatchMatchInput,
) (*TicketDispatchMatchResult, error) {
	rules, err := ruleRepo.ListEnabledByPriority(ctx)
	if err != nil {
		return nil, err
	}

	for _, rule := range rules {
		matched, matchErr := matchDispatchRule(rule, input)
		if matchErr != nil {
			logger.Errorf(nil, "分单规则匹配异常, rule_id=%d err=%v", rule.ID, matchErr)
			continue
		}
		if !matched {
			continue
		}
		targetUserIDs := parseTargetUserIDs(rule.TargetUserID)
		if len(targetUserIDs) == 0 {
			logger.Infof(nil, "分单规则命中但未配置目标用户, rule_id=%d", rule.ID)
			return nil, ErrTicketDispatchNoMatch
		}
		r := rule
		return &TicketDispatchMatchResult{Rule: &r, TargetUserIDs: targetUserIDs}, nil
	}

	return nil, ErrTicketDispatchNoMatch
}

// SendTicketDispatchNotification 发送新工单分单站内信
func SendTicketDispatchNotification(
	ctx context.Context,
	msgSvc InternalMessageService,
	ticket *model.Ticket,
	operatorID uint64,
	ruleName string,
	targetUserIDs []uint64,
) {
	if msgSvc == nil || ticket == nil || len(targetUserIDs) == 0 {
		return
	}
	title := fmt.Sprintf("新工单待处理：%s", ticket.TicketNo)
	content := fmt.Sprintf("工单号:%s，投诉电话:%s，请尽快处理。", ticket.TicketNo, ticket.ComplaintPhone)
	_, err := msgSvc.MockBroadcast(ctx, operatorID, dto.InternalMessageMockBroadcastReq{
		Title:         title,
		Content:       content,
		MessageType:   "ticket_dispatch",
		Priority:      1,
		TargetUserIDs: targetUserIDs,
	})
	if err != nil {
		logger.Errorf(nil, "发送分单站内信失败, rule_name=%s ticket_id=%d target_user_ids=%v err=%v",
			ruleName, ticket.ID, targetUserIDs, err)
		return
	}
	logger.Infof(nil, "发送分单站内信成功, rule_name=%s ticket_id=%d target_user_ids=%v", ruleName, ticket.ID, targetUserIDs)
}
