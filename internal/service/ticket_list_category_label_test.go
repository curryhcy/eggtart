package service

import (
	"context"
	"testing"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/model"
)

type ticketListLabelDictRepo struct {
	dao.DictRepository
}

func (r *ticketListLabelDictRepo) GetDictType(_ context.Context, dictKey string) (*dao.SysDict, error) {
	return &dao.SysDict{DictKey: dictKey, DataType: "string"}, nil
}

func (r *ticketListLabelDictRepo) ListAllByDictKey(_ context.Context, dictKey string) ([]*dao.SysDictItem, error) {
	if dictKey != ticketDictKeyCategoryL1 {
		return nil, nil
	}
	return []*dao.SysDictItem{{
		DictKey: dictKey,
		Label:   "Official Call",
		Value:   "official_call",
	}}, nil
}

func (r *ticketListLabelDictRepo) ListAllByDictKeyAndGroup(_ context.Context, dictKey, group string) ([]*dao.SysDictItem, error) {
	if dictKey != ticketDictKeyCategoryL2 || group != "official_call" {
		return nil, nil
	}
	return []*dao.SysDictItem{{
		DictKey: dictKey,
		Label:   "Default Category",
		Value:   "default_official",
		Group:   group,
	}}, nil
}

func TestLoadTicketCategoryLabelIndexByTicketsUsesFinalListResult(t *testing.T) {
	svc := &ticketService{dictRepo: &ticketListLabelDictRepo{}}

	idx, err := svc.loadTicketCategoryLabelIndexByTickets(context.Background(), []*model.Ticket{{
		Category1: "official_call",
		Category2: "default_official",
	}})
	if err != nil {
		t.Fatalf("loadTicketCategoryLabelIndexByTickets() error = %v", err)
	}

	label1, label2 := svc.categoryLabelsFromIndex(idx, "official_call", "default_official")
	if label1 != "Official Call" || label2 != "Default Category" {
		t.Fatalf("labels = (%q, %q), want (%q, %q)", label1, label2, "Official Call", "Default Category")
	}
}
